package common

import (
	"os"
	"path/filepath"
	"strings"
)

// Platform identifica a origem dos dados da trilogia. O texto (ZTR) é o mesmo
// nas três; o que muda é o nome dos filelists, os white bins e o formato das
// texturas.
type Platform string

const (
	PlatformWin32 Platform = "win32"
	PlatformPS3   Platform = "ps3"
	PlatformX360  Platform = "x360"
)

func (p Platform) String() string { return string(p) }

// ParsePlatform normaliza o nome vindo do config (steam/pc = win32).
func ParsePlatform(s string) Platform {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ps3", "playstation3", "playstation-3", "playstation 3":
		return PlatformPS3
	case "x360", "xbox360", "xbox-360", "xbox 360":
		return PlatformX360
	default:
		return PlatformWin32
	}
}

// ConfigurablePlatforms são as plataformas oferecidas na UI.
func ConfigurablePlatforms() []Platform {
	return []Platform{PlatformWin32, PlatformPS3, PlatformX360}
}

// ArtifactPlatform devolve o nome da plataforma na IDENTIDADE do artefato
// (gtk1.platform/metadata.platform): o Steam aparece como "steam" (o mesmo nome
// do layout de dados e da UI), embora o filesystem/filelist internos continuem
// "win32". PS3/X360 são os próprios nomes.
func ArtifactPlatform(p Platform) string {
	if p == PlatformWin32 {
		return "steam"
	}
	return p.String()
}

// NormalizeArtifactPlatform canoniza um token de plataforma de artefato:
// win32/pc/windows/steam -> steam; ps3; x360. Token vazio devolve vazio.
func NormalizeArtifactPlatform(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return ArtifactPlatform(ParsePlatform(s))
}

// DataSubdir é a subpasta do layout de dados para a plataforma. As três são
// UNIFORMES: data/<plataforma>/partN e mods/<plataforma>/partN.
//
// O Steam usa "steam" (e não "win32") porque é o nome que o usuário reconhece
// e o mesmo que o FFX usa — "win32" é o identificador interno da plataforma.
func DataSubdir(p Platform) string {
	if p == PlatformPS3 || p == PlatformX360 {
		return p.String()
	}
	return "steam"
}

var currentPlatform = PlatformWin32

// CurrentPlatform devolve a plataforma ativa do processo.
func CurrentPlatform() Platform { return currentPlatform }

// SetCurrentPlatform define a plataforma ativa.
func SetCurrentPlatform(p Platform) { currentPlatform = ParsePlatform(p.String()) }

// DetectPlatform tenta descobrir a plataforma pela raiz da instalação. Os
// marcadores reais (filelists/white bins com segmento de plataforma) valem
// mais que o nome da pasta; o default histórico é win32.
func DetectPlatform(root string) Platform {
	root = strings.TrimSpace(root)
	if root == "" {
		return PlatformWin32
	}
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}
	if p := detectByMarkers(root); p != "" {
		return p
	}
	lower := strings.ToLower(filepath.ToSlash(root))
	if strings.Contains(lower, "xbox") || strings.Contains(lower, "x360") {
		return PlatformX360
	}
	if strings.Contains(lower, "ps3") || strings.Contains(lower, "playstation 3") {
		return PlatformPS3
	}
	return PlatformWin32
}

// detectByMarkers procura filelist/white bin com segmento de plataforma num
// raio curto (dumps têm no máximo um nível de disco). Para no primeiro achado.
func detectByMarkers(root string) Platform {
	found := Platform("")
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d == nil || found != "" {
			return nil
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			if rel, rerr := filepath.Rel(root, path); rerr == nil && strings.Count(rel, string(filepath.Separator)) >= 4 {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.ToLower(d.Name())
		if !strings.HasPrefix(name, "filelist") && !strings.HasPrefix(name, "white") {
			return nil
		}
		switch {
		case strings.Contains(name, ".ps3."):
			found = PlatformPS3
		case strings.Contains(name, ".x360."):
			found = PlatformX360
		case strings.Contains(name, ".win32."):
			found = PlatformWin32
		}
		if found != "" {
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
