package common

import "path/filepath"

// GetPathRootForVersion monta ffx_ps2/<versão>/master para uma versão explícita.
// EternalCalm vive sob a árvore ffx; LastMiss, sob a ffx2.
func GetPathRootForVersion(gv GameVersion) string {
	switch gv {
	case GameVersionFFX, GameVersionEternalCalm:
		return filepath.Join("ffx_ps2", GameVersionFFX.String(), "master")
	case GameVersionFFX2, GameVersionLastMiss:
		return filepath.Join("ffx_ps2", GameVersionFFX2.String(), "master")
	default:
		return filepath.Join("ffx_ps2", gv.String(), "master")
	}
}

// VersionPathName retorna o nome do diretório de versão usado em caminhos de
// arquivo: "ffx" ou "ffx2". EternalCalm divide a árvore com o FFX e LastMiss
// com o FFX-2 (expansões), então normalizam para o jogo-pai. Só existem
// esses dois nomes, sem variação.
func VersionPathName(version GameVersion) string {
	switch version {
	case GameVersionFFX, GameVersionEternalCalm:
		return GameVersionFFX.String()
	case GameVersionFFX2, GameVersionLastMiss:
		return GameVersionFFX2.String()
	default:
		return version.String()
	}
}

// GetLocalizationRootForVersion monta a raiz de localização para uma versão
// explícita, sem ler a versão global. EternalCalm resolve sob a árvore ffx;
// LastMiss, sob a ffx2.
func GetLocalizationRootForVersion(version GameVersion, localization string) string {
	return filepath.Join(GetPathRootForVersion(version), "new_"+localization+"pc")
}
