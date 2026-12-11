package common

// LOCALIZAÇÃO DAS PARTES DO PS4 — o PS4 não usa FFX_Data.psarc: o conteúdo é
// dividido em FFX_Data_P1..P13 (FFX) e FFX-2_Data_P1..P8 (FFX-2). A raiz do
// dump tem as partes ao lado de eboot.bin/sce_sys; o PS3 mantém um arquivo
// único no USRDIR. Estas funções concentram o glob/ordenação para o overlay e
// para a validação da instalação não divergirem.

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// PS4DataBaseName devolve o prefixo do arquivo de dados da versão:
// "FFX_Data" (FFX/Eternal Calm) ou "FFX-2_Data" (FFX-2/Last Mission).
func PS4DataBaseName(version GameVersion) string {
	switch version {
	case GameVersionFFX2, GameVersionLastMiss:
		return "FFX-2_Data"
	default:
		return "FFX_Data"
	}
}

// PS4PartPaths devolve as partes <base>_P<N>.psarc de dir, ordenadas por N.
// Lista vazia = não há partes (PS3, árvore extraída ou pasta errada).
func PS4PartPaths(dir string, version GameVersion) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	prefix := strings.ToLower(PS4DataBaseName(version)) + "_p"
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lower := strings.ToLower(e.Name())
		if !strings.HasPrefix(lower, prefix) || !strings.HasSuffix(lower, ".psarc") {
			continue
		}
		num := strings.TrimSuffix(strings.TrimPrefix(lower, prefix), ".psarc")
		if num == "" {
			continue
		}
		if _, err := strconv.Atoi(num); err != nil {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	sort.SliceStable(out, func(i, j int) bool {
		ni, _ := PS4PartNumber(out[i])
		nj, _ := PS4PartNumber(out[j])
		return ni < nj
	})
	return out
}

// PS4PartNumber extrai o N de "..._P<N>.psarc".
func PS4PartNumber(path string) (int, bool) {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".psarc") {
		return 0, false
	}
	stem := strings.TrimSuffix(base, ".psarc")
	i := strings.LastIndex(stem, "_p")
	if i < 0 || i+2 >= len(stem) {
		return 0, false
	}
	n, err := strconv.Atoi(stem[i+2:])
	if err != nil {
		return 0, false
	}
	return n, true
}

// IsPS4PartName informa se o nome é uma parte de dados do PS4
// (FFX_Data_P<N>.psarc / FFX-2_Data_P<N>.psarc).
func IsPS4PartName(name string) bool {
	lower := strings.ToLower(filepath.Base(name))
	if !strings.HasSuffix(lower, ".psarc") {
		return false
	}
	for _, base := range []string{"ffx_data", "ffx-2_data"} {
		prefix := base + "_p"
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		num := strings.TrimSuffix(strings.TrimPrefix(lower, prefix), ".psarc")
		if _, err := strconv.Atoi(num); err == nil {
			return true
		}
	}
	return false
}

// PS3PsarcPath localiza o PSARC único da versão em dir (sem diferenciar
// caixa). O PS4 pode cair nele quando um repack gerou o arquivo único.
func PS3PsarcPath(dir string, version GameVersion) (string, bool) {
	return FindEntryCI(dir, PS4DataBaseName(version)+".psarc")
}

// PS4ExpectedPart é o nome da primeira parte esperada pela versão ativa
// (usado nos avisos da validação).
func PS4ExpectedPart(version GameVersion) string {
	return PS4DataBaseName(version) + "_P1.psarc"
}
