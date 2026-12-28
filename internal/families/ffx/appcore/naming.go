// Nomes de saída das operações arquivo→arquivo — as convenções do frontend
// (services/export_paths.go e formatters), aplicadas AO LADO do arquivo
// apontado:
//
//   - export de texto: o NOME CANÔNICO que o frontend usaria para o mesmo
//     escopo (event_<id>_all_localizations[_<v>].json, <key>_all_…,
//     macro_dictionary_all_…, help_<painel>_all_…), com o sufixo de versão
//     de common.WithVersionSuffixFor;
//   - extração de imagem: <stem>.dds / <stem>.png;
//   - import: imported/<basename real> ao lado de CADA binário;
//   - dedupe/dupe: dedupe_<stem>.<ext> / dupe_<stem>.<ext>.
//
// Colisão: a política padrão NÃO sobrescreve (CollisionFail devolve
// StatusCollision e o chamador decide); CollisionPrefix prefixa
// (export_/extract_); CollisionOverwrite grava por cima.
package appcore

import (
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/pointedimport"
)

// Prefixos por operação — a identidade de origem num directory listing.
const (
	PrefixExport  = "export_"
	PrefixExtract = "extract_"
	PrefixDedupe  = "dedupe_"
	PrefixDupe    = "dupe_"

	// ImportDir é a pasta criada ao lado do binário no import — a mesma
	// convenção reaproveitável de shared/pointedimport (todos os apps).
	ImportDir = pointedimport.DirName
)

// ExportBaseName devolve o nome canônico do artefato de export para o
// escopo de UMA entrada (a régua de nomes do frontend, ver
// services/export_paths.go): events usa event_<id>_…, o bulk de macro é o
// dicionário inteiro (o container é um artefato só), painéis de help
// ganham o prefixo help_ e o resto usa a própria chave da Collection.
func ExportBaseName(env *common.Env, kind string, version common.GameVersion, key string, format ArtifactFormat) (string, error) {
	langSuffix, err := common.ArtifactLanguageSuffix()
	if err != nil {
		return "", err
	}
	// A convenção do nome é a do núcleo compartilhado
	// (shared/artifact.ArtifactNameSpec) — aqui só se traduz kind/chave
	// para base/escopo; versão e plataforma ativa entram pelos campos
	// próprios, plataforma por último como em exports/.
	spec := formatters.ArtifactNameSpec{
		LangSuffix: langSuffix,
		Qualifiers: []string{strings.TrimPrefix(version.Suffix(), "_")},
		Platform:   env.Platform().String(),
	}
	switch kind {
	case services.KindEvents:
		spec.Base, spec.IDs = "event", []string{key}
	case services.KindMacro:
		// O container é um artefato só por localização (todos os chunks).
		spec.Base = "macro_dictionary"
	case services.KindHelp:
		spec.Base, spec.IDs = "help", []string{key}
	default:
		// objects/lockit/battletext/cloud/tutorial/menumain: a chave da
		// Collection é o basename do arquivo (ou o id do layout).
		spec.Base = key
	}
	return spec.FileName(format.Ext())
}

// PointedTextBaseName é a régua de nome do export AVULSO da tela "Exportar
// texto" (dedupe OFF): o nome do PRÓPRIO binário (sem extensão) + a extensão
// do formato escolhido — "txtres_us.ztr" → "txtres_us.strings",
// "event.bin" → "event.json". É o "mesmo nome do binário no formato
// escolhido" pedido para o fluxo apontado.
func PointedTextBaseName(input string, format ArtifactFormat) string {
	stem := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	return stem + "." + format.Ext()
}

// ExportOutputPath resolve o destino do export ao lado da entrada, com a
// política de colisão aplicada. existed devolve se o destino escolhido já
// existia ANTES da gravação (o chamador marca StatusOverwritten).
func ExportOutputPath(input, baseName string, policy CollisionPolicy) (out string, existed bool) {
	dir := filepath.Dir(input)
	name := baseName
	if fileExists(filepath.Join(dir, name)) {
		existed = true
		switch policy {
		case CollisionPrefix:
			name = PrefixExport + name
		case CollisionOverwrite:
			// mantém o nome
		case CollisionFail:
			return filepath.Join(dir, name), true
		}
	}
	return filepath.Join(dir, name), existed && policy != CollisionPrefix
}

// ExtractImageOutputPath resolve o destino da extração de imagem
// (<stem>.dds/.png ao lado do .dds.phyre), com a mesma régua de colisão do
// export (prefixo extract_).
func ExtractImageOutputPath(phyrePath string, artifact ImageArtifact, policy CollisionPolicy) (out string, existed bool) {
	dir := filepath.Dir(phyrePath)
	stem := strings.TrimSuffix(filepath.Base(phyrePath), ".dds.phyre")
	if !strings.EqualFold(filepath.Ext(phyrePath), ".phyre") {
		stem = strings.TrimSuffix(filepath.Base(phyrePath), filepath.Ext(phyrePath))
	}
	name := stem + artifact.Ext()
	if fileExists(filepath.Join(dir, name)) {
		existed = true
		switch policy {
		case CollisionPrefix:
			name = PrefixExtract + name
		case CollisionOverwrite:
		case CollisionFail:
			return filepath.Join(dir, name), true
		}
	}
	return filepath.Join(dir, name), existed && policy != CollisionPrefix
}

// ImportOutputPath resolve o destino do import: imported/<basename real>
// ao lado do próprio binário apontado (cada binário do lote grava na sua
// pasta — a origem preservada, sem colisão entre homônimos de pastas
// diferentes). A convenção mora em shared/pointedimport (reaproveitável por
// todos os apps); a política de colisão não muda o destino do import (o nome
// é o real do container), só o existed devolvido para o chamador confirmar.
func ImportOutputPath(binaryPath string, _ CollisionPolicy) (out string, existed bool) {
	target := pointedimport.OutputPath(binaryPath)
	return target, fileExists(target)
}

// ArtifactPrefixedPath resolve o destino do dedupe/dupe: prefixo fixo
// (PrefixDedupe/PrefixDupe) e SOBRESCRITA por design — a política é sempre
// CollisionOverwrite; existia é só para o chamador confirmar antes.
func ArtifactPrefixedPath(artifactPath, prefix string) string {
	base := filepath.Base(artifactPath)
	return filepath.Join(filepath.Dir(artifactPath), prefix+base)
}

// PrefixedPath é AliasArtifactPrefixedPath para os chamadores do menu/CLI.
func PrefixedPath(artifactPath, prefix string) string {
	return ArtifactPrefixedPath(artifactPath, prefix)
}

// fileExists informa se o caminho existe (qualquer erro conta como não).
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
