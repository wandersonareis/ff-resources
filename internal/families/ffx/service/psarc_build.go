package services

// REPACK DO PSARC — serviço do "Empacotar PSARC…" (PS3 e PS4).
//
// Fluxo: varre o subtree da plataforma ativa em mods/ (ffx_ps2/, ffx_data/,
// ffx-2_data/ — o resto é artefato e fica de fora), resolve cada caminho no
// conjunto ABERTO (PS3 = 1 archive, PS4 = P1..PN) e reempacota:
//
//   - entradas intocadas: copiadas verbatim (sem descomprimir/recomprimir);
//   - entradas alteradas: recomprimidas a partir do arquivo do mods;
//   - partes sem alteração: COPIADAS para a pasta de saída (conjunto
//     completo) ou puladas (só as alteradas).
//
// O overlay não é tocado: a saída é um conjunto novo, em pasta fora da árvore
// do jogo, e a fonte (as partes originais) nunca é sobrescrita.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
	loggingService "ffresources/internal/shared/logging"
)

// modsGameDirs são as raízes do mods que viram conteúdo do archive. exports/,
// translated/, images/ e o resto são artefatos (não entram no repack).
var modsGameDirs = []string{"ffx_ps2", "ffx_data", "ffx-2_data"}

// PsarcBuildAvailable informa se o repack faz sentido com o estado atual.
func PsarcBuildAvailable() bool {
	p := common.CurrentPlatform()
	return (p == common.PlatformPS3 || p == common.PlatformPS4) && common.ActivePsarc() != nil
}

// DefaultPsarcBuildDir é a pasta de saída sugerida:
// <ModsRoot>/repack/<plataforma>.
func DefaultPsarcBuildDir() string {
	root := common.ModsRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "repack", common.CurrentPlatform().String())
}

// modsContentPath devolve o caminho de um arquivo do subtree do jogo em
// mods/, ou "" quando ele não é conteúdo do archive.
func modsContentPath(rel string) bool {
	top := strings.SplitN(strings.ToLower(filepath.ToSlash(rel)), "/", 2)[0]
	for _, dir := range modsGameDirs {
		if top == dir {
			return true
		}
	}
	return false
}

// psarcBuildFiles lista os arquivos do mods da plataforma ativa que viram
// substituição (caminho relativo + tamanho), sem ler o conteúdo.
func psarcBuildFiles() ([]common.PsarcBuildPartFile, error) {
	dir := common.ModsDirFor()
	if dir == "" {
		return nil, nil
	}
	if st, serr := os.Stat(dir); serr != nil || !st.IsDir() {
		return nil, nil
	}
	var files []common.PsarcBuildPartFile
	werr := filepath.WalkDir(dir, func(p string, d os.DirEntry, werr error) error {
		if werr != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !modsContentPath(rel) {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		files = append(files, common.PsarcBuildPartFile{Rel: rel, Path: p, Size: info.Size()})
		return nil
	})
	if werr != nil {
		return nil, werr
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Rel < files[j].Rel })
	return files, nil
}

// PreviewPsarcBuild monta o resumo do repack (sem ler payload).
func (s *MetadataService) PreviewPsarcBuild(version common.GameVersion) (common.PsarcBuildPreview, error) {
	out := common.PsarcBuildPreview{
		Platform: common.CurrentPlatform().String(),
		Version:  version.String(),
		OutDir:   DefaultPsarcBuildDir(),
		Parts:    []common.PsarcBuildPart{},
		Warnings: []string{},
		Errors:   []string{},
	}
	set := common.ActivePsarc()
	if set == nil {
		out.Errors = append(out.Errors, "nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
		return out, nil
	}
	out.Active = true

	files, err := psarcBuildFiles()
	if err != nil {
		return out, err
	}
	counts := make(map[string]int, len(set.Archives()))
	delta := make(map[string]int64, len(set.Archives()))
	var ignored []string
	for _, f := range files {
		a, local, ok := set.Owner(f.Rel)
		if !ok || local <= 0 {
			ignored = append(ignored, f.Rel)
			continue
		}
		counts[a.Path()]++
		delta[a.Path()] += f.Size - int64(a.Entries[local].Size)
	}
	out.Files = len(files) - len(ignored)
	out.IgnoredCount = len(ignored)
	const maxIgnored = 12
	if len(ignored) > maxIgnored {
		out.Ignored = ignored[:maxIgnored]
	} else {
		out.Ignored = ignored
	}

	for _, a := range set.Archives() {
		part := common.PsarcBuildPart{
			Name:     filepath.Base(a.Path()),
			Path:     a.Path(),
			Replaced: counts[a.Path()],
			Action:   "skip",
		}
		if st, serr := os.Stat(a.Path()); serr == nil {
			part.Size = st.Size()
		}
		part.OutputBytes = part.Size
		if part.Replaced > 0 {
			part.Action = "build"
			part.OutputBytes += delta[a.Path()]
			out.BytesChanged += part.OutputBytes
			out.BytesComplete += part.OutputBytes
		} else {
			part.Action = "copy"
			out.BytesComplete += part.Size
		}
		out.Parts = append(out.Parts, part)
	}
	if free, ok := psarc.FreeSpace(filepath.Dir(out.OutDir)); ok {
		out.FreeBytes = free
		if out.BytesComplete > free {
			out.Warnings = append(out.Warnings, fmt.Sprintf(
				"espaço insuficiente para o conjunto completo (%d bytes livres)", free))
		}
	}
	if out.Files == 0 {
		out.Warnings = append(out.Warnings, "nenhum arquivo do mods casa com o PSARC — nada a empacotar")
	}
	return out, nil
}

// BuildPsarc executa o repack e devolve o que foi gravado.
func (s *MetadataService) BuildPsarc(version common.GameVersion, destDir string, onlyChanged, verify bool) (common.PsarcBuildResult, error) {
	return s.BuildPsarcWithOptions(version, destDir, common.PsarcBuildOptions{
		OnlyChanged: onlyChanged,
		Verify:      verify,
	})
}

// BuildPsarcWithOptions é BuildPsarc com as opções completas (o serviço do
// app usa DeepVerify no botão "verificação profunda").
func (s *MetadataService) BuildPsarcWithOptions(version common.GameVersion, destDir string, opts common.PsarcBuildOptions) (result common.PsarcBuildResult, retErr error) {
	out := common.PsarcBuildResult{Parts: []string{}, Copied: []string{}, Skipped: []string{}}
	set := common.ActivePsarc()
	if set == nil {
		return out, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	platform := common.CurrentPlatform()
	if platform != common.PlatformPS3 && platform != common.PlatformPS4 {
		return out, fmt.Errorf("plataforma %s não usa PSARC", platform)
	}
	if strings.TrimSpace(destDir) == "" {
		destDir = DefaultPsarcBuildDir()
	}
	if strings.TrimSpace(destDir) == "" {
		return out, fmt.Errorf("informe a pasta de saída do repack")
	}
	destDir = filepath.Clean(destDir)
	if insideDir(common.GameFilesRoot, destDir) {
		return out, fmt.Errorf("a pasta de saída não pode ficar dentro da árvore do jogo (%s)", common.GameFilesRoot)
	}

	files, err := psarcBuildFiles()
	if err != nil {
		return out, err
	}
	replacements := make(map[string][]byte, len(files))
	ignored := 0
	for _, f := range files {
		_, local, ok := set.Owner(f.Rel)
		if !ok || local <= 0 {
			ignored++
			continue
		}
		data, rerr := os.ReadFile(f.Path)
		if rerr != nil {
			return out, fmt.Errorf("lendo %s: %w", f.Rel, rerr)
		}
		if len(data) == 0 {
			return out, fmt.Errorf("%s está vazio: substituição vazia não é suportada", f.Rel)
		}
		replacements[f.Rel] = data
	}
	out.IgnoredCount = ignored
	if len(replacements) == 0 {
		return out, fmt.Errorf("nenhum arquivo do mods casa com o PSARC")
	}

	op := loggingService.StartLongOperation("psarc.build", loggingService.Fields{
		"kind": "container", "format": "psarc", "platform": platform.String(), "version": version.String(),
	})
	defer func() {
		op.Finish(retErr, loggingService.Counts{
			Total:     len(replacements),
			Processed: len(replacements),
			Written:   result.Replaced,
		})
	}()

	batch, step := s.progressStep(fmt.Sprintf("Empacotando %s", common.PS4DataBaseName(version)), set.Parts())
	defer batch.End()

	res, err := set.BuildSet(replacements, destDir, psarc.SetBuildOptions{
		BuildOptions: psarc.BuildOptions{
			Verify:     opts.Verify,
			VerifyDeep: opts.DeepVerify,
		},
		CopyUntouched: !opts.OnlyChanged,
		Progress: func(part string, index, total int, written int64) {
			step.Step(part)
		},
	})
	if err != nil {
		return out, err
	}
	for _, p := range res.Parts {
		out.Parts = append(out.Parts, p.Path)
	}
	out.Copied = append(out.Copied, res.Copied...)
	out.Skipped = append(out.Skipped, res.Skipped...)
	out.Replaced = res.Replaced
	out.BytesWritten = res.BytesWritten
	out.OutDir = res.OutDir
	loggingService.Info("psarc: repack em %s (%d substituída(s), %d reescrita(s), %d copiada(s), %d pulada(s))",
		res.OutDir, res.Replaced, len(res.Parts), len(res.Copied), len(res.Skipped))
	InvalidateViewCaches()
	return out, nil
}

// insideDir informa se target está dentro de dir.
func insideDir(dir, target string) bool {
	if dir == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
