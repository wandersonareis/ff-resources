package services

// REPACK DO PSARC — serviço do "Empacotar PSARC…" (PS3 e PS4).
//
// Fluxo: varre o subtree da plataforma ativa em mods/ (ffx_ps2/, ffx_data/,
// ffx-2_data/ — o resto é artefato e fica de fora), resolve cada caminho na
// fonte pristine (PSARC e/ou árvore solta) e reempacota:
//
//   - entradas do archive alteradas: recomprimidas a partir do arquivo do mods;
//   - entradas idênticas à fonte: PULADAS (não recompõem o conjunto à toa);
//   - arquivos que vivem FORA do archive (LocKit do PS3 no USRDIR): copiados
//     para a saída com o caminho/caixa reais, ao lado do(s) PSARC(s);
//   - caminhos sem fonte (fantasmas): ignorados + reportados;
//   - partes sem alteração: COPIADAS para a pasta de saída (conjunto
//     completo) ou puladas (só as alteradas).
//
// O overlay não é tocado: a saída é um conjunto novo, em pasta fora da árvore
// do jogo, e a fonte (as partes originais) nunca é sobrescrita.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
func PsarcBuildAvailable(env *common.Env) bool {
	p := env.Platform()
	return (p == common.PlatformPS3 || p == common.PlatformPS4) && env.ActivePsarc() != nil
}

// DefaultPsarcBuildDir é a pasta de saída sugerida:
// <ModsRoot>/repack/<plataforma>.
func DefaultPsarcBuildDir(env *common.Env) string {
	root := env.ModsRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "repack", env.Platform().String())
}

// modsContentPath informa se o caminho relativo pertence ao conteúdo do jogo.
func modsContentPath(rel string) bool {
	top, _, _ := strings.Cut(strings.ToLower(filepath.ToSlash(rel)), "/")
	return slices.Contains(modsGameDirs, top)
}

// psarcBuildFiles lista os arquivos do mods da plataforma ativa que viram
// candidatos (caminho relativo + tamanho), sem ler o conteúdo.
func psarcBuildFiles(env *common.Env) ([]common.PsarcBuildPartFile, error) {
	dir := env.ModsDirFor()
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

// psarcBuildItem é um arquivo do mods já resolvido na fonte: Rel é o caminho
// real da fonte (entrada do PSARC ou solto) e Path é o arquivo do mods.
type psarcBuildItem struct {
	Rel     string
	Path    string
	SrcPath string // solto: caminho absoluto da fonte
	Size    int64
	Loose   bool
}

type psarcBuildPlan struct {
	items   []psarcBuildItem
	ignored []string
}

// classifyBuildFiles resolve cada arquivo do mods na fonte da plataforma.
// Prioridade do REPACK: archive primeiro (set.Owner substitui a entrada), e
// solto no disco só quando o caminho NÃO está no archive — assim uma entrada
// do archive nunca deixa de ser atualizada por existir uma cópia extraída no
// disco. Um caminho que só existe no mods (fantasma) não pode ser empacotado.
func classifyBuildFiles(env *common.Env, set *psarc.Set, files []common.PsarcBuildPartFile) psarcBuildPlan {
	var plan psarcBuildPlan
	seen := make(map[string]int, len(files))
	for _, f := range files {
		item := psarcBuildItem{Path: f.Path, Size: f.Size}
		if a, local, ok := set.Owner(f.Rel); ok && local > 0 && local < len(a.Entries) {
			// Entrada do archive: substitui no archive (mesmo com cópia solta).
			item.Rel = strings.TrimPrefix(filepath.ToSlash(a.Entries[local].Name), "/")
		} else if loc := env.ResolveSourceLocation(f.Rel); loc.Exists && !loc.Psarc && loc.Path != "" {
			// Fora do archive, mas solto no disco (LocKit do PS3): estagia ao lado.
			item.Rel, item.SrcPath, item.Loose = loc.Rel, loc.Path, true
		}
		if item.Rel == "" {
			plan.ignored = append(plan.ignored, f.Rel)
			continue
		}
		key := strings.ToLower(filepath.ToSlash(item.Rel))
		if idx, ok := seen[key]; ok {
			// Duplicata de caixa (overlay antigo no Linux): prefere o item
			// cujo caminho do mods casa exatamente com o da fonte.
			if item.Rel == normalizeBuildRel(f.Rel) {
				plan.items[idx] = item
			}
			continue
		}
		seen[key] = len(plan.items)
		plan.items = append(plan.items, item)
	}
	return plan
}

// normalizeBuildRel normaliza um caminho relativo para comparação de caixa.
func normalizeBuildRel(rel string) string {
	return strings.TrimPrefix(filepath.ToSlash(strings.ReplaceAll(rel, "\\", "/")), "/")
}

// splitBuildPlan separa o plano em reposições (archive) e soltos.
func splitBuildPlan(plan psarcBuildPlan) (repl, loose []psarcBuildItem) {
	for _, item := range plan.items {
		if item.Loose {
			loose = append(loose, item)
		} else {
			repl = append(repl, item)
		}
	}
	return repl, loose
}

// PreviewPsarcBuild monta o resumo do repack (sem ler payload).
func (s *MetadataService) PreviewPsarcBuild(version common.GameVersion) (common.PsarcBuildPreview, error) {
	env := s.env()
	out := common.PsarcBuildPreview{
		Platform: env.Platform().String(),
		Version:  version.String(),
		OutDir:   DefaultPsarcBuildDir(env),
		Parts:    []common.PsarcBuildPart{},
		Warnings: []string{},
		Errors:   []string{},
	}
	set := env.ActivePsarc()
	if set == nil {
		out.Errors = append(out.Errors, "nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
		return out, nil
	}
	out.Active = true

	files, err := psarcBuildFiles(env)
	if err != nil {
		return out, err
	}
	plan := classifyBuildFiles(env, set, files)
	repl, loose := splitBuildPlan(plan)

	counts := make(map[string]int, len(set.Archives()))
	delta := make(map[string]int64, len(set.Archives()))
	var replaced int
	for _, item := range repl {
		a, local, ok := set.Owner(item.Rel)
		if !ok || local <= 0 || local >= len(a.Entries) {
			plan.ignored = append(plan.ignored, item.Rel)
			continue
		}
		counts[a.Path()]++
		delta[a.Path()] += item.Size - int64(a.Entries[local].Size)
		replaced++
	}
	out.Files = replaced + len(loose)
	out.IgnoredCount = len(plan.ignored)
	const maxSample = 12
	if len(plan.ignored) > maxSample {
		out.Ignored = plan.ignored[:maxSample]
	} else {
		out.Ignored = plan.ignored
	}
	out.LooseCount = len(loose)
	if len(loose) > maxSample {
		out.Loose = looseRels(loose)[:maxSample]
	} else {
		out.Loose = looseRels(loose)
	}
	for _, item := range loose {
		out.LooseBytes += item.Size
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
	out.BytesComplete += out.LooseBytes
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

func looseRels(items []psarcBuildItem) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Rel)
	}
	return out
}

// PsarcBuildIgnoredFiles lista os arquivos do mods da plataforma ativa sem
// fonte no PSARC nem soltos na árvore do jogo. O preview manda só uma amostra
// (para o payload do diálogo ficar pequeno); o botão "Sumário" lê a lista
// completa aqui.
func (s *MetadataService) PsarcBuildIgnoredFiles() ([]string, error) {
	env := s.env()
	set := env.ActivePsarc()
	if set == nil {
		return []string{}, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	files, err := psarcBuildFiles(env)
	if err != nil {
		return nil, err
	}
	return classifyBuildFiles(env, set, files).ignored, nil
}

// PsarcBuildLooseFiles lista os arquivos do mods que vivem FORA do archive
// (ex.: LocKit do PS3) e serão copiados ao lado do(s) PSARC(s).
func (s *MetadataService) PsarcBuildLooseFiles() ([]string, error) {
	env := s.env()
	set := env.ActivePsarc()
	if set == nil {
		return []string{}, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	files, err := psarcBuildFiles(env)
	if err != nil {
		return nil, err
	}
	_, loose := splitBuildPlan(classifyBuildFiles(env, set, files))
	return looseRels(loose), nil
}

// BuildPsarc executa o repack e devolve o que foi gravado.
func (s *MetadataService) BuildPsarc(version common.GameVersion, destDir string, onlyChanged, verify bool) (common.PsarcBuildResult, error) {
	return s.BuildPsarcWithOptions(version, destDir, common.PsarcBuildOptions{
		OnlyChanged: onlyChanged,
		Verify:      verify,
	})
}

// BuildPsarcWithOptions é BuildPsarc com as opções completas; o script
// scripts/psarc usa OnlyChanged/DeepVerify, enquanto o app chama sem opções
// (conjunto completo, com verificação estrutural).
func (s *MetadataService) BuildPsarcWithOptions(version common.GameVersion, destDir string, opts common.PsarcBuildOptions) (result common.PsarcBuildResult, retErr error) {
	env := s.env()
	out := common.PsarcBuildResult{
		Parts: []string{}, Copied: []string{}, Skipped: []string{},
		Loose: []string{},
	}
	set := env.ActivePsarc()
	if set == nil {
		return out, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	platform := env.Platform()
	if platform != common.PlatformPS3 && platform != common.PlatformPS4 {
		return out, fmt.Errorf("plataforma %s não usa PSARC", platform)
	}
	if strings.TrimSpace(destDir) == "" {
		destDir = DefaultPsarcBuildDir(env)
	}
	if strings.TrimSpace(destDir) == "" {
		return out, fmt.Errorf("informe a pasta de saída do repack")
	}
	destDir = filepath.Clean(destDir)
	if insideDir(env.Root(), destDir) {
		return out, fmt.Errorf("a pasta de saída não pode ficar dentro da árvore do jogo (%s)", env.Root())
	}

	files, err := psarcBuildFiles(env)
	if err != nil {
		return out, err
	}
	plan := classifyBuildFiles(env, set, files)
	repl, loose := splitBuildPlan(plan)
	out.IgnoredCount = len(plan.ignored)

	replacements := make(map[string][]byte, len(repl))
	redundant := 0
	for _, item := range repl {
		data, rerr := os.ReadFile(item.Path)
		if rerr != nil {
			return out, fmt.Errorf("lendo %s: %w", item.Path, rerr)
		}
		if len(data) == 0 {
			return out, fmt.Errorf("%s está vazio: substituição vazia não é suportada", item.Rel)
		}
		// Tamanho diferente já garante que mudou: evita descomprimir a
		// entrada do archive só para comparar.
		if a, local, ok := set.Owner(item.Rel); ok && local > 0 && local < len(a.Entries) {
			if int64(a.Entries[local].Size) != int64(len(data)) {
				replacements[item.Rel] = data
				continue
			}
		}
		src, serr := set.Read(item.Rel)
		if serr == nil && bytes.Equal(src, data) {
			redundant++
			continue
		}
		replacements[item.Rel] = data
	}
	looseToCopy := make([]psarcBuildItem, 0, len(loose))
	var looseBytes int64
	for _, item := range loose {
		data, rerr := os.ReadFile(item.Path)
		if rerr != nil {
			return out, fmt.Errorf("lendo %s: %w", item.Path, rerr)
		}
		if len(data) == 0 {
			return out, fmt.Errorf("%s está vazio: substituição vazia não é suportada", item.Rel)
		}
		if item.SrcPath != "" {
			if src, serr := os.ReadFile(item.SrcPath); serr == nil && bytes.Equal(src, data) {
				redundant++
				continue
			}
		}
		looseToCopy = append(looseToCopy, item)
		looseBytes += int64(len(data))
	}
	out.Redundant = redundant
	if len(replacements) == 0 && len(looseToCopy) == 0 {
		return out, fmt.Errorf("nenhum arquivo do mods altera o PSARC (nem há solto para copiar)")
	}

	planned := set.PlannedBytes(replacements, !opts.OnlyChanged) + looseBytes
	if planned > 0 {
		if ferr := psarc.CheckFreeSpace(destDir, planned); ferr != nil {
			return out, ferr
		}
	}

	op := loggingService.StartLongOperation("psarc.build", loggingService.Fields{
		"kind": "container", "format": "psarc", "platform": platform.String(), "version": version.String(),
	})
	defer func() {
		op.Finish(retErr, loggingService.Counts{
			Total:     len(replacements) + len(looseToCopy),
			Processed: len(replacements) + len(looseToCopy),
			Written:   result.Replaced,
		})
	}()

	batch, step := s.progressStepBytes(fmt.Sprintf("Empacotando %s", common.PS4DataBaseName(version)), planned)
	defer batch.End()

	// O progresso é por VOLUME gravado (a estimativa `planned` é o total):
	// o BuildSet devolve o acumulado do conjunto e cada solto soma o seu.
	var written int64
	res, err := set.BuildSet(replacements, destDir, psarc.SetBuildOptions{
		Verify:        opts.Verify,
		VerifyDeep:    opts.DeepVerify,
		CopyUntouched: !opts.OnlyChanged,
		Progress: func(_ string, w, _ int64) {
			if w > written {
				step.Add(int(w - written))
				written = w
			}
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

	// Arquivos fora do archive (LocKit do PS3): copiados para a saída com o
	// caminho/caixa reais, prontos para ir ao lado do(s) PSARC(s) no USRDIR.
	for _, item := range looseToCopy {
		data, rerr := os.ReadFile(item.Path)
		if rerr != nil {
			return out, fmt.Errorf("lendo %s: %w", item.Path, rerr)
		}
		dest := filepath.Join(destDir, filepath.FromSlash(item.Rel))
		if !insideDir(destDir, dest) {
			return out, fmt.Errorf("caminho solto inválido: %s", item.Rel)
		}
		if werr := writeFileAtomic(dest, data); werr != nil {
			return out, fmt.Errorf("copiando solto %s: %w", item.Rel, werr)
		}
		out.Loose = append(out.Loose, item.Rel)
		out.BytesWritten += int64(len(data))
		written += int64(len(data))
		step.Add(len(data))
	}
	// Fecha a barra em 100%: a estimativa (PlannedBytes) pode ficar folgada
	// no padding/alinhamento; só no sucesso, para não mascarar falha.
	if written < planned {
		step.Add(int(planned - written))
	}
	out.LooseCount = len(out.Loose)
	loggingService.Info("psarc: repack em %s (%d substituída(s), %d reescrita(s), %d copiada(s), %d pulada(s), %d solto(s), %d redundante(s))",
		res.OutDir, res.Replaced, len(res.Parts), len(res.Copied), len(res.Skipped), len(out.Loose), out.Redundant)
	InvalidateViewCaches(env)
	return out, nil
}

// writeFileAtomic grava data em path via arquivo temporário + rename, para a
// saída nunca ficar meio escrita.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".psarc-loose-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(name)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// No Windows, os.Rename não sobrescreve um destino existente (o solto já
	// existe de um repack anterior no mesmo outDir). Remove antes de renomear.
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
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
