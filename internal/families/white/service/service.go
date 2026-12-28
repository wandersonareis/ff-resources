package service

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/artifact"
	"ffresources/internal/families/white/service/catalog"
	"ffresources/internal/families/white/service/export"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/families/white/service/text"
)

// Service agrega os serviços de domínio do White. Os métodos de cada domínio
// são promovidos para a fachada e, daí, para o binding do app.
type Service struct {
	Orchestrator
	filelist.FilelistService
	text.TextService
	images.ImageService
	export.ExportService
	catalog.CatalogService
	artifact.ArtifactService
}

// New monta o serviço com a ponte de progresso ligada aos eventos do Wails e
// a sessão ativa (snapshot Env reconstruído a cada mudança de config).
func New() *Service {
	d := newDeps()
	session := config.NewSession()
	envFn := session.Env
	textSvc := text.NewTextService(d.progress)
	textSvc.SetEnvProvider(envFn)
	imgSvc := images.NewImageService(d.progress)
	imgSvc.SetEnvProvider(envFn)
	expSvc := export.NewExportService(d.progress)
	expSvc.SetEnvProvider(envFn)
	flSvc := filelist.FilelistService{}
	flSvc.SetEnvProvider(envFn)
	catSvc := catalog.CatalogService{}
	catSvc.SetEnvProvider(envFn)
	artSvc := artifact.ArtifactService{}
	artSvc.SetEnvProvider(envFn)
	return &Service{
		Orchestrator:    Orchestrator{session: session},
		TextService:     textSvc,
		ImageService:    imgSvc,
		ExportService:   expSvc,
		FilelistService: flSvc,
		CatalogService:  catSvc,
		ArtifactService: artSvc,
	}
}

// NewForEnv monta um serviço com contexto fixo (testes/CLI/paralelismo): as
// operações usam exatamente o Env informado.
func NewForEnv(env *common.Env) *Service {
	s := New()
	envFn := func() *common.Env { return env }
	s.Orchestrator.session = nil
	s.SetEnvProvider(envFn)
	return s
}

// Env devolve o snapshot ativo da sessão do serviço.
func (s *Service) Env() *common.Env { return s.Orchestrator.env() }

// SetEnvProvider propaga um provedor de Env para todos os domínios.
func (s *Service) SetEnvProvider(fn func() *common.Env) {
	s.FilelistService.SetEnvProvider(fn)
	s.TextService.SetEnvProvider(fn)
	s.ImageService.SetEnvProvider(fn)
	s.ExportService.SetEnvProvider(fn)
	s.CatalogService.SetEnvProvider(fn)
	s.ArtifactService.SetEnvProvider(fn)
}
