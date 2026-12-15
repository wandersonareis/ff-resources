package common

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Platform identifica a origem dos dados do jogo. É o eixo que separa o
// formato de container/localização sem duplicar o app:
//
//   - Steam/PC: texturas .dds.phyre DX11, árvore extraída do .vbf (ou o
//     próprio .vbf como fonte) e lockit em lockit/ffx_loc_kit_ps3_<lang>.bin;
//   - PS3: texturas .dds.phyre GCM, árvore extraída do FFX_Data.psarc e
//     LocKit solto em FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_<LANG>.BIN;
//   - PS4: texturas .dds.phyre GNM, árvore dividida em
//     FFX_Data_P1..P13.psarc (e FFX-2_Data_P1..P8.psarc), LocKit dentro da
//     parte 1.
//   - NSW (Nintendo Switch): texturas .dds.phyre NVN, containers .vbf em
//     romfs/data (Common_Data/FFX_Data/FFX2_Data + metamenu), LocKit dentro
//     do FFX_Data.vbf.
//
// O texto (ffx_ps2) é o MESMO layout nas plataformas; o que muda é o
// container da imagem, o diretório/nome do lockit e a validação da instalação.
type Platform string

const (
	PlatformSteam Platform = "steam"
	PlatformPS3   Platform = "ps3"
	PlatformPS4   Platform = "ps4"
	PlatformNSW   Platform = "nsw"
)

// NSWTitleID é o fallback do título do Switch (FFX/X-2 HD Remaster) quando
// a origem configurada não carrega um title id em nenhum segmento do
// caminho. NSWTitleSegment resolve sempre "<TITLE_ID>/romfs".
const NSWTitleID = "0100FE500D0CA000"

// NSWRomfsDir é o nome da pasta do romfs dentro do título no dump do
// Switch — e o segmento final obrigatório do overlay de mods do NSW.
const NSWRomfsDir = "romfs"

// ResolveNSWTitleSegment resolve o prefixo de título/romfs do overlay de
// mods do NSW a partir da ORIGEM configurada (a pasta romfs do dump no
// campo do executável): "<title id>/romfs".
//
// A origem manda quando ela tem os dois segmentos: um title id (segmento
// de exatamente 16 caracteres hexadecimais, qualquer um — em geral o que
// fica colado antes do romfs/) e o romfs/. O que faltar cai para as
// constantes NSWTitleID/NSWRomfsDir: apontar "…/romfs/data", uma pasta
// com .vbf soltos ou nada rende o segmento constante
// "0100FE500D0CA000/romfs". O prefixo é OBRIGATÓRIO no destino: sem
// injetar no .vbf, o jogo/emulador só aplica o arquivo solto do overlay
// a partir de "<TITLE_ID>/romfs/<caminho interno>".
//
// O retorno usa "/" (formato de caminho interno); quem monta caminho de
// disco converte com filepath.FromSlash.
func ResolveNSWTitleSegment(origin string) string {
	title := NSWTitleID
	if segments := nswPathSegments(origin); len(segments) > 0 {
		if t, ok := nswTitleIDInSegments(segments); ok {
			title = t
		}
	}
	return title + "/" + NSWRomfsDir
}

// nswPathSegments quebra um caminho (com "\" ou "/") em segmentos não
// vazios. Segmento de volume ("C:") fica na lista, inofensivo: não é
// title id nem romfs.
func nswPathSegments(origin string) []string {
	origin = strings.TrimSpace(strings.ReplaceAll(origin, "\\", "/"))
	if origin == "" {
		return nil
	}
	var segments []string
	for s := range strings.SplitSeq(origin, "/") {
		if s != "" {
			segments = append(segments, s)
		}
	}
	return segments
}

// nswTitleIDInSegments procura o title id dos segmentos: primeiro o que
// fica imediatamente antes de um romfs (a forma canônica
// "…/<TITLE_ID>/romfs"), senão o ÚLTIMO segmento de 16 hex do caminho
// (pasta do título apontada sem o romfs junto). Devolve em maiúsculas.
func nswTitleIDInSegments(segments []string) (string, bool) {
	for i, s := range segments {
		if strings.EqualFold(s, NSWRomfsDir) && i > 0 && IsNSWTitleIDSegment(segments[i-1]) {
			return strings.ToUpper(segments[i-1]), true
		}
	}
	for _, segment := range slices.Backward(segments) {
		if IsNSWTitleIDSegment(segment) {
			return strings.ToUpper(segment), true
		}
	}
	return "", false
}

// IsNSWTitleIDSegment informa se o segmento é um title id do Switch:
// exatamente 16 caracteres hexadecimais.
func IsNSWTitleIDSegment(segment string) bool {
	if len(segment) != 16 {
		return false
	}
	for _, r := range segment {
		isHex := ('0' <= r && r <= '9') || ('a' <= r && r <= 'f') || ('A' <= r && r <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

// String devolve o rótulo canônico ("steam"|"ps3"|"ps4"|"nsw").
func (p Platform) String() string {
	switch p {
	case PlatformPS3:
		return "ps3"
	case PlatformPS4:
		return "ps4"
	case PlatformNSW:
		return "nsw"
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
	case "nsw", "switch", "nintendoswitch", "nintendo switch", "nintendo-switch":
		return PlatformNSW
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
	case PlatformNSW:
		return "NSWGameFilesLocation"
	default:
		return "SteamGameFilesLocation"
	}
}

// ConfigurablePlatforms são as plataformas com pasta própria no config.
func ConfigurablePlatforms() []Platform {
	return []Platform{PlatformSteam, PlatformPS3, PlatformPS4, PlatformNSW}
}

var currentPlatform = PlatformSteam

// CurrentPlatform devolve a plataforma ativa do processo.
func CurrentPlatform() Platform { return currentPlatform }

// SetCurrentPlatform define a plataforma ativa.
func SetCurrentPlatform(p Platform) { currentPlatform = p }

// nswTitleSegment é o prefixo "<TITLE_ID>/romfs" ativo do overlay de mods
// do NSW, resolvido da origem configurada (ver ResolveNSWTitleSegment).
// Sem origem configurada vale o fallback constante — o destino em mods/
// precisa ser estável mesmo antes de o usuário apontar o dump.
var nswTitleSegment = ResolveNSWTitleSegment("")

// NSWTitleSegment devolve o prefixo "<TITLE_ID>/romfs" ativo do overlay
// do NSW (formato de caminho interno, com "/").
func NSWTitleSegment() string { return nswTitleSegment }

// SetNSWTitleSegmentFromPath resolve o prefixo de título/romfs a partir
// da origem configurada e o aplica ao overlay. É chamado pela config
// sempre que a plataforma muda para o NSW ou o caminho do romfs muda;
// origem vazia/inválida volta ao fallback constante.
func SetNSWTitleSegmentFromPath(origin string) {
	nswTitleSegment = ResolveNSWTitleSegment(origin)
}

// DetectPlatform tenta descobrir a plataforma a partir da raiz de dados
// (GameFilesLocation ou pasta do jogo):
//
//  1. partes PS4 (FFX_Data_P<N>.psarc) — marcador mais forte do MULTI;
//  2. marcadores de disco/extração do PS3 (PS3_GAME, PS3_UPDATE,
//     FFX_Data.psarc, de_lockit, LocKit);
//  3. marcadores do dump PS4 (eboot.bin exato, elfs phyreApp, sce_sys);
//  4. marcadores do dump NSW (.nrr/, GameSetting.ini, Common_Data.vbf);
//  5. amostra de texturas: GCM (PS3), GNM (PS4), NVN (NSW) ou DX11 (Steam);
//  6. default Steam.
//
// A detecção é heurística e barata; o config permite a escolha explícita.
func DetectPlatform(root string) Platform {
	if root == "" {
		return PlatformSteam
	}
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}

	// PS4: o dump divide os dados em partes na raiz. Vem antes do PSARC
	// único para um repack do PS4 (com eboot.bin) não cair como PS3.
	if len(PS4PartPaths(root, GameVersionFFX)) > 0 ||
		len(PS4PartPaths(root, GameVersionFFX2)) > 0 {
		return PlatformPS4
	}
	for _, name := range []string{"PS3_GAME", "PS3_UPDATE"} {
		if _, ok := FindEntryCI(root, name); ok {
			return PlatformPS3
		}
	}
	// PS4: eboot.bin é minúsculo no dump; o PS3 usa EBOOT.BIN (maiúsculo)
	// dentro do USRDIR, então a comparação é EXATA.
	if hasPS4Markers(root) {
		return PlatformPS4
	}
	for _, name := range []string{"FFX_Data.psarc", "FFX-2_Data.psarc"} {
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
	// NSW: o dump do Switch (yuzu/Atmosphere) tem romfs/data/*.vbf, a pasta
	// .nrr dos shaders e o GameSetting.ini. Vem ANTES da amostra de textura
	// e do default Steam — sem isso o dump caía como Steam.
	if hasNSWMarkers(root) {
		return PlatformNSW
	}
	if p := sampleTexturePlatform(root, 200); p != "" {
		return p
	}
	return PlatformSteam
}

// hasNSWMarkers reconhece o dump do Nintendo Switch. O marcador mais forte
// é o Common_Data.vbf, que só existe no Switch; .nrr (shaders NVN) e
// GameSetting.ini fecham a conta. A raiz pode ser o romfs, a pasta data
// dentro dele ou a pasta do título (0100FE500D0CA000) que contém romfs/ —
// as três são olhadas.
func hasNSWMarkers(root string) bool {
	bases := []string{root, filepath.Join(root, DirData)}
	if romfs, ok := FindEntryCI(root, "romfs"); ok {
		bases = append(bases, romfs, filepath.Join(romfs, DirData))
	}
	for _, base := range bases {
		if _, ok := FindEntryCI(base, "Common_Data.vbf"); ok {
			return true
		}
		if _, ok := FindEntryCI(base, ".nrr"); ok {
			return true
		}
		if _, ok := FindEntryCI(base, "GameSetting.ini"); ok {
			return true
		}
	}
	return false
}

// hasPS4Markers reconhece o dump do PS4 fora das partes: eboot.bin minúsculo
// (o PS3 usa EBOOT.BIN), os elfs phyreApp/SideStory e a pasta sce_sys.
func hasPS4Markers(root string) bool {
	for _, name := range []string{"ffx_phyreApp.elf", "ffx2_phyreApp.elf", "SideStory.elf", "eboot.bin"} {
		if p, ok := findEntryExact(root, name); ok {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return true
			}
		}
	}
	if _, ok := FindEntryCI(root, "sce_sys"); ok {
		return true
	}
	return false
}

// findEntryExact resolve um nome diferenciando caixa (o dump do PS4 usa
// eboot.bin; o PS3, EBOOT.BIN).
func findEntryExact(dir, name string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		if e.Name() == name {
			return filepath.Join(dir, e.Name()), true
		}
	}
	return "", false
}

// EffectiveRoot devolve a raiz de dados efetiva para a plataforma. No PS3 a
// pasta original do jogo pode ser o disc root (contendo PS3_GAME/USRDIR) ou o
// próprio USRDIR; em ambos, a árvore solta e o .psarc vivem no USRDIR. Um
// caminho de ARQUIVO (ex.: um .psarc escolhido à mão) usa o diretório.
func EffectiveRoot(root string, platform Platform) string {
	if root == "" {
		return root
	}
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		return filepath.Dir(root)
	}
	if platform != PlatformPS3 {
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
	for part := range strings.SplitSeq(clean, string(filepath.Separator)) {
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
		// GNM (PS4): magic "RYHP" LE, size 88, platformId LE 0x474E4D02
		// (os 3 bytes altos são "GNM"; o baixo é a versão).
		if string(buf[0:4]) == "RYHP" &&
			binary.LittleEndian.Uint32(buf[4:8]) == 88 &&
			binary.LittleEndian.Uint32(buf[12:16])>>8 == 0x474E4D {
			found = PlatformPS4
			return filepath.SkipAll
		}
		if string(buf[0:4]) == "RYHP" &&
			binary.LittleEndian.Uint32(buf[4:8]) == 84 &&
			binary.LittleEndian.Uint32(buf[12:16]) == 0x44583131 {
			found = PlatformSteam
			return filepath.SkipAll
		}
		// NVN (Switch): magic "RYHP" LE, header 88 (como o GNM) e platformId
		// 0x4E564E00 ("NVN").
		if string(buf[0:4]) == "RYHP" &&
			binary.LittleEndian.Uint32(buf[4:8]) == 88 &&
			binary.LittleEndian.Uint32(buf[12:16])&0xFFFFFF00 == 0x4E564E00 {
			found = PlatformNSW
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
