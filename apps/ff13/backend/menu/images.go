package menu

import (
	"ffresources/internal/platform/appwindows"
)

// onExtractImages é Imagens ▸ Extrair imagens…: só abre a janela filha
// compartilhada (/w/#image-extract) — o arquivo é apontado, as imagens são
// escolhidas e o formato é definido dentro da tela, sem depender de aba
// ativa nem de part (o fluxo apontado grava ao lado do binário).
func (c *Controller) onExtractImages() {
	if err := appwindows.Open("image-extract"); err != nil {
		fail("Extrair imagens", err)
	}
}

// onImportImages é Imagens ▸ Importar imagens…: só abre a janela filha
// compartilhada (/w/#image-import) — o binário é apontado, o .dds é escolhido
// e validado dentro da tela, sem depender de aba ativa nem de part (a saída
// é a pasta imported/ ao lado do binário, reaproveitável por todos os
// importados da mesma origem).
func (c *Controller) onImportImages() {
	if err := appwindows.Open("image-import"); err != nil {
		fail("Importar imagens", err)
	}
}

// onExportTextScreen é Texto ▸ Exportar texto…: só abre a janela filha
// compartilhada (/w/#text-export) — o fluxo apontado avulso.
func (c *Controller) onExportTextScreen() {
	if err := appwindows.Open("text-export"); err != nil {
		fail("Exportar texto", err)
	}
}
