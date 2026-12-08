package common

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

// Platform identifica a origem dos dados do jogo. É o eixo que separa o
// formato de container/localização sem duplicar o app:
//
//   - Steam/PC: texturas .dds.phyre DX11, árvore extraída do .vbf (ou o
//     próprio .vbf como fonte) e lockit em lockit/ffx_loc_kit_ps3_<lang>.bin;
//   - PS3: texturas .dds.phyre GCM, árvore extraída do FFX_Data.psarc e
//     LocKit solto em FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_<LANG>.BIN.
//
// O texto (ffx_ps2) é o MESMO layout nas duas plataformas; o que muda é o
// container da imagem, o diretório/nome do lockit e a validação da instalação.
type Platform string

const (
	PlatformSteam Platform = "steam"
	PlatformPS3   Platform = "ps3"
	PlatformPS4   Platform = "ps4"
)

// String devolve o rótulo canônico ("steam"|"ps3"|"ps4").
func (p Platform) String() string {
	switch p {
	case PlatformPS3:
		return "ps3"
	case PlatformPS4:
		return "ps4"
	default:
		return "steam"
	}
}

// ParsePlatform normaliza a string do config; desconhecida → Steam (default
// histórico do app).
func ParsePlatform(s string) Platform {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ps3", "playstation3", "playstation-3", "playstation 3":
		return PlatformPS3
	case "ps4", "playstation4", "playstation-4", "playstation 4":
		return PlatformPS4
	default:
		return PlatformSteam
	}
}

// PlatformLocationKey devolve a chave de Locations que guarda a pasta do jogo
// de cada plataforma (o input da UI muda com a plataforma e cada uma mantém
// o seu último caminho).
func PlatformLocationKey(p Platform) string {
	switch p {
	case PlatformPS3:
		return "PS3GameFilesLocation"
	case PlatformPS4:
		return "PS4GameFilesLocation"
	default:
		return "SteamGameFilesLocation"
	}
}

// ConfigurablePlatforms são as plataformas com pasta própria no config.
func ConfigurablePlatforms() []Platform {
	return []Platform{PlatformSteam, PlatformPS3, PlatformPS4}
}

var currentPlatform = PlatformSteam

// CurrentPlatform devolve a plataforma ativa do processo.
func CurrentPlatform() Platform { return currentPlatform }

// SetCurrentPlatform define a plataforma ativa.
func SetCurrentPlatform(p Platform) { currentPlatform = p }

// DetectPlatform tenta descobrir a plataforma a partir da raiz de dados
// (GameFilesLocation ou pasta do jogo):
//
//  1. marcadores de disco/extração do PS3 (FFX_Data.psarc, PS3_GAME,
//     de_lockit, LocKit);
//  2. amostra de texturas: o primeiro .dds.phyre diz GCM (PS3) ou DX11
//     (Steam);
//  3. default Steam.
//
// A detecção é heurística e barata; o config permite a escolha explícita.
func DetectPlatform(root string) Platform {
	if root == "" {
		return PlatformSteam
	}
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}

	for _, name := range []string{"FFX_Data.psarc", "FFX-2_Data.psarc", "PS3_GAME", "PS3_UPDATE"} {
		if _, ok := FindEntryCI(root, name); ok {
			return PlatformPS3
		}
	}
	// Estrutura solta da extração PS3 (USRDIR) / PSARC extraído. "LocKit"
	// NÃO entra aqui: sem caixa ele colide com "lockit" do PC. O USRDIR do
	// PS3 é reconhecido pelo FFX_Data.psarc acima; a extração, por de_lockit.
	if findDirWithin(root, "de_lockit", 5) {
		return PlatformPS3
	}
	if p := sampleTexturePlatform(root, 200); p != "" {
		return p
	}
	return PlatformSteam
}

// EffectiveRoot devolve a raiz de dados efetiva para a plataforma. No PS3 a
// pasta original do jogo pode ser o disc root (contendo PS3_GAME/USRDIR) ou o
// próprio USRDIR; em ambos, a árvore solta e o .psarc vivem no USRDIR.
func EffectiveRoot(root string, platform Platform) string {
	if platform != PlatformPS3 || root == "" {
		return root
	}
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		return root
	}
	if d, ok := FindEntryCI(root, "PS3_GAME"); ok {
		if u, ok := FindEntryCI(d, "USRDIR"); ok {
			return u
		}
	}
	if u, ok := FindEntryCI(root, "USRDIR"); ok {
		return u
	}
	return root
}

// FindEntryCI resolve um nome de arquivo/pasta dentro de dir sem diferenciar
// caixa (a árvore do PS3 usa GameData/PS3Data/LocKit, o PC usa
// gamedata/ps3data/lockit). Devolve o caminho com a caixa real do disco.
func FindEntryCI(dir, name string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name()), true
		}
	}
	return "", false
}

// ResolvePathCI resolve um caminho relativo ao GameFilesRoot componente a
// componente, sem diferenciar caixa. É o fallback dos caminhos canônicos do
// app (lockit, psarc) quando a árvore veio com outra caixa (PS3).
func ResolvePathCI(rel string) (string, bool) {
	return resolvePathCIFrom(GameFilesRoot, rel)
}

// ResolvePathCIFrom resolve rel a partir de root mantendo a CAIXA REAL de
// cada componente (ver ResolvePathCI). É o mesmo usado para as raízes do
// ModsRoot da plataforma (ffx_data × FFX_Data).
func ResolvePathCIFrom(root, rel string) (string, bool) {
	return resolvePathCIFrom(root, rel)
}

// resolvePathCIFrom resolve rel a partir de root mantendo a CAIXA REAL de
// cada componente (ver ResolvePathCI).
func resolvePathCIFrom(root, rel string) (string, bool) {
	clean := filepath.Clean(rel)
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", false
	}
	cur := root
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		next, ok := FindEntryCI(cur, part)
		if !ok {
			return "", false
		}
		cur = next
	}
	return cur, true
}

// findDirWithin procura um diretório por nome (sem caixa) até maxDepth.
// Ignora mods/ (overlay de tradução, que pode ter sobras da outra
// plataforma) — a detecção olha só a árvore pristine.
func findDirWithin(root, want string, maxDepth int) bool {
	var walk func(dir string, depth int) bool
	walk = func(dir string, depth int) bool {
		if depth > maxDepth {
			return false
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if !e.IsDir() || strings.EqualFold(e.Name(), "mods") {
				continue
			}
			if strings.EqualFold(e.Name(), want) {
				return true
			}
			if walk(filepath.Join(dir, e.Name()), depth+1) {
				return true
			}
		}
		return false
	}
	return walk(root, 0)
}

// sampleTexturePlatform lê o header das primeiras texturas (até limit) até
// achar GCM/DX11; "" quando a árvore não tem textura. Ignora mods/.
func sampleTexturePlatform(root string, limit int) Platform {
	found := Platform("")
	seen := 0
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || found != "" {
			return nil
		}
		if d.IsDir() {
			if strings.EqualFold(d.Name(), "mods") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".dds.phyre") {
			return nil
		}
		seen++
		if seen > limit {
			return filepath.SkipAll
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		buf := make([]byte, 16)
		_, _ = f.Read(buf)
		_ = f.Close()
		if string(buf[0:4]) == "PHYR" && binary.BigEndian.Uint32(buf[12:16]) == 0x47434D00 {
			found = PlatformPS3
			return filepath.SkipAll
		}
		if string(buf[0:4]) == "RYHP" && binary.LittleEndian.Uint32(buf[12:16]) == 0x44583131 {
			found = PlatformSteam
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
