package appcore

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// TMImportRequest é o pedido de import de uma TM (translation memory) sobre
// binários apontados, sem artefato por arquivo. É o caminho para reutilizar
// uma tradução já existente (mods/ de outra plataforma/revisão) nos binários
// do jogo alvo: a identidade é o HASH DO TEXTO-FONTE (v2), não a posição.
type TMImportRequest struct {
	// Binaries são os binários do jogo alvo (pristine da plataforma destino).
	Binaries []string
	// Targets mapeia Hash[us] (o mesmo da row do DTO, com o prefixo "$") para
	// o texto traduzido. Hash sem entrada = row fica como está.
	Targets map[string]string
	// Version: Known=false usa a detecção do caminho/header.
	Version VersionRequest
	// OutDir muda o destino ("" = imported/ ao lado de cada binário).
	OutDir string
	// Collision é a política de sobrescrita do binário de saída.
	Collision CollisionPolicy
	// MacrodicPath aponta o dicionário de macros (events/tabelas).
	MacrodicPath string
}

// ImportTargetsFromTM aplica a TM em cada binário. Erros por arquivo viram
// FileOutcome (não abortam o lote); erro de pedido só quando não há binário
// ou a TM está vazia.
func ImportTargetsFromTM(ctx context.Context, env *common.Env, req TMImportRequest) (ImportResult, error) {
	if len(req.Binaries) == 0 {
		return ImportResult{}, fmt.Errorf("nenhum binário selecionado")
	}
	if len(req.Targets) == 0 {
		return ImportResult{}, fmt.Errorf("TM vazia (nenhum texto alvo)")
	}
	result := ImportResult{Outcomes: make([]FileOutcome, 0, len(req.Binaries))}
	for _, binary := range req.Binaries {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		result.Outcomes = append(result.Outcomes, importTargetsOne(env, req, binary))
	}
	return result, nil
}

// importTargetsOne aplica a TM em UM binário: decodifica o pristine do
// alvo, troca o Text[us] das rows cujo hash tem tradução e recompila pelo
// mesmo motor do import por artefato.
func importTargetsOne(env *common.Env, req TMImportRequest, binary string) FileOutcome {
	outcome := FileOutcome{Input: binary, Status: StatusFailed}

	d, err := DetectFile(binary)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = err.Error()
		return outcome
	}
	if d.Kind == "" {
		outcome.Status = StatusMismatch
		outcome.Reason = "formato sem kind de texto"
		return outcome
	}
	outcome.Kind = d.Kind

	version, known := req.Version.VersionOf(d)
	if !known {
		outcome.Reason = "versão do jogo não detectada"
		return outcome
	}
	outcome.Version = version.String()
	if _, err := prepareTextRuntime(env, version, d.Kind, req.MacrodicPath); err != nil {
		outcome.Reason = err.Error()
		return outcome
	}

	data, err := os.ReadFile(binary)
	if err != nil {
		outcome.Reason = fmt.Sprintf("lendo binário: %v", err)
		return outcome
	}
	lang := detectFileLanguage(binary)
	target, err := decodeAvulso(env, d, version, binary, data, lang)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = err.Error()
		return outcome
	}
	applied, n := applyTargetsToCollection(target, req.Targets)
	if n == 0 {
		outcome.Status = StatusIgnored
		outcome.Reason = "nenhuma row com tradução na TM"
		return outcome
	}

	rebuilt, err := applyAvulso(env, d, version, binary, data, lang, applied)
	if err != nil {
		outcome.Status = StatusMismatch
		outcome.Reason = err.Error()
		return outcome
	}
	if err := verifyRebuilt(env, d, version, binary, rebuilt, data, applied, lang); err != nil {
		outcome.Reason = fmt.Sprintf("reconstrução inválida: %v", err)
		return outcome
	}

	dest, existed := ImportOutputPath(binary, req.Collision)
	if req.OutDir != "" {
		dest = filepath.Join(req.OutDir, filepath.Base(binary))
	}
	if existed && req.Collision == CollisionFail {
		outcome.Status = StatusCollision
		outcome.Reason = dest
		return outcome
	}
	if err := writeChecked(dest, rebuilt); err != nil {
		outcome.Reason = err.Error()
		return outcome
	}
	outcome.Output = dest
	if existed {
		outcome.Status = StatusOverwritten
	} else {
		outcome.Status = StatusWritten
	}
	return outcome
}

// applyTargetsToCollection troca Text[us] das rows cujo Hash[us] existe na
// TM. As demais rows ficam intactas (o apply do motor recompila o arquivo
// com os originais preservados). Devolve a coleção e o nº de rows trocadas.
func applyTargetsToCollection(target dto.Collection, targets map[string]string) (dto.Collection, int) {
	out := make(dto.Collection, len(target))
	applied := 0
	for id, entry := range target {
		rows := make([]dto.TextRow, len(entry.Rows))
		copy(rows, entry.Rows)
		for i := range rows {
			r := &rows[i]
			h := bareHash(r.Hash[common.DefaultLocalization])
			if h == "" {
				continue
			}
			text, ok := targets[h]
			if !ok {
				text, ok = targets["$"+h]
			}
			if !ok || text == "" {
				continue
			}
			clone := make(map[string]string, len(r.Text)+1)
			maps.Copy(clone, r.Text)
			clone[common.DefaultLocalization] = text
			r.Text = clone
			applied++
		}
		entry.Rows = rows
		out[id] = entry
	}
	return out, applied
}

// bareHash normaliza o hash: o artefato/JSON carrega "$<hex>" (referência
// de dedupe) e o DTO em memória usa "<hex>". As APIs de TM aceitam as duas
// formas.
func bareHash(h string) string {
	return strings.TrimPrefix(h, "$")
}
