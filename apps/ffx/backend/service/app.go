// Package service reúne os serviços Wails do app FFX: sessão/ciclo de vida,
// configuração, texto, imagem, navegador .vbf, logs, updater e janelas. Cada
// struct registrado em Services vira um módulo de bindings no frontend.
package service

import (
	"context"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/families/ffx/service"
	"ffresources/internal/platform/appupdater"
	"ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
	"fmt"
	"os"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// App é o serviço de SESSÃO e CICLO DE VIDA: ciclo de vida do Wails, flag de
// edições não salvas e os poucos métodos que não pertencem a um domínio.
//
// No v2 ele era um god object com ~62 métodos bound de todos os domínios; no
// v3 cada domínio virou um service próprio (config.go, vbf.go, psarc.go,
// text.go, image.go) e só isto permanece aqui.
type App struct {
	noticationService services.INotificationService

	statusBarService services.IStatusBarService

	MetadataService *services.MetadataService

	// Serviços por domínio, registrados em appServices(). O ctx do v2 saiu: no
	// Wails v3 o app é alcançado por application.Get() e os serviços de ciclo
	// de vida recebem um context.Context próprio em ServiceStartup.
	config  *ConfigService
	install *GameInstallService
	vbf     *VbfService
	psarc   *PsarcService
	text    *TextService
	image   *ImageService
	content *GameContentService

	unsavedMu    sync.Mutex
	unsavedEdits bool
}

// sessionEnv devolve o snapshot ativo de configuração/árvore da UI.
func sessionEnv() *common.Env {
	return interactions.NewInteractionService().Env()
}

// NewApp cria o App e toda a árvore de dependências de uma vez.
//
// Construir aqui (e não em ServiceStartup) é o que permite registrar os
// serviços por domínio em application.New: no v3 os structs são criados antes
// de o app rodar, então precisam do MetadataService pronto na construção.
func NewApp() *App {
	notifier := services.NewEventNotifier()

	// Ponte de progresso: os serviços (export/extração) criam batches no
	// emitter INJETADO e publicam snapshots nos eventos do wails
	// (ProgressStart/Update/End) — sem global, sem canal de pacote.
	progressEmitter := progress.NewEmitter(notifier.NotifyWarn)

	// Ponte da barra de status: desalinhamentos (original vs tradução)
	// publicados pelos services chegam à barra de rodapé do frontend.
	statusSvc := services.NewStatusBarService()

	// Um único MetadataService é compartilhado por todos os serviços de
	// domínio: ele carrega os caches de índice/imagens, e instâncias
	// separadas serviriam caches diferentes para o mesmo dado.
	meta := services.NewMetadataService(notifier, progressEmitter)
	meta.SetStatusBar(statusSvc)
	config := &ConfigService{notifier: notifier}

	return &App{
		noticationService: notifier,
		statusBarService:  statusSvc,
		MetadataService:   meta,
		config:            config,
		install:           NewGameInstallService(config),
		vbf:               &VbfService{meta: meta},
		psarc:             &PsarcService{meta: meta},
		text:              &TextService{meta: meta},
		image:             &ImageService{meta: meta},
		content: &GameContentService{
			vbf:   &vbfSource{meta: meta},
			psarc: &psarcSource{meta: meta},
		},
	}
}

// Services devolve o App e os serviços por domínio para registrar em
// application.New. Cada struct registrado vira um módulo próprio de bindings
// no frontend (bindings/ffresources/apps/ffx/backend/service).
//
// É função de pacote e não método: métodos exportados de structs registrados
// são expostos ao frontend, e registrar o app de novo a partir do JS não faz
// sentido.
func Services(a *App) []application.Service {
	return []application.Service{
		application.NewService(a),
		application.NewService(a.config),
		application.NewService(a.install),
		application.NewService(a.vbf),
		application.NewService(a.psarc),
		application.NewService(a.text),
		application.NewService(a.image),
		application.NewService(a.content),
		application.NewService(&PopulateService{}),
		application.NewService(&TextExportService{}),
		application.NewService(&TextImportService{}),
		application.NewService(&WindowService{}),
		application.NewService(&LogService{}),
		application.NewService(&UpdateService{}),
		application.NewService(NewConvertService()),
	}
}

// ShouldQuit expõe o gancho de ciclo de vida ao main do app (não vira
// binding do frontend).
func ShouldQuit(a *App) bool {
	return a.shouldQuit()
}

// ServiceStartup substitui o OnStartup do v2: roda durante app.Run(), antes
// do event loop. O ctx recebido é cancelado logo antes do shutdown.
func (a *App) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	loggingService.Record("app.ready", loggingService.Fields{"stage": "service"})
	return nil
}

// shouldQuit substitui o OnBeforeClose do v2: roda a cada pedido de saída
// (fechar a última janela, Alt+F4 ou QuitApp — o v2 cobria os mesmos casos).
// Devolve true para PERMITIR a saída, o inverso do `prevent` do v2.
//
// O diálogo do v2 devolvia a resposta em runtime.MessageDialog; no v3
// Show() bloqueia e cada botão roda o próprio callback, então a decisão
// vira uma variável local que os handlers preenchem.
func (a *App) shouldQuit() bool {
	interactions.NewInteractionService().FFXAppConfig().ToJson()

	if !a.hasUnsavedEdits() {
		return true
	}

	app := application.Get()
	if app == nil {
		return false
	}

	// Atualização já baixada e em stage: o app está no meio de um restart
	// para aplicar a nova versão (updater.Restart → Quit) ou o usuário vai
	// aplicá-la em seguida. O diálogo de baixo CANCELARIA o restart — o
	// helper espera o pai sair e desiste após HelperReadyTimeout, deixando a
	// atualização parada — e uma saída em silêncio perderia edição sem
	// avisar. A pergunta muda, mantendo as mesmas três saídas.
	if appupdater.ReadyToApply() {
		return a.confirmUpdateRestart(app)
	}

	// Há edições não salvas: o texto mora no frontend, então "Salvar" emite
	// o evento SaveRequested (o frontend salva e chama QuitApp para fechar).
	// Sem confirmação explícita, a saída fica bloqueada (default false).
	allowQuit := false

	dlg := app.Dialog.Question().
		SetTitle("Alterações não salvas").
		SetMessage("Há textos editados não salvos. Deseja salvar antes de fechar?")
	save := dlg.AddButton("Salvar")
	discard := dlg.AddButton("Descartar")
	cancel := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(save)
	dlg.SetCancelButton(cancel)

	save.OnClick(func() {
		fmt.Println("Close answer: Salvar")
		allowQuit = false
		app.Event.Emit("SaveRequested")
	})
	discard.OnClick(func() {
		fmt.Println("Close answer: Descartar")
		a.SetUnsavedEdits(false)
		allowQuit = true
	})
	cancel.OnClick(func() {
		fmt.Println("Close answer: Cancelar")
		allowQuit = false
	})

	dlg.Show()
	return allowQuit
}

// confirmUpdateRestart é a pergunta de saída quando existe atualização em
// stage: o reinício vai trocar o binário, então as edições não salvas pedem
// decisão explícita. "Salvar e reiniciar" segue o mesmo circuito do diálogo
// normal (SaveRequested → frontend salva → QuitApp → segunda passada por
// shouldQuit não acha edição pendente e libera a saída); "Descartar"
// libera direto; "Cancelar" aborta o reinício — a atualização continua em
// stage e pode ser aplicada depois (banner "Reiniciar agora" ou menu).
func (a *App) confirmUpdateRestart(app *application.App) bool {
	msg := "O aplicativo vai reiniciar para concluir a atualização."
	if v := appupdater.ReadyVersion(); v != "" {
		msg = "O aplicativo vai reiniciar para aplicar a versão " + v + "."
	}
	msg += "\n\nAs alterações não salvas serão descartadas. O que fazer?"

	allowQuit := false
	dlg := app.Dialog.Question().
		SetTitle("Atualização pronta para aplicar").
		SetMessage(msg)
	save := dlg.AddButton("Salvar e reiniciar")
	discard := dlg.AddButton("Descartar e reiniciar")
	cancel := dlg.AddButton("Cancelar")
	dlg.SetDefaultButton(save)
	dlg.SetCancelButton(cancel)

	save.OnClick(func() {
		allowQuit = false
		app.Event.Emit("SaveRequested")
	})
	discard.OnClick(func() {
		a.SetUnsavedEdits(false)
		allowQuit = true
	})
	cancel.OnClick(func() {
		loggingService.Warn("update: reinício cancelado pelo usuário (versão %s segue em stage)", appupdater.ReadyVersion())
		allowQuit = false
	})

	dlg.Show()
	return allowQuit
}

// hasUnsavedEdits consulta a flag de edições pendentes (thread-safe).
func (a *App) hasUnsavedEdits() bool {
	a.unsavedMu.Lock()
	defer a.unsavedMu.Unlock()
	return a.unsavedEdits
}

// HasUnsavedEdits expõe a flag de edições pendentes ao frontend — a guarda
// do toggle de mods no diálogo de config precisa dela na JANELA FILHA
// (desktop), onde o editDraft local é outra instância, vazia. A flag é o
// mesmo boolean que habilita o botão Salvar da tabela: o GameVersionTab a
// mantém sincronizada via SetUnsavedEdits a cada mudança de rascunho.
func (a *App) HasUnsavedEdits() bool {
	return a.hasUnsavedEdits()
}

// SetUnsavedEdits recebe do frontend o estado de edições não salvas.
func (a *App) SetUnsavedEdits(dirty bool) {
	a.unsavedMu.Lock()
	a.unsavedEdits = dirty
	a.unsavedMu.Unlock()
}

// QuitApp encerra a aplicação (usado após salvar no fluxo SaveRequested).
// app.Quit() atravessa shouldQuit, do mesmo jeito que o runtime.Quit do v2
// atravessava o beforeClose — com edições pendentes, o diálogo aparece de novo.
func (a *App) QuitApp() {
	if app := application.Get(); app != nil {
		app.Quit()
	}
}

// ServiceShutdown substitui o OnShutdown do v2: roda quando a saída já está
// confirmada, antes do shutdown dos services em ordem reversa.
func (a *App) ServiceShutdown() error {
	// Os .vbf abertos seguram handle de leitura: solta antes de sair.
	svc := interactions.NewInteractionService()
	services.CloseVbfArchives(svc.Env())
	svc.Close()
	loggingService.EndSession()
	return nil
}

func (a *App) ReadFileAsString(file string) string {
	content, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	//fmt.Println(string(content))
	return string(content)
}

// WriteLog persiste um log enviado pelo frontend no MESMO sistema do
// backend: console colorido pelo nível + arquivo em JSON
// (logs/ffx-<início>.log, ao lado do executável, com source=frontend).
// Nível: debug | info | warn | error.
func (a *App) WriteLog(level, message string, fields map[string]any) error {
	return loggingService.FromFrontend(level, message, fields)
}

// PreloadVersions aquece as versões indicadas em background (uma goroutine
// worker, versões uma a uma). Chamado pelo frontend após a carga da aba
// visualizada concluir — trocar de aba cai no caminho rápido.
// versões inválidas são ignoradas com aviso no log de arquivo.
func (a *App) PreloadVersions(versions []string) {
	if a.MetadataService == nil {
		return
	}
	valid := make([]common.GameVersion, 0, len(versions))
	for _, raw := range versions {
		v, err := common.ParseGameVersionStrict(raw)
		if err != nil {
			loggingService.Warn("pré-carga: versão inválida %q", raw)
			continue
		}
		valid = append(valid, v)
	}
	a.MetadataService.PreloadVersions(valid)
}
