package service

// Camada de COMPATIBILIDADE da façade: mantém disponíveis, em
// internal/families/white/service, os nomes que o app, o menu, o CLI e os
// bindings já usavam antes da divisão em pacotes por domínio.
//
// Nada aqui tem lógica: são aliases de tipo, constantes e atalhos para as
// funções dos domínios.

import (
	"ffresources/internal/families/white/service/artifact"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/export"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/images"
	"ffresources/internal/families/white/service/text"
)

// DTOs e erros de domínio.
type (
	ArtifactOpResult      = artifact.ArtifactOpResult
	DataEntry             = core.DataEntry
	ExportPlanItem        = export.ExportPlanItem
	FilelistExtractResult = core.FilelistExtractResult
	FilelistConflictError = filelist.FilelistConflictError
	GameRootValidation    = filelist.GameRootValidation
	ImageContainerListing = images.ImageContainerListing
	InsertItem            = filelist.InsertItem
	InsertOutcome         = filelist.InsertOutcome
	XfvDocument           = images.XfvDocument
	XfvQuadDTO            = images.XfvQuadDTO
	XfvQuadEditDTO        = images.XfvQuadEditDTO
	XfvRecordDTO          = images.XfvRecordDTO
	XfvTextureGroup       = images.XfvTextureGroup
)

// Prefixos do dedupe/dupe de artefato.
const (
	ArtifactPrefixDedupe = artifact.ArtifactPrefixDedupe
	ArtifactPrefixDupe   = artifact.ArtifactPrefixDupe
)

// Atalhos usados pelo menu e pelo CLI.
var (
	ArtifactPrefixedPath = artifact.ArtifactPrefixedPath

	DetectContainer        = core.DetectContainer
	DetectWpdZtr           = core.DetectWpdZtr
	ParseUnitFileName      = core.ParseUnitFileName
	SplitRel               = core.SplitRel
	ImagePairPath          = core.ImagePairPath
	TranslatedImagesRoot   = core.TranslatedImagesRoot
	TranslatedTextBaseRoot = core.TranslatedTextBaseRoot
	TranslatedTextRoot     = text.TranslatedTextRoot
)
