// Package service é a FACADE do jogo White (FFXIII): agrega os serviços de
// domínio e é o único ponto que o app Wails (e o menu/CLI) conhece.
//
// Domínios (cada um no seu pacote):
//
//	filelist — descoberta, índice, árvore, zona, baseline, patch, ledger,
//	           inserção no white bin e extração para data/.
//	text     — unidades de texto (ZTR/WPD), coleção de data/partN, import
//	           (arquivo, nó e lote), validação, lint e busca.
//	images   — WPD/TRB/faces, import de DDS, quads XFV, validação e preview YKD.
//	export   — lote de exportação por artefato.
//	catalog  — catálogo de tags do editor.
//	artifact — dedupe/dupe de artefato importado.
//
// Orchestrator concentra o que cruza domínios ou fala com o app (config da
// part, raiz do jogo e eventos); também é embutido pela façade.
//
// core guarda os tipos e helpers compartilhados (refs de imagem, unidades,
// codecs de texto, baseline, índices de filelist) e o barramento de
// invalidação entre os domínios.
//
// Os CODECS ficam em white/codecs; a configuração de execução e as
// particularidades de partN, em white/profile. Este pacote não conhece o app
// Wails: o app expõe uma casca fina que delega para cá.
package service

import (
	"ffresources/internal/families/white/service/artifact"
	"ffresources/internal/families/white/service/catalog"
	"ffresources/internal/families/white/service/export"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/families/white/service/text"
)

// Service agrega os serviços de domínio do White. Os métodos de cada domínio
// são promovidos para a façade e, daí, para o binding do app.
//
// Zero value = todos os domínios sem progresso (testes/CLI), como antes.
type Service struct {
	Orchestrator
	filelist.FilelistService
	text.TextService
	images.ImageService
	export.ExportService
	catalog.CatalogService
	artifact.ArtifactService
}

// New monta o serviço com a ponte de progresso ligada aos eventos do Wails.
func New() *Service {
	d := newDeps()
	return &Service{
		TextService:     text.NewTextService(d.progress),
		ImageService:    images.NewImageService(d.progress),
		ExportService:   export.NewExportService(d.progress),
		FilelistService: filelist.FilelistService{},
		CatalogService:  catalog.CatalogService{},
		ArtifactService: artifact.ArtifactService{},
	}
}
