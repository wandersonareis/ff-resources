// Dedupe/Dupe: operações de artefato (.json/.strings) arquivo→arquivo.
//
//	DEDUPE — ler o arquivo, expandir as refs que já existem e REESCREVER
//	colapsando os textos repetidos em referência "$hash" (o marshal do
//	app): saída dedupe_<stem>.<ext>.
//
//	DUPE — ler o arquivo (as refs "$hash" saem expandidas pelo Unmarshal)
//	e reescrever com TODO o texto literal, sem colapsar nada: saída
//	dupe_<stem>.<ext>.
//
// Ambos SOBRESCRVEM o destino por design (o nome já é prefixado) — o
// chamador (menu) pergunta a certeza antes; o appcore apenas grava.
package appcore

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

// ArtifactRequest é o pedido dedupe/dupe (um artefato por chamada — o menu
// itera a seleção).
type ArtifactRequest struct {
	// Path é o artefato .json/.strings apontado.
	Path string
	// Langs filtra os idiomas (nil/vazio = todos).
	Langs []string
	// WriteVersion é a gramática de saída pedida: 0 = manter a da
	// entrada (v2 fica v2, v3 fica v3, v1 sobe para a atual — a
	// política das ferramentas avulsas); 2 ou 3 explícito nunca
	// rebaixa abaixo da mantida.
	WriteVersion int
}

// ArtifactProbe é a leitura prévia do atalho dedupe/dupe: o menu usa
// para o aviso de incompatibilidade (outro app) e para a escolha de
// versão ANTES de gravar.
type ArtifactProbe struct {
	// Format é o formato detectado (extensão), "" quando mismatch.
	Format      string
	FromVersion int
	Compatible  bool
	// Mismatch/Reason: arquivo que o atalho não atende (formato fora
	// de .json/.strings, ilegível, sem entradas).
	Mismatch bool
	Reason   string
}

// DedupeArtifact colapsa textos repetidos do artefato em refs "$hash".
// A saída é dedupe_<stem>.<ext> ao lado da entrada.
func DedupeArtifact(ctx context.Context, env *common.Env, req ArtifactRequest) (FileOutcome, error) {
	return artifactOp(ctx, env, req, PrefixDedupe, "dedupe")
}

// DupeArtifact resolve os hashes de conteúdo do artefato de volta ao texto
// completo (marshal sem dedup). A saída é dupe_<stem>.<ext>.
func DupeArtifact(ctx context.Context, env *common.Env, req ArtifactRequest) (FileOutcome, error) {
	return artifactOp(ctx, env, req, PrefixDupe, "dupe")
}

// dedupeRead é a leitura comum do atalho (probe e execução): detecta,
// lê com o perfil do app (guarda de prefixos + identidade) e devolve o
// par declarado no documento quando há. mismatch != "" = o atalho não
// atende o arquivo (o motivo vai para o diálogo). O parse EXPANDE as
// refs "$hash" atuais pela tabela do próprio arquivo — a Collection é
// sempre texto completo, não importa o estado do artefato escolhido.
func dedupeRead(env *common.Env, path string) (dto.Collection, formatters.DocumentInfo, formatters.Options, string) {
	opts := env.ArtifactOptions(nil)
	opts.StrictSource = false
	opts.CheckWrite = nil
	d, err := DetectFile(path)
	if err != nil {
		return nil, formatters.DocumentInfo{}, opts, err.Error()
	}
	if d.Format != FormatArtifactJSON && d.Format != FormatArtifactStrings {
		return nil, formatters.DocumentInfo{}, opts, Incompatible(path, "artefato .json ou .strings", d.Format.String(),
			"operação dedupe só roda em artefato de texto").Error()
	}
	rf, ok := formatters.Get(d.Format.artifactRegistryKey())
	if !ok {
		return nil, formatters.DocumentInfo{}, opts, Incompatible(path, "artefato .json ou .strings", d.Format.String(),
			"operação dedupe só roda em artefato de texto").Error()
	}
	c, info, err := formatters.ReadInfo(rf, path, opts)
	if err != nil {
		return nil, formatters.DocumentInfo{}, opts, fmt.Sprintf("falha ao analisar artefato: %v", err)
	}
	if len(c) == 0 {
		return nil, formatters.DocumentInfo{}, opts, "arquivo sem entradas"
	}
	// O conversor avulso também é do app: a conversão de origem legada
	// (v1/v2/v3) para a v4 usa o hook gtk1 do FFX, não o upgrade padrão do
	// shared (que não conhece title/version do jogo).
	opts.RowKey = env.TextRowKey(artifactGameVersion(env, c))
	if info.Declared {
		opts.SourceLang = info.SourceLang
		opts.TargetLang = info.TargetLang
		opts.TargetLanguageName = info.TargetLang
	}
	return c, info, opts, ""
}

// artifactGameVersion devolve a versão do jogo declarada nas metadata.keys
// do artefato (o primeiro segmento, a mesma convenção do artifactTarget) e,
// sem key reconhecível, a versão ativa do app. É o contexto que o hook gtk1
// do conversor avulso usa para preencher title/version da row convertida.
func artifactGameVersion(env *common.Env, c dto.Collection) common.GameVersion {
	for _, id := range c.SortedKeys() {
		p, ok := dto.ParseKey(strings.TrimSpace(c[id].Metadata.Key))
		if !ok {
			continue
		}
		if v, err := common.ParseGameVersionStrict(p.Version); err == nil {
			return v
		}
	}
	return env.Version()
}

func dedupeFromVersion(info formatters.DocumentInfo) int {
	if info.FormatVersion == 0 {
		return 1
	}
	return info.FormatVersion
}

// ProbeArtifact é a leitura prévia do menu: formato, versão detectada
// e compatibilidade com ESTE app (guarda de prefixos da Metadata.Key).
func ProbeArtifact(env *common.Env, path string) ArtifactProbe {
	c, info, opts, mismatch := dedupeRead(env, path)
	probe := ArtifactProbe{
		Format:      strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."),
		FromVersion: dedupeFromVersion(info),
	}
	if mismatch != "" {
		probe.Mismatch = true
		probe.Reason = mismatch
		if c == nil {
			probe.FromVersion = 0
		}
		return probe
	}
	probe.Compatible = formatters.CollectionCompatible(c, opts.ArtifactKeyPrefixes)
	return probe
}

// artifactOp é o motor comum: read (expande refs) → marshal (com ou sem o
// colapso, na versão decidida) → grava com prefixo, sobrescrevendo.
func artifactOp(ctx context.Context, env *common.Env, req ArtifactRequest, prefix, label string) (FileOutcome, error) {
	outcome := FileOutcome{Input: req.Path, Status: StatusFailed}

	select {
	case <-ctx.Done():
		return outcome, ctx.Err()
	default:
	}

	c, info, opts, mismatch := dedupeRead(env, req.Path)
	if mismatch != "" {
		outcome.Status = StatusMismatch
		outcome.Reason = mismatch
		return outcome, nil
	}
	fromVersion := dedupeFromVersion(info)
	outcome.FromVersion = fromVersion
	if !formatters.CollectionCompatible(c, opts.ArtifactKeyPrefixes) {
		outcome.Status = StatusMismatch
		outcome.Reason = "artefato incompatível com este app"
		return outcome, nil
	}
	opts.Languages = req.Langs
	opts.WriteVersion = formatters.OutputVersion(fromVersion, req.WriteVersion)
	opts.DisableDedup = prefix == PrefixDupe
	outcome.ToVersion = opts.WriteVersion

	// dedupe: marshal padrão (colapsa repetidos em $hash);
	// dupe: formatter -no-dedup (texto literal — resolve os hashes).
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(req.Path)), ".")
	key := ext
	if prefix == PrefixDupe {
		key += "-no-dedup"
	}
	mf, ok := formatters.Get(key)
	if !ok {
		outcome.Reason = fmt.Sprintf("formatter %s não registrado", key)
		return outcome, nil
	}
	om, ok := mf.(formatters.OptionsMarshaler)
	if !ok {
		outcome.Reason = fmt.Sprintf("formatter %s não serializa com opções", key)
		return outcome, nil
	}
	out, err := om.MarshalOptions(c, opts)
	if err != nil {
		outcome.Reason = fmt.Sprintf("serializando %s: %v", label, err)
		return outcome, nil
	}

	target := ArtifactPrefixedPath(req.Path, prefix)
	existed := fileExists(target)
	if err := writeChecked(target, out); err != nil {
		outcome.Reason = err.Error()
		return outcome, nil
	}
	outcome.Output = target
	if existed {
		outcome.Status = StatusOverwritten
	} else {
		outcome.Status = StatusWritten
	}
	return outcome, nil
}

// ArtifactTargetExists informa se o destino prefixado já existe — o
// chamador pergunta a certeza ANTES de chamar a operação.
func ArtifactTargetExists(path, prefix string) bool {
	return fileExists(ArtifactPrefixedPath(path, prefix))
}
