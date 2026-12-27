package appwindows

import "testing"

// TestWindowKeepsApplicationMenu: no Linux o Wails v3.1.0 anexa o menu da
// aplicacao a toda janela (ignora UseApplicationMenu); InstallMenuOnlyOnMain
// marca as secundarias (filhas e updater) com SetMenu(nil), entao so a
// principal ("main") pode manter o menu.
func TestWindowKeepsApplicationMenu(t *testing.T) {
	if !windowKeepsApplicationMenu(MainWindowName) {
		t.Fatal("a janela principal deve manter o menu da aplicacao")
	}
	for _, name := range []string{"", "config", "multi-export", "about", "logs", "updater"} {
		if windowKeepsApplicationMenu(name) {
			t.Errorf("janela secundaria %q nao deve manter o menu da aplicacao", name)
		}
	}
}
