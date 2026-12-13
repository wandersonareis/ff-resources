// Package modslayout centraliza o layout de pastas do overlay de mods —
// o pedaço comum entre os apps (FFX hoje; FF13 quando migrar para o mesmo
// sistema). O pacote é NEUTRO: não conhece família, jogo nem o tipo de
// plataforma; o "segmento" que separa as cópias é uma string opaca
// (steam/ps3/ps4 no FFX, as parts do FF13 no futuro).
//
// Layout:
//
//	<Root>/
//	  translated/          artefatos de tradução (compartilhados)
//	  images/              imagens extraídas (compartilhadas)
//	  exports/             raiz ÚNICA dos artefatos de exportação (global)
//	  <BinarySegment>/     binários/overlay da plataforma ativa
//	    <caminho do jogo>
//
// A pasta exports/ NÃO tem subpasta de plataforma: a separação por
// plataforma vai no NOME do arquivo de texto (…_<plataforma>.<ext>, ver
// shared/artifact.ArtifactNameSpec). BinarySegment é o segmento dos
// BINÁRIOS do jogo (normalmente igual a Platform, mas plataformas cujo
// overlay precisa de um prefixo próprio dentro do subtree — ex.: o
// "<TITLE_ID>/romfs" do Nintendo Switch — usam um BinarySegment composto
// ("nsw/<TITLE_ID>/romfs")).
//
// Root e ExportsRoot vêm do config do app (ModsLocation/ExportsLocation);
// ExportsRoot vazio deriva <Root>/exports.
package modslayout

import (
	"path/filepath"
	"strings"
)

const (
	// FolderName é o nome da pasta raiz do overlay de tradução.
	FolderName = "mods"
	// TranslatedDir guarda os artefatos de tradução (texto e imagens).
	TranslatedDir = "translated"
	// ImagesDir guarda os artefatos de imagem extraídos (.dds/.png).
	ImagesDir = "images"
	// ExportsDir guarda os artefatos de exportação de texto
	// (JSON/.strings/CSV/XLSX/PO e macrodic) — pasta única; a plataforma
	// vai no nome do arquivo, não numa subpasta.
	ExportsDir = "exports"
	// DataDir é a pasta de dados do jogo ao lado do executável.
	DataDir = "data"
)

// Layout resolve os caminhos do overlay de mods de um app.
type Layout struct {
	root     string
	platform string
	// binarySegment é o segmento dos binários do jogo sob a raiz; vazio
	// cai para platform (caso comum).
	binarySegment string
	exportsRoot   string
}

// New monta um Layout sanitizando os caminhos (espaços fora, caminho
// limpo). Platform vazia não separa nada (o diretório da plataforma fica
// igual à raiz). O segmento de binário é o próprio platform.
func New(root, platform, exportsRoot string) Layout {
	return NewWithBinarySegment(root, platform, "", exportsRoot)
}

// NewWithBinarySegment monta um Layout com segmento de binário próprio
// (ex.: "nsw/<TITLE_ID>/romfs"): PlatformDir/PathFor usam esse segmento,
// enquanto ExportsDir continua usando platform. BinarySegment vazio
// (ou só espaços) volta a ser platform.
func NewWithBinarySegment(root, platform, binarySegment, exportsRoot string) Layout {
	l := Layout{
		root:        sanitize(root),
		platform:    sanitize(platform),
		exportsRoot: sanitize(exportsRoot),
	}
	l.binarySegment = sanitize(binarySegment)
	if l.binarySegment == "" {
		l.binarySegment = l.platform
	}
	return l
}

// sanitize normaliza um caminho de config: vazio continua vazio e um valor
// relativo é mantido como veio (só limpo).
func sanitize(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

// Root devolve a raiz do overlay ("" quando ainda não configurada).
func (l Layout) Root() string { return l.root }

// Platform devolve o segmento da plataforma ativa (o default do segmento
// de binários; exports/ não o usa mais — a plataforma vai no nome).
func (l Layout) Platform() string { return l.platform }

// BinarySegment devolve o segmento dos binários do jogo sob a raiz
// (platform, salvo quando a plataforma exige um prefixo próprio).
func (l Layout) BinarySegment() string {
	if l.binarySegment != "" {
		return l.binarySegment
	}
	return l.platform
}

// ExportsRoot devolve a raiz dos artefatos de exportação: o valor do config
// ou o default <Root>/exports.
func (l Layout) ExportsRoot() string {
	if l.exportsRoot != "" {
		return l.exportsRoot
	}
	return DefaultExportsDir(l.root)
}

// PlatformDir devolve <Root>/<BinarySegment> — onde vivem os binários do
// overlay e os caminhos internos do jogo.
func (l Layout) PlatformDir() string {
	if l.root == "" {
		return ""
	}
	return filepath.Join(l.root, l.BinarySegment())
}

// PathFor devolve o destino de gravação de um caminho relativo do jogo:
// <Root>/<BinarySegment>/<rel>. Caminho absoluto não é esperado aqui (o
// chamador sempre passa o caminho interno do jogo).
func (l Layout) PathFor(rel string) string {
	dir := l.PlatformDir()
	if dir == "" {
		return ""
	}
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	return filepath.Join(dir, rel)
}

// TranslatedDir devolve <Root>/translated.
func (l Layout) TranslatedDir() string {
	return DefaultTranslatedDir(l.root)
}

// ImagesDir devolve <Root>/images.
func (l Layout) ImagesDir() string {
	if l.root == "" {
		return ""
	}
	return filepath.Join(l.root, ImagesDir)
}

// ExportsDir devolve a pasta ÚNICA dos artefatos de exportação: a própria
// ExportsRoot, sem subpasta de plataforma. A separação por plataforma é
// do NOME do arquivo (shared/artifact.ArtifactNameSpec), não do caminho.
func (l Layout) ExportsDir() string {
	return l.ExportsRoot()
}

// DefaultTranslatedDir deriva a pasta de tradução de uma raiz de mods:
// <Root>/translated.
func DefaultTranslatedDir(root string) string {
	root = sanitize(root)
	if root == "" {
		return ""
	}
	return filepath.Join(root, TranslatedDir)
}

// DefaultExportsDir deriva a raiz de exportação de uma raiz de mods:
// <Root>/exports.
func DefaultExportsDir(root string) string {
	root = sanitize(root)
	if root == "" {
		return ""
	}
	return filepath.Join(root, ExportsDir)
}
