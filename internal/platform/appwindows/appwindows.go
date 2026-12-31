// Package appwindows é o gerenciador das janelas FILHAS do app (frameless,
// conteúdo HTML/React dentro — o mesmo papel dos modais, mas como janela de
// verdade: arrastável, com botões de janela e foco próprio).
//
// Réguas:
//   - Toda janela filha nasce de um SPEC nomeado aqui: título, geometria e
//     conteúdo (URL) moram num lugar só — frontend e menu abrem pelo MESMO
//     nome, sem duplicar opções.
//   - URL "/w/#<nome>": a rota /w é o host React (frontend/src/app/w) e o
//     hash escolhe o conteúdo montado ali dentro.
//   - Singleton por nome: GetByName → Show/Focus. O Wails remove a janela do
//     registry quando ela é DESTRUÍDA (listener built-in no WindowClosing),
//     então a reabertura das modais recria limpo — sem mapa próprio e sem
//     vazamento de referência.
//   - Spec sidebar (logs): janela companheira NÃO-MODAL na lateral direita
//     da principal — o app segue usável com ela aberta, e o fechamento dela
//     é anunciado (LogWindowClosed) para o checkbox da principal desmarcar.
//   - Reuso (doc: Multiple Windows ▸ "Reuse windows"): o X/Esc da janela de
//     logs vira Hide, não destruição — o webview (scroll, tema, assinaturas
//     UILog) e a geometria sobrevivem ao toggle; destruição de verdade só na
//     saída do app (appClosing). A config modal também reusa (spec.reuse):
//     o close reabilita a principal, faz Hide e o próximo Open a desabilita
//     de novo via AttachModal — sem isso, Hide congelaria a principal
//     (AttachModal desabilita a owner e o re-enable do Wails só acontece no
//     destroy). As demais modais (about etc.) seguem criar/destruir.
//   - Grupo de foco (focusgroup.go): toda janela NÃO-MODAL entra nele.
//     Clicar em qualquer uma traz as outras para a frente e propaga o foco
//     (Restore/Focus via Wails — ver registerCompanion/propagateFocus).
//     Modal não entra: ela já é owner real da principal (AttachModal) e
//     desabilita a principal enquanto está aberta.
package appwindows

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// MainWindowName é o Name da janela principal (main.go). Toda janela filha
// nasce ligada a ela e morre com ela.
const MainWindowName = "main"

// closeChildrenHook garante (uma única vez) que o fecho da principal fecha
// todas as filhas abertas — cobre Linux (AttachModal é no-op lá) e o caso de
// o SO destruir a principal sem passar pelo fluxo de owner do Windows.
var closeChildrenHook sync.Once

// windowMu serializa Open/Close: sem ele, duas chamadas simultâneas (menu +
// checkbox) que não acham a janela criariam DUAS janelas com o mesmo Name —
// a registry é por ID, não por nome — deixando uma órfã visível.
var windowMu sync.Mutex

// appClosing marca que a PRINCIPAL está fechando (saída do app). Enquanto
// verdadeiro, as filhas são destruídas DE VERDADE no hook em bloco: o
// Cancel() do reuso (sidebar e config) ficaria segurando a janela oculta e o
// app jamais sairia (o Windows só manda PostQuitMessage quando o windowMap
// esvazia — application_windows.go, "DisableQuitOnLastWindowClosed").
// Não há risco de flag preso num quit cancelado: ShouldQuit (QuitApp/menu)
// é consultado por destroy() ANTES de qualquer WindowClosing, e fechar a
// principal no Windows não tem etapa de cancelamento depois destes hooks.
var appClosing atomic.Bool

// URLs do repositório — fonte ÚNICA (o About exibe e o OpenExternal valida
// contra estes valores; renomear o remote é mudar aqui).
const (
	RepositoryURL = "https://github.com/wandersonareis/ff-resources"
	ReleasesURL   = RepositoryURL + "/releases"
)

// Eventos da janela Sobre — nomes SECOS, sem payload (o caminho
// postMessage do shim só leva o nome — ver inline_event_shim.go do
// framework). O Go mapeia cada nome na URL da whitelist acima.
const (
	aboutOpenSource   = "about:open-source"
	aboutOpenReleases = "about:open-releases"
)

// logsClosedEvent é emitido quando a janela de LOGS fecha (X/Esc/Alt+F4 —
// que no reuso VIRAM Hide, sem destruir; e no fecho em bloco da saída do
// app, destruindo): o checkbox da janela principal escuta e desmarca, o
// estado dos dois lados da ponte fica sincronizado nos dois sentidos.
const logsClosedEvent = "LogWindowClosed"

//go:embed about.html
var aboutHTMLSrc string

// logoUS são os bytes de docs/imagens/logo_us.png — o go:embed não
// alcança fora do pacote (não sobe ../..), então o main.go embute e
// injeta via SetAboutLogo antes do app.Run.
var logoUS []byte

// SetAboutLogo registra os bytes do logo usado pela janela Sobre (o HTML
// injeta em base64 na montagem — ver aboutHTML).
func SetAboutLogo(png []byte) { logoUS = png }

// spec é a ficha de uma janela filha: chrome, geometria e conteúdo.
type spec struct {
	title             string
	width, height     int
	minWidth, minHght int
	// html: janela de conteúdo EMBUTIDO (WebviewWindowOptions.HTML), como
	// a do updater do framework — pinta no primeiro quadro, sem Next no
	// caminho. Sem a flag, a janela é frameless servindo a rota /w.
	html bool
	// modal: a janela é ligada à principal por AttachModal (owner real,
	// principal desabilitada enquanto ela existe). Quem NÃO é modal entra
	// no grupo de foco (focusgroup.go) — clicar em qualquer janela do grupo
	// traz as outras para a frente. Fonte única da distinção: não há como
	// ser modal e companheira ao mesmo tempo.
	modal bool
	// sidebar: janela COMPANHEIRA na lateral direita da principal (logs).
	// Diferente das modal: NÃO AttachModal (o app segue usável com ela
	// aberta), nasce posicionada à direita da principal COM A ALTURA DELA
	// (a altura do spec é só o tamanho de criação) e o fecho (X/Esc) vira
	// Hide com reuso — a geometria persiste e o evento logsClosedEvent
	// desmarca o checkbox da principal.
	sidebar bool
	// topCenter: modal ancora no TOPO da janela principal e no centro
	// horizontal dela (em vez de centralizar na tela). Vale para a tela de
	// config, que pode crescer em altura com o conteúdo (FF13 fitContent):
	// ancorada no topo, o crescimento desce para dentro da área útil em vez
	// de empurrar o rodapé para fora da tela.
	topCenter bool
	// reuse: ao fechar (X/Esc/Close) a janela modal vira Hide em vez de
	// destruição; a próxima Open reusa o mesmo webview (DOM/estado/scroll
	// preservados, sem re-render nem reload de chunk). O hook de close do
	// modal reabilita a principal e o próximo Open a desabilita de novo via
	// AttachModal. Só a config usa hoje.
	reuse bool
}

var specs = map[string]spec{
	// MODAIS: about e demais criar/destruir por abertura. A config REUSA o
	// webview (reuse: true): o hook de WindowClosing cancela o destroy, faz
	// Hide e o hook do attach reabilita a principal; a próxima Open chama
	// AttachModal de novo (desabilita a principal + mostra/foca). Sem esse
	// ciclo manual, Hide deixaria a principal travada (attachModal desabilita
	// a owner e o re-enable do Wails só acontece no destroy).
	//
	// Altura do config: o FFX usa altura fixa com ROLAGEM (o formulário tem
	// mais campos do que cabem); no FF13 o WindowChrome (fitContent) ajusta
	// até o conteúdo depois do primeiro layout e o main.go sobrescreve a
	// altura inicial com SetWindowHeight para nascer já perto do conteúdo.
	// minHght baixo para o redimensionamento do usuário não ser barrado pelo
	// clamp nativo; o overflow-auto cobre a largura mínima (hints quebram
	// mais linhas).
	"config": {title: "Configurações", width: 720, height: 560, minWidth: 560, minHght: 360, modal: true, topCenter: true, reuse: true},
	// convert: janela do conversor de artefatos (conteúdo do pacote
	// compartilhado de frontend, montado pelo host de cada app).
	"convert": {title: "Conversor de artefatos", width: 680, height: 600, minWidth: 520, minHght: 420, modal: true},
	// separate/join: o mesmo conteúdo compartilhado (splitjoin-window)
	// aberto já no modo correspondente — o host lê o hash e monta a
	// operação inicial; o toggle interno permite trocar de modo.
	"separate": {title: "Separar artefato", width: 680, height: 600, minWidth: 520, minHght: 420, modal: true},
	"join":     {title: "Unir artefatos", width: 680, height: 600, minWidth: 520, minHght: 420, modal: true},
	// populate: janela do "popular dados" (análise → confirmação → execução
	// sobre a lista embutida; conteúdo do pacote compartilhado de frontend).
	"populate": {title: "Popular dados", width: 720, height: 640, minWidth: 560, minHght: 420, modal: true},
	// image-extract: janela do "Extrair imagens" do appmenu (arquivo apontado
	// → lista de imagens → extração ao lado do binário; conteúdo do pacote
	// compartilhado de frontend, montado pelo host de cada app). Larga como
	// o editor de quads: prévia à esquerda, lista à direita.
	"image-extract": {title: "Extrair imagens", width: 980, height: 680, minWidth: 720, minHght: 480, modal: true},
	// image-import: janela do "Importar imagens" do appmenu (espelho apontado
	// da extração: binário apontado → prévia do binário + prévia do DDS lado
	// a lado → imported/ ao lado do binário; conteúdo do pacote compartilhado
	// de frontend, montado pelo host de cada app). Mais alta que a extração:
	// dois boxes de prévia (50% cada) + lista de imagens.
	"image-import": {title: "Importar imagens", width: 980, height: 760, minWidth: 720, minHght: 540, modal: true},
	// text-export: janela do "Exportar texto" do appmenu (fluxo APONTADO avulso:
	// binários de texto apontados ou busca em pasta; um artefato por binário ao
	// lado de cada um). Larga como a extração: lista de arquivos com seleção.
	"text-export": {title: "Exportar texto", width: 860, height: 640, minWidth: 640, minHght: 460, modal: true},
	// text-import: janela do "Importar texto" do appmenu (fluxo APONTADO avulso
	// com abas Arquivo/Pasta: um binário + texto compatível ou pasta de binários
	// + pasta de textos; grava em imported/ ao lado do binário).
	"text-import": {title: "Importar texto", width: 860, height: 700, minWidth: 640, minHght: 480, modal: true},
	// multi-export: janela do "Exportar multi-escopo" do appmenu (versões/
	// parts × plataformas, formato e merge/common do export multi do FFX e do
	// FF13). Conteúdo do frontend do app montado pelo host.
	"multi-export": {title: "Exportar multi-escopo", width: 760, height: 680, minWidth: 560, minHght: 460, modal: true},
	// multi-import: janela do "Importar multi-escopo" do appmenu (pasta
	// compartilhada translated/text; plataformas/versões detectadas em
	// chips + aviso de sobrescrita). Conteúdo do frontend compartilhado.
	"multi-import": {title: "Importar multi-escopo", width: 760, height: 680, minWidth: 560, minHght: 460, modal: true},
	"about":        {title: "Sobre", width: 580, height: 480, minWidth: 480, minHght: 420, html: true, modal: true},
	// logs: a altura 600 é provisória — positionRightOfMain sobrescreve com
	// a altura da principal no momento da PRIMEIRA abertura; nas reaberturas
	// (reuso) a geometria persiste e restoreSidebar só valida se ela ainda
	// está em alguma tela. Não é modal → participa do grupo de foco.
	"logs": {title: "Logs", width: 480, height: 600, minWidth: 360, minHght: 280, sidebar: true},
}

// SetWindowHeight sobrescreve a altura inicial de uma spec. Chamado no
// startup do app (antes do app.Run) quando a altura fixa do catálogo não
// corresponde ao conteúdo daquele app — o FF13 usa para a config nascer já
// na altura real do formulário (evita abrir grande e encolher no fitContent).
func SetWindowHeight(name string, height int) {
	if height <= 0 {
		return
	}
	if s, ok := specs[name]; ok {
		s.height = height
		specs[name] = s
	}
}

// InstallMenuOnlyOnMain registra no WindowManager que toda janela criada
// fora da principal nasça SEM barra de menu. No Linux o Wails v3.1.0 ignora
// UseApplicationMenu e anexa o menu global (app.Menu.Set) a qualquer janela
// com options.Linux.Menu nil (webview_window_linux.go, run()); SetMenu(nil)
// na criação marca menuRemoved e a barra não é anexada - vale para as janelas
// filhas (appwindows) e para a janela do updater. No Windows o
// UseApplicationMenu já basta; nas demais plataformas é inofensivo.
func InstallMenuOnlyOnMain(a *application.App) {
	a.Window.OnCreate(func(w application.Window) {
		if !windowKeepsApplicationMenu(w.Name()) {
			w.SetMenu(nil)
		}
	})
}

// windowKeepsApplicationMenu diz se a janela criada deve mostrar o menu da
// aplicação: só a principal (nome "main") tem menu; as filhas e a do updater
// não têm menu próprio.
func windowKeepsApplicationMenu(name string) bool {
	return name == MainWindowName
}

// Open abre (ou foca, se já aberta) a janela filha pelo nome.
func Open(name string) error {
	s, ok := specs[name]
	if !ok {
		return fmt.Errorf("janela desconhecida: %q", name)
	}
	a := application.Get()
	if a == nil {
		return fmt.Errorf("app não inicializado")
	}
	windowMu.Lock()
	defer windowMu.Unlock()
	registerAboutEvents(a)
	if w, found := a.Window.GetByName(name); found {
		if s.sidebar {
			// Reuso: a sidebar sobrevive oculta (Hide no X), então a
			// geometria persiste — valida a posição salva ANTES de mostrar
			// (o monitor onde ela viveu pode ter saído do caminho).
			restoreSidebar(a, w, s.width)
		}
		w.Show()
		w.Focus()
		if s.modal && s.reuse {
			// O close do modal reabilitou a principal; reanexa para
			// desabilitá-la de novo enquanto a config estiver aberta.
			if parent, ok := a.Window.GetByName(MainWindowName); ok {
				parent.AttachModal(w)
			}
		}
		return nil
	}
	opts := application.WebviewWindowOptions{
		Name:      name,
		Title:     s.title,
		Width:     s.width,
		Height:    s.height,
		MinWidth:  s.minWidth,
		MinHeight: s.minHght,
		// Fundo escuro para não piscar branco antes do CSS (tema default dark).
		BackgroundColour: application.NewRGB(21, 22, 26),
	}
	if s.html {
		// HTML NA CONSTRUÇÃO — o updater_host.go do Wails adverte que
		// SetHTML pós-criação carrega em about:blank SEM o shim e os
		// emits fazem no-op silencioso. AllowSimpleEventEmit injeta
		// window.wails.Events (postMessage). Moldura NATIVA: sem o
		// runtime JS não existe --wails-draggable — X/arrasto/resize
		// vêm do SO, como na janela do updater.
		opts.HTML = aboutHTML()
		opts.AllowSimpleEventEmit = true
	} else {
		opts.Frameless = true
		// A BARRA antes do hash não é cosmética: o export do Next cria o
		// DIRETÓRIO w/ (metadados RSC __next.*) ao lado do w.html, e o asset
		// server do Wails responde 500 se a URL aponta para diretório sem
		// terminar em "/" — com trailingSlash no next.config o w/index.html
		// existe e "/w/" o serve. Sem ela o dev segue funcionando (o next
		// dev resolve a rota) e só o exe de release trava a janela em erro.
		opts.URL = "/w/#" + name
	}
	w := a.Window.NewWithOptions(opts)
	if s.sidebar {
		// Janela companheira: sem modal, sem Center — nasce à direita da
		// principal, com a altura dela (positionRightOfMain).
		ensureCloseChildrenHook(a)
		positionRightOfMain(a, w, s.width)
		// Reuso (doc: Multiple Windows ▸ "Reuse windows"): o X/Esc/Alt+F4
		// vira Hide, não destruição — Cancel() impede o fecho nativo (WM_CLOSE
		// → emit → HandleWindowEvent roda os HOOKS antes dos listeners), o
		// webview e a geometria sobrevivem ao toggle e a próxima Open só
		// Show/Focus. O fecho é anunciado nos DOIS sentidos: X desmarca o
		// checkbox da principal; desmarcar chama CloseWindow e o mesmo evento
		// volta (idempotente no store). Na saída do app (appClosing) o Cancel
		// é pulado para a janela morrer de verdade — oculta, ela seguraria o
		// windowMap e o quit jamais esvaziaria a contagem de janelas.
		w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			if !appClosing.Load() {
				e.Cancel()
				w.Hide()
			}
			a.Event.Emit(logsClosedEvent)
		})
	}
	if !s.modal {
		// Janela NÃO-bloqueante: entra no grupo de foco. É a ÚNICA linha
		// necessária para uma janela futura herdar o comportamento.
		registerCompanion(a, w)
	}
	// Modal é a flag que decide o vínculo — não "não ser sidebar". Uma janela
	// não-bloqueante futura (com ou sem geometria própria) não cai mais no
	// AttachModal por acidente.
	if s.modal {
		if s.topCenter {
			positionTopCenterOfMain(a, w, s.width)
		} else {
			w.Center()
		}
		attachToMain(a, w)
		if s.reuse {
			// Registrado DEPOIS do hook do attachToMain: no fecho o hook do
			// attach reabilita e foca a principal, e este cancela a destruição
			// e oculta. Na saída do app (appClosing) não cancela — o default
			// do Wails destrói a janela de verdade e o quit esvazia o mapa.
			w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
				if appClosing.Load() {
					return
				}
				e.Cancel()
				w.Hide()
			})
		}
	}
	return nil
}

// Close fecha a janela filha nomeada. Para a sidebar (logs), "fechar" é
// Hide — o reuso mantém o webview e a geometria; a destruição de verdade
// acontece só na saída do app (hook em bloco com appClosing setado). Janela
// ausente (nunca aberta) não é erro: quem chama está sincronizando estado de
// UI (o checkbox de logs desmarcando), não gerenciando ciclo de vida.
func Close(name string) error {
	if _, ok := specs[name]; !ok {
		return fmt.Errorf("janela desconhecida: %q", name)
	}
	a := application.Get()
	if a == nil {
		return fmt.Errorf("app não inicializado")
	}
	windowMu.Lock()
	defer windowMu.Unlock()
	if w, found := a.Window.GetByName(name); found {
		w.Close()
	}
	return nil
}

// sidebarGap é a folga entre a borda direita da principal e a janela de logs.
const sidebarGap = 8

// positionTopCenterOfMain ancora a janela modal no topo da principal e no
// centro horizontal dela: y = topo da principal, x = centro da principal menos
// metade da largura da filha. Sem principal (ou sem tela conhecida para o
// clamp) cai no Center() da tela. O clamp usa a área útil em DIPs da tela que
// contém a principal — a janela nunca nasce acima/fora da área utilizável.
func positionTopCenterOfMain(a *application.App, w application.Window, width int) {
	main, ok := a.Window.GetByName(MainWindowName)
	if !ok {
		w.Center()
		return
	}
	mx, my := main.Position()
	mw, _ := main.Size()
	x, y := topCenterPosition(mx, my, mw, width, workAreaAt(a, mx, my))
	w.SetPosition(x, y)
}

// topCenterPosition é a conta pura do ancoramento topo-centro relativo à
// principal, com clamp na área útil (Rect zerado = sem telas conhecidas: sem
// clamp). Separada para ser testável sem janela nativa.
func topCenterPosition(mainX, mainY, mainWidth, width int, wa application.Rect) (int, int) {
	x := mainX + (mainWidth-width)/2
	y := mainY
	if wa.Width > 0 {
		if x+width > wa.X+wa.Width {
			x = wa.X + wa.Width - width
		}
		if x < wa.X {
			x = wa.X
		}
		if y < wa.Y {
			y = wa.Y
		}
	}
	return x, y
}

// positionRightOfMain ancora a janela à direita da principal com a MESMA
// ALTURA dela (efeito sidebar: nasce e termina junto com a principal — a
// altura do spec é só o tamanho de criação, sobrescrito aqui). Depois é
// janela livre: arrastável e redimensionável. Position/Size/SetSize/
// SetPosition do v3 são DIPs, então a conta e o clamp usam a área útil em
// DIPs (Screen.WorkArea) — a física ficaria em outra escala de coordenadas.
//
// Sem espaço ao lado (principal maximizada, ou larga demais): borda direita
// da área útil, colada no topo e com a altura da área útil (a principal
// maximizada tem a workarea inteira como altura) — cobre a margem morta do
// conteúdo (layout limitado a 1440px), não a faixa da caption da principal
// (senão as duas barras de controles de janela empilham uma sobre a outra).
func positionRightOfMain(a *application.App, w application.Window, width int) {
	main, ok := a.Window.GetByName(MainWindowName)
	if !ok {
		w.Center()
		return
	}
	mx, my := main.Position()
	mw, mh := main.Size()
	h := mh
	x, y := mx+mw+sidebarGap, my

	wa := workAreaAt(a, x, y)
	if wa.Width > 0 {
		if h > wa.Height {
			h = wa.Height
		}
		if x+width > wa.X+wa.Width {
			x = wa.X + wa.Width - width
			y = wa.Y
		}
		if x < wa.X {
			x = wa.X
		}
		if y < wa.Y {
			y = wa.Y
		}
		if y+h > wa.Y+wa.Height {
			y = wa.Y + wa.Height - h
		}
	}
	w.SetSize(width, h)
	w.SetPosition(x, y)
}

// workAreaAt devolve a área útil (DIPs) da tela que contém o ponto — ou a
// primária quando nenhuma contém (ponto fora de todas). Rect zerado = sem
// telas conhecidas: o chamador posiciona sem clamp.
func workAreaAt(a *application.App, x, y int) application.Rect {
	screens := a.Screen.GetAll()
	if len(screens) == 0 {
		return application.Rect{}
	}
	target := screens[0]
	for _, s := range screens {
		if s.IsPrimary {
			target = s
		}
		b := s.Bounds
		if x >= b.X && x < b.X+b.Width && y >= b.Y && y < b.Y+b.Height {
			target = s
			break
		}
	}
	wa := target.WorkArea
	if wa.Width == 0 || wa.Height == 0 {
		wa = target.Bounds
	}
	return wa
}

// allWorkAreas devolve as áreas úteis (DIPs) de TODAS as telas conhecidas
// — vazio quando nenhuma. WorkArea zerada cai para Bounds (tela sem área
// útil definida), mesmo critério do workAreaAt.
func allWorkAreas(a *application.App) []application.Rect {
	screens := a.Screen.GetAll()
	areas := make([]application.Rect, 0, len(screens))
	for _, s := range screens {
		wa := s.WorkArea
		if wa.Width == 0 || wa.Height == 0 {
			wa = s.Bounds
		}
		areas = append(areas, wa)
	}
	return areas
}

// Medidas da titlebar do WindowChrome usadas no teste de utilizabilidade da
// sidebar: a faixa h-9 (36px) é o que o arrasto usa; 80px de largura e a
// metade da altura (18px) são o mínimo para agarrar/redimensionar.
const (
	sidebarTitlebar  = 36
	sidebarMinWidth  = 80
	sidebarMinHeight = 18
)

// sidebarUsable confere se o retângulo salvo da sidebar ainda é utilizável:
// a FAIXA DA TITLEBAR (r.X, r.Y, largura × 36) precisa ter no mínimo
// 80×18 px dentro de ALGUMA área útil. Preserva janelas estacionadas
// rente à borda (a titlebar segue à mostra); janela sem tela (monitor
// desconectado) ou com só um fio à mostra cai fora → o chamador reancora.
// Sem telas conhecidas (áreas vazias) devolve false: sem como julgar, reancora.
func sidebarUsable(r application.Rect, areas []application.Rect) bool {
	if r.Width <= 0 || r.Height <= 0 {
		return false
	}
	strip := application.Rect{X: r.X, Y: r.Y, Width: r.Width, Height: min(sidebarTitlebar, r.Height)}
	for _, wa := range areas {
		inter := strip.Intersect(wa)
		if inter.Width >= sidebarMinWidth && inter.Height >= sidebarMinHeight {
			return true
		}
	}
	return false
}

// restoreSidebar mantém a sidebar ONDE o usuário deixou (a geometria
// sobrevive ao Hide do reuso) e só reancora na principal quando a posição se
// perdeu — tela que sumiu, janela sem área agarrável. Valida ANTES do Show
// para a janela não reaparecer em lugar errado.
func restoreSidebar(a *application.App, w application.Window, width int) {
	x, y := w.Position()
	ww, wh := w.Size()
	saved := application.Rect{X: x, Y: y, Width: ww, Height: wh}
	if sidebarUsable(saved, allWorkAreas(a)) {
		return
	}
	positionRightOfMain(a, w, width)
}

// registerAboutEvents liga os eventos da janela Sobre às URLs da
// whitelist. sync.Once: o bus do app é global — o registro vale para
// todas as aberturas (e janelas HTML recriam a cada ciclo). O Sender do
// CustomEvent carrega o nome da janela emissora — só o próprio Sobre é
// atendido.
var aboutEventsOnce sync.Once

func registerAboutEvents(a *application.App) {
	aboutEventsOnce.Do(func() {
		on := func(name, url string) {
			a.Event.On(name, func(e *application.CustomEvent) {
				if e.Sender != "about" {
					return
				}
				if err := OpenExternal(url); err != nil {
					a.Logger.Error("abrir navegador", "janela", "Sobre", "error", err)
				}
			})
		}
		on(aboutOpenSource, RepositoryURL)
		on(aboutOpenReleases, ReleasesURL)
	})
}

// aboutHTML monta o documento da janela Sobre: o logo em base64 entra no
// lugar do {{LOGO_IMG}} — o conteúdo inteiro já está pronto no primeiro
// quadro (zero fetch, binding ou hidratação).
func aboutHTML() string {
	img := ""
	if len(logoUS) > 0 {
		img = fmt.Sprintf(
			`<img class="logo" alt="FINAL FANTASY X | X-2 HD Remaster" src="data:image/png;base64,%s"/>`,
			base64.StdEncoding.EncodeToString(logoUS))
	}
	return strings.Replace(aboutHTMLSrc, "{{LOGO_IMG}}", img, 1)
}

// attachToMain liga a filha MODAL à principal (doc: Multiple Windows ▸
// Parent-Child Relationships): no Windows vira owner real
// (GWLP_HWNDPARENT) — a filha fica acima, acompanha a principal e a
// principal é desabilitada enquanto a filha está aberta (modal-like).
// Se a principal cair, o hook fecha as filhas junto.
//
// A janela de LOGS não passa por aqui (sidebar: sem AttachModal) — mas
// usa o mesmo hook de fechamento em bloco (ensureCloseChildrenHook).
func attachToMain(a *application.App, w *application.WebviewWindow) {
	parent, ok := a.Window.GetByName(MainWindowName)
	if !ok {
		return
	}
	ensureCloseChildrenHook(a)
	parent.AttachModal(w)
	// Devolução do foco: o Wails só reabilita a owner DEPOIS do
	// DestroyWindow (defer do 2º WM_CLOSE) — no instante da destruição
	// a principal ainda está DESABILITADA e o Windows entrega a ativação
	// para a janela de OUTRO app. Este hook roda ANTES: HandleWindowEvent
	// processa hooks sincronos primeiro e só então os listeners — entre
	// eles o listener interno (WindowClosing) que dispara a destruição.
	// Reabilitar e focar a principal aqui deixa a ativação já nela
	// quando a filha morre (o defer do Wails vira re-enable inofensivo).
	w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		parent.SetEnabled(true)
		parent.Focus()
	})
}

// ensureCloseChildrenHook garante (uma única vez) que o fecho da principal
// fecha TODAS as filhas abertas — cobre Linux (AttachModal é no-op lá) e o
// caso de o SO destruir a principal sem passar pelo fluxo de owner do
// Windows. Vale para modais (via attachToMain) e para a lateral de logs.
func ensureCloseChildrenHook(a *application.App) {
	parent, ok := a.Window.GetByName(MainWindowName)
	if !ok {
		return
	}
	closeChildrenHook.Do(func() {
		parent.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
			// Saída do app: desarma o Cancel() do reuso (appClosing) para a
			// sidebar e a config ocultas morrerem de verdade aqui — elas
			// sobreviveriam ao fluxo e o quit não esvaziaria o windowMap.
			appClosing.Store(true)
			for name := range specs {
				if child, found := a.Window.GetByName(name); found {
					child.Close()
				}
			}
		})
	})
}

// OpenExternal abre uma URL no navegador padrão — só URLs conhecidas
// (whitelist): o frontend jamais decide sozinho o que é aberto fora do app.
func OpenExternal(url string) error {
	switch url {
	case RepositoryURL, ReleasesURL:
	default:
		return fmt.Errorf("URL não permitida: %s", url)
	}
	a := application.Get()
	if a == nil {
		return fmt.Errorf("app não inicializado")
	}
	if err := a.Browser.OpenURL(url); err != nil {
		return fmt.Errorf("abrir navegador: %w", err)
	}
	return nil
}
