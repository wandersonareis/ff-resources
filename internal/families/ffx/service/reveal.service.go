package services

import (
	"fmt"
	"path/filepath"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/explorer"
)

// RevealEntryFile abre o explorador de arquivos do sistema já com o
// ARQUIVO DA ENTRADA selecionado ("Abrir até o arquivo" do menu de
// contexto).
//
// O caminho é resolvido exatamente como o app lê (mods-first, com queda
// para data/): o usuário enxerga o arquivo que está VALENDO — a substituição
// em mods/ quando existe, senão o pristine em data/. Servir data/ num caso
// em que o jogo carrega mods/ mandaria o usuário no caminho errado.
func (s *MetadataService) RevealEntryFile(kind, id string, version common.GameVersion) error {
	env := s.env()
	if err := ensureVersionReady(env, version); err != nil {
		return err
	}
	abs, err := revealTargetPath(env, kind, id, version)
	if err != nil {
		return err
	}
	return revealInExplorer(abs)
}

// revealInExplorer registra o que foi revelado (rastreabilidade — sem isso,
// uma falha da shell aparece como "abriu a pasta errada", sem diagnóstico) e
// delega ao pacote compartilhado internal/platform/explorer (Windows via
// shell32/COM STA, macOS via open -R/open, demais via xdg-open).
func revealInExplorer(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("caminho inválido: %w", err)
	}
	common.LogVerbose("reveal: revelando arquivo no explorador: %s", abs)
	if err := explorer.Reveal(abs); err != nil {
		common.LogWarning("reveal: falha ao revelar %s: %v", abs, err)
		return err
	}
	return nil
}

// revealTargetPath devolve o caminho absoluto que o "Abrir até o arquivo"
// deve revelar: mods-first como o app lê, com queda para data/ (e erro
// claro quando o arquivo não existe em lugar nenhum — abrir uma pasta sem o
// item seria enganoso).
func revealTargetPath(env *common.Env, kind, id string, version common.GameVersion) (string, error) {
	rel, ok := originalRelPath(kind, id, version)
	if !ok {
		return "", fmt.Errorf("%s: sem arquivo associado", id)
	}
	acc, err := env.NewFileAccessorFrom(rel, common.SourceMods)
	if err != nil {
		return "", err
	}
	if !acc.Exists {
		if acc, err = env.NewFileAccessorFrom(rel, common.SourceData); err != nil {
			return "", err
		}
		if !acc.Exists {
			return "", fmt.Errorf("%s: arquivo não encontrado em mods/ nem em data/", id)
		}
	}
	return acc.ResolvedPath, nil
}
