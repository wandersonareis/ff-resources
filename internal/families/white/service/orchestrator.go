package service

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/text"
)

// Orchestrator reúne as operações que cruzam domínios ou falam com o app:
// configuração da part, raiz do jogo e eventos. É embutido pela façade, que
// continua sendo o único serviço registrado no Wails.
//
// Os métodos mantêm receivers por valor para que Service{} (zero value,
// usado por menu/CLI e por seletores do app) continue funcionando.
type Orchestrator struct {
	session *config.Session
}

// env devolve o snapshot ativo da sessão (ou um Env novo do config).
func (o Orchestrator) env() *common.Env {
	if o.session != nil {
		return o.session.Env()
	}
	return config.LoadEnv()
}

// ActivePart devolve a part ativa da sessão.
func (o Orchestrator) ActivePart() string {
	if o.session != nil {
		return o.session.ActivePart()
	}
	return o.env().Part()
}

// ReloadSession reconstrói o snapshot ativo (usado após mudanças de config
// feitas diretamente pelo app, como SetPlatform).
func (o Orchestrator) ReloadSession() *common.Env {
	if o.session != nil {
		return o.session.Reload()
	}
	return config.LoadEnv()
}

// SetGameRoot persiste a pasta de instalação da part e invalida o conteúdo
// cacheado dela. O evento GameRootChanged faz a aba da part recarregar a frio
// (o seletor de executável vive na janela de config, outra árvore React).
func (o Orchestrator) SetGameRoot(part, root string) error {
	part = config.NormalizePart(part)
	root = strings.TrimSpace(root)
	if err := config.SetGameRoot(part, root); err != nil {
		return err
	}
	o.ReloadSession()
	emitEvent("GameRootChanged", map[string]any{"part": part, "root": root})
	return nil
}

// PREFERÊNCIA DE MODS (a flag enableMods) e PART ATIVA.
//
// enableMods: ligada = a tabela mostra a TRADUÇÃO (mods/); desligada = mostra
// o pristine de data/. A preferência é PERSISTIDA no ff13.config.json e vale
// para as janelas todas — o eco AppConfigChanged distribui o valor (cada
// janela tem a sua instância do store).
//
// O EXPORTE não muda com a flag: ele sempre usa source (pristine) e target
// (tradução).
//
// A part ativa é estado de EXECUÇÃO (não config): a aba principal manda a part
// que está na tela e o ConfigSnapshot a devolve. É assim que a janela de
// config (outro React root, outra instância do store) mostra a instalação da
// part certa sem acoplamento entre janelas.

// SetActivePart registra a part ativa (a aba mandou) e re-emite o snapshot:
// as janelas precisam do valor (o da config mostra a instalação da part).
func (o Orchestrator) SetActivePart(part string) {
	if o.session != nil {
		o.session.SetActivePart(part)
	}
	emitEvent("AppConfigChanged", text.ConfigSnapshotForEnv(o.env()))
}

// SetDefaultLanguage persiste o idioma fonte e invalida tudo que foi
// construído a partir dele: unidades de texto (o primário pode mudar),
// inventário de imagens, busca e caches derivados. O frontend recebe o eco
// AppConfigChanged e recarrega a aba.
func (o Orchestrator) SetDefaultLanguage(lang string) error {
	if err := config.SetDefaultLanguage(lang); err != nil {
		return err
	}
	o.ReloadSession()
	emitEvent("AppConfigChanged", text.ConfigSnapshotForEnv(o.env()))
	return nil
}

// SetTargetLanguage persiste o idioma alvo. Não há cache de dados a invalidar:
// o alvo só muda o rótulo/linha do artefato.
func (o Orchestrator) SetTargetLanguage(lang string) error {
	if err := config.SetTargetLanguage(lang); err != nil {
		return err
	}
	o.ReloadSession()
	emitEvent("AppConfigChanged", text.ConfigSnapshotForEnv(o.env()))
	return nil
}

// SetEnableMods persiste a preferência e re-emite o snapshot.
//
// A coleção de dados NÃO é invalidada aqui: o conteúdo cacheado guarda o
// pristine E a tradução (a flag só decide qual dos dois a tabela mostra), e
// essa escolha acontece na leitura. Invalidar custaria uma releitura de
// disco sem mudar nada.
func (o Orchestrator) SetEnableMods(enabled bool) error {
	if err := config.SetEnableMods(enabled); err != nil {
		return err
	}
	o.ReloadSession()
	emitEvent("AppConfigChanged", text.ConfigSnapshotForEnv(o.env()))
	return nil
}

// ResolveEnableModsChange publica a DECISÃO da guarda de edições não salvas.
//
// O backend não aplica nada aqui: ele publica o pedido (enabled + decision)
// e a janela PRINCIPAL — dona dos rascunhos — executa salvar/descartar e só
// então chama SetEnableMods. "save" que falha deixa o rascunho sujo e o
// toggle não aplica.
func (Orchestrator) ResolveEnableModsChange(enabled bool, decision string) {
	emitEvent("EnableModsChange", map[string]any{
		"enabled":  enabled,
		"decision": decision,
	})
}

// EmitAppConfigChanged publica o eco de configuração para as OUTRAS janelas.
func (o Orchestrator) EmitAppConfigChanged() {
	emitEvent("AppConfigChanged", text.ConfigSnapshotForEnv(o.env()))
}

// emitEvent publica um evento do app (nil-safe: fora do app - teste, CLI -
// não emite nada).
func emitEvent(name string, payload any) {
	a := application.Get()
	if a == nil {
		return
	}
	a.Event.Emit(name, payload)
}

// notifyWarn publica um AVISO no frontend (evento "Notify") — o mesmo
// contrato do notificador do FFX (message + severity): o ProgressNotifier
// do frontend transforma em toast.
func notifyWarn(message string) {
	emitEvent("Notify", map[string]any{
		"message":  message,
		"severity": "warn",
	})
}
