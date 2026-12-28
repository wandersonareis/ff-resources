package services

// LIMPEZA DO OVERLAY — remove do mods/ da plataforma ativa o que não pode
// mudar o jogo:
//
//   - REDUNDANTE: o binário é idêntico à fonte pristine (archive ou solto);
//   - FANTASMA: o caminho não existe no PSARC nem solto na árvore do jogo
//     (o jogo nunca o carrega — ex.: new_chpc/cloudsave criado pelo writer
//     antigo de todas as localizações).
//
// A limpeza é EXPLÍCITA (o preview mostra as contagens e a UI pede
// confirmação), nunca roda no build. Arquivos com conteúdo diferente da fonte
// (tradução real) nunca são apagados; a caixa de um arquivo mantido é
// normalizada para a da fonte quando o caminho é o mesmo.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
	loggingService "ffresources/internal/shared/logging"
)

type psarcCleanupItem struct {
	Rel       string // caminho no mods (como está no disco)
	Path      string // caminho absoluto no mods
	Loc       common.SourceLocation
	Size      int64
	Redundant bool
	Phantom   bool
	NonUS     bool // binário de texto de outra localização (opt-in)
}

// psarcCleanupPlan é a varredura da limpeza.
type psarcCleanupPlan struct {
	items  []psarcCleanupItem
	errors []string
}

// classifyCleanupFiles resolve cada arquivo do mods e compara com a fonte.
func classifyCleanupFiles(env *common.Env, set *psarc.Set, files []common.PsarcBuildPartFile) psarcCleanupPlan {
	var plan psarcCleanupPlan
	for _, f := range files {
		item := psarcCleanupItem{Rel: f.Rel, Path: f.Path, Size: f.Size}
		item.Loc = env.ResolveSourceLocation(f.Rel)
		if !item.Loc.Exists {
			item.Phantom = true
			plan.items = append(plan.items, item)
			continue
		}
		data, err := os.ReadFile(f.Path)
		if err != nil {
			plan.errors = append(plan.errors, fmt.Sprintf("%s: %v", f.Rel, err))
			continue
		}
		var src []byte
		switch {
		case item.Loc.Psarc:
			src, err = set.Read(item.Loc.Rel)
		case item.Loc.Path != "":
			src, err = os.ReadFile(item.Loc.Path)
		default:
			// Fonte .vbf (sessão): a limpeza só roda com PSARC aberto.
			err = fmt.Errorf("fonte sem caminho físico")
		}
		if err != nil {
			plan.errors = append(plan.errors, fmt.Sprintf("%s: fonte ilegível: %v", f.Rel, err))
			continue
		}
		item.Redundant = bytes.Equal(src, data)
		// NonUS só entra como categoria própria quando o arquivo seria mantido
		// (não é fantasma nem redundante). O recodificado non-us, que não é
		// byte-idêntico à fonte, cai aqui.
		item.NonUS = nonUSRemovable(f.Rel) && !item.Redundant
		plan.items = append(plan.items, item)
	}
	return plan
}

// nonUSRemovable informa se o caminho é um binário de TEXTO de outra
// localização (raiz new_<loc>pc com loc != us ou lockit _<lang> != _us),
// legado do writer que gravava todas as raízes. Imagens (.dds.phyre etc.)
// nunca entram.
func nonUSRemovable(rel string) bool {
	rel = filepath.ToSlash(rel)
	base := strings.ToLower(filepath.Base(rel))
	dir := strings.ToLower(filepath.ToSlash(filepath.Dir(rel)))
	// Lockit: ffx_loc_kit_ps3_<lang>.bin / ffx2_loc_kit_ps3_<lang>.bin.
	if strings.HasSuffix(dir, "/lockit") || dir == "lockit" {
		stem := strings.TrimSuffix(base, ".bin")
		if i := strings.LastIndex(stem, "_"); i >= 0 {
			lang := stem[i+1:]
			if _, ok := common.SupportedLanguages[lang]; ok && lang != common.DefaultLocalization {
				return true
			}
		}
		return false
	}
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".bin", ".msb", ".dcp", ".sps2":
	default:
		return false
	}
	for seg := range strings.SplitSeq(rel, "/") {
		if loc, ok := localizationFromRoot(seg); ok && loc != common.DefaultLocalization {
			return true
		}
	}
	return false
}

// localizationFromRoot extrai o código do idioma de uma raiz new_<loc>pc.
func localizationFromRoot(seg string) (string, bool) {
	seg = strings.ToLower(seg)
	if !strings.HasPrefix(seg, "new_") || !strings.HasSuffix(seg, "pc") {
		return "", false
	}
	loc := strings.TrimSuffix(strings.TrimPrefix(seg, "new_"), "pc")
	_, ok := common.SupportedLanguages[loc]
	return loc, ok
}

// cleanupSample devolve uma amostra dos caminhos que sairiam.
func cleanupSample(items []psarcCleanupItem) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Rel)
	}
	sort.Strings(out)
	const max = 12
	if len(out) > max {
		return out[:max]
	}
	return out
}

// cleanupCounts soma removíveis e normalizáveis, detectando duplicatas de
// caixa com conteúdo divergente (que NÃO são apagadas).
func cleanupCounts(plan psarcCleanupPlan) (redundant int, redundantBytes int64, phantom int, phantomBytes int64, normalized int, conflicts int) {
	byKey := make(map[string][]psarcCleanupItem)
	for _, item := range plan.items {
		key := strings.ToLower(filepath.ToSlash(item.Rel))
		byKey[key] = append(byKey[key], item)
		if item.Phantom {
			phantom++
			phantomBytes += item.Size
			continue
		}
		if item.Redundant {
			redundant++
			redundantBytes += item.Size
			continue
		}
		if item.Loc.Rel != "" && strings.EqualFold(item.Rel, item.Loc.Rel) && item.Rel != item.Loc.Rel {
			normalized++
		}
	}
	// Duplicata de caixa: se duas variantes do MESMO caminho têm conteúdo
	// diferente, não apaga nenhuma (evita perder tradução).
	for _, group := range byKey {
		if len(group) < 2 {
			continue
		}
		kept := 0
		for _, item := range group {
			if !item.Redundant && !item.Phantom {
				kept++
			}
		}
		if kept > 1 {
			conflicts++
		}
	}
	return
}

// PreviewPsarcBuildCleanup devolve o que a limpeza removeria/normalizaria,
// sem apagar nada.
func (s *MetadataService) PreviewPsarcBuildCleanup() (common.PsarcBuildCleanupPreview, error) {
	env := s.env()
	out := common.PsarcBuildCleanupPreview{Sample: []string{}, Errors: []string{}}
	set := env.ActivePsarc()
	if set == nil {
		return out, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	p := env.Platform()
	if p != common.PlatformPS3 && p != common.PlatformPS4 {
		return out, fmt.Errorf("plataforma %s não usa PSARC", p)
	}
	files, err := psarcBuildFiles(env)
	if err != nil {
		return out, err
	}
	plan := classifyCleanupFiles(env, set, files)
	var removable []psarcCleanupItem
	var nonUS int
	var nonUSBytes int64
	for _, item := range plan.items {
		if item.NonUS {
			nonUS++
			nonUSBytes += item.Size
		}
		if item.Phantom || item.Redundant {
			removable = append(removable, item)
		}
	}
	out.Redundant, out.RedundantBytes, out.Phantom, out.PhantomBytes, out.Normalized, out.Conflicts = cleanupCounts(plan)
	out.NonUS, out.NonUSBytes = nonUS, nonUSBytes
	out.Sample = cleanupSample(removable)
	out.Errors = append(out.Errors, plan.errors...)
	return out, nil
}

// CleanPsarcBuildFiles remove redundantes e fantasmas do mods da plataforma
// ativa e normaliza a caixa dos mantidos. Com includeNonUS, também remove os
// binários de texto de OUTRAS localizações (opt-in). Revalida cada arquivo
// antes de remover (TOCTOU) e nunca toca fora do subtree do jogo da plataforma.
func (s *MetadataService) CleanPsarcBuildFiles(includeNonUS bool) (out common.PsarcBuildCleanupResult, retErr error) {
	env := s.env()
	out = common.PsarcBuildCleanupResult{Errors: []string{}}
	set := env.ActivePsarc()
	if set == nil {
		return out, fmt.Errorf("nenhum PSARC aberto — configure a pasta do jogo PS3/PS4")
	}
	platform := env.Platform()
	if platform != common.PlatformPS3 && platform != common.PlatformPS4 {
		return out, fmt.Errorf("plataforma %s não usa PSARC", platform)
	}
	modsDir := env.ModsDirFor()
	if modsDir == "" {
		return out, fmt.Errorf("raiz de mods não configurada")
	}
	files, err := psarcBuildFiles(env)
	if err != nil {
		return out, err
	}
	plan := classifyCleanupFiles(env, set, files)
	out.Errors = append(out.Errors, plan.errors...)
	removable := func(item psarcCleanupItem) bool {
		return item.Phantom || item.Redundant || (includeNonUS && item.NonUS)
	}

	removedDirs := make(map[string]bool, len(plan.items))
	for _, item := range plan.items {
		if !removable(item) {
			continue
		}
		if !insideDir(modsDir, item.Path) {
			out.Errors = append(out.Errors, fmt.Sprintf("%s: fora do mods da plataforma", item.Rel))
			continue
		}
		// Revalida imediatamente antes de remover: o arquivo pode ter mudado
		// desde o preview. NonUS é um critério de caminho (opt-in); os demais
		// comparam com a fonte.
		if item.NonUS && includeNonUS {
			if !nonUSRemovable(item.Rel) {
				continue
			}
		} else if !cleanupStillRemovable(env, set, item) {
			continue
		}
		if err := os.Remove(item.Path); err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("%s: %v", item.Rel, err))
			continue
		}
		out.Removed++
		out.RemovedBytes += item.Size
		switch {
		case item.Phantom:
			out.RemovedPhantom++
		case item.Redundant:
			out.RemovedRedundant++
		default:
			out.RemovedNonUS++
		}
		removedDirs[filepath.Dir(item.Path)] = true
	}
	// Normaliza a caixa dos mantidos (tradução real) para o nome da fonte.
	// Duplicatas de caixa com conteúdo divergente ficam intocadas (conflito).
	keptByKey := make(map[string]int, len(plan.items))
	for _, item := range plan.items {
		if !removable(item) {
			keptByKey[strings.ToLower(filepath.ToSlash(item.Rel))]++
		}
	}
	for _, item := range plan.items {
		if removable(item) || item.Loc.Rel == "" {
			continue
		}
		if item.Rel == item.Loc.Rel || !strings.EqualFold(item.Rel, item.Loc.Rel) {
			continue
		}
		if keptByKey[strings.ToLower(filepath.ToSlash(item.Rel))] > 1 {
			out.Errors = append(out.Errors, fmt.Sprintf("%s: variantes de caixa com conteúdo divergente; não normalizado", item.Rel))
			continue
		}
		target := env.ModsPathFor(item.Loc.Rel)
		if err := normalizeCase(item.Path, target); err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("%s: normalizar caixa: %v", item.Rel, err))
			continue
		}
		out.Normalized++
	}
	// Remove diretórios vazios resultantes, sem sair do subtree do jogo.
	for dir := range removedDirs {
		pruneEmptyDirs(dir, modsDir)
	}
	loggingService.Info("psarc: limpeza do mods (%d removido(s), %d redundante(s), %d fantasma(s), %d non-us, %d normalizado(s))",
		out.Removed, out.RemovedRedundant, out.RemovedPhantom, out.RemovedNonUS, out.Normalized)
	if out.Removed > 0 || out.Normalized > 0 {
		InvalidateViewCaches(env)
	}
	return out, nil
}

// cleanupStillRemovable revalida um item do plano contra a fonte atual.
func cleanupStillRemovable(env *common.Env, set *psarc.Set, item psarcCleanupItem) bool {
	loc := env.ResolveSourceLocation(item.Rel)
	if !loc.Exists {
		return true
	}
	data, err := os.ReadFile(item.Path)
	if err != nil {
		return false
	}
	var src []byte
	switch {
	case loc.Psarc:
		src, err = set.Read(loc.Rel)
	case loc.Path != "":
		src, err = os.ReadFile(loc.Path)
	default:
		return false
	}
	if err != nil {
		return false
	}
	return bytes.Equal(src, data)
}

// normalizeCase renomeia path para target quando só a caixa difere. Usa duas
// etapas para funcionar também em sistemas de arquivos case-insensitive.
func normalizeCase(path, target string) error {
	if filepath.Clean(path) == filepath.Clean(target) {
		return nil
	}
	if !strings.EqualFold(path, target) {
		return fmt.Errorf("caminhos diferentes (%s × %s)", path, target)
	}
	if _, err := os.Stat(target); err == nil {
		// O destino já existe: se não for o mesmo arquivo, não sobrescreve.
		if !strings.EqualFold(path, target) {
			return fmt.Errorf("destino já existe: %s", target)
		}
	}
	tmp := path + ".casetmp"
	if err := os.Rename(path, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Rename(tmp, path)
		return err
	}
	return nil
}

// pruneEmptyDirs remove dir se estiver vazio, subindo até stop (exclusivo).
func pruneEmptyDirs(dir, stop string) {
	stop = filepath.Clean(stop)
	dir = filepath.Clean(dir)
	for insideDir(stop, dir) && dir != stop {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}
