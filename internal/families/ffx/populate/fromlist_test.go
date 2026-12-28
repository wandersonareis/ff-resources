package populate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

func entryOf(rel string, data []byte) ListEntry {
	return ListEntry{Rel: rel, Size: uint64(len(data)), Hash: xxhash.Sum64(data)}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Dois .vbf (FFX + FFX-2) no mesmo diretório: o populate por lista enxerga
// os DOIS containers (regressão do bug "só o primeiro container abre").
func TestPopulateListMultiContainerVBF(t *testing.T) {
	dir := t.TempDir()
	dataFFX := []byte("MACRODIC-FFX")
	dataFFX2 := []byte("EVENT-FFX2")
	relFFX := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	relFFX2 := "ffx_ps2/ffx2/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin"
	writeFile(t, filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, map[string][]byte{relFFX: dataFFX}))
	writeFile(t, filepath.Join(dir, "FFX2_Data.vbf"), buildVBF(t, map[string][]byte{relFFX2: dataFFX2}))

	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PopulateList(testEnv(common.PlatformSteam), common.PlatformSteam, dest, ListOptions{
		Roots:   []string{dir},
		Entries: []ListEntry{entryOf(relFFX, dataFFX), entryOf(relFFX2, dataFFX2)},
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Written != 2 || res.Total != 2 || res.Missing != 0 {
		t.Fatalf("resultado = %+v, queria 2 gravados de 2 (failed=%v)", res, res.Failed)
	}
	for rel, want := range map[string][]byte{relFFX: dataFFX, relFFX2: dataFFX2} {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("lendo %s: %v", rel, err)
		}
		if string(got) != string(want) {
			t.Fatalf("%s = %q, queria %q", rel, got, want)
		}
	}
}

// O Common_Data.vbf do NSW guarda tudo sob "common_data/": a entrada da
// lista (canônica) casa com o índice sem o prefixo.
func TestPopulateListStripCommonDataNSW(t *testing.T) {
	dir := t.TempDir()
	data := []byte("MACRODIC-NSW")
	rel := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	writeFile(t, filepath.Join(dir, "Common_Data.vbf"), buildVBF(t, map[string][]byte{"common_data/" + rel: data}))

	dest := filepath.Join(t.TempDir(), "nsw")
	res, err := PopulateList(testEnv(common.PlatformNSW), common.PlatformNSW, dest, ListOptions{
		Roots:   []string{dir},
		Entries: []ListEntry{entryOf(rel, data)},
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Written != 1 {
		t.Fatalf("resultado = %+v, queria 1 gravado (failed=%v)", res, res.Failed)
	}
	if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err != nil {
		t.Fatalf("destino sem o arquivo canônico: %v", err)
	}
}

// Complemento: existente pristine (tamanho+hash) é pulado intocado;
// mesmo tamanho com bytes outros (corrompido) e tamanho divergente são
// ambos reparados — só tamanho não basta.
func TestPopulateListComplementoPulaERepara(t *testing.T) {
	dir := t.TempDir()
	dataA := []byte("AAAA")
	dataB := []byte("BBBBBB")
	relA := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	relB := "ffx_ps2/ffx2/master/new_uspc/menu/macrodic.dcp"
	writeFile(t, filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, map[string][]byte{relA: dataA, relB: dataB}))

	dest := filepath.Join(t.TempDir(), "steam")
	writeFile(t, filepath.Join(dest, filepath.FromSlash(relA)), []byte("XXXX"))  // mesmo tamanho, bytes outros (corrompido)
	writeFile(t, filepath.Join(dest, filepath.FromSlash(relB)), []byte("curto")) // tamanho divergente

	res, err := PopulateList(testEnv(common.PlatformSteam), common.PlatformSteam, dest, ListOptions{
		Roots:   []string{dir},
		Entries: []ListEntry{entryOf(relA, dataA), entryOf(relB, dataB)},
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Existing != 0 || res.Repaired != 2 || res.Written != 0 || res.ExistingCorrupt != 2 {
		t.Fatalf("resultado = %+v, queria Repaired=2 ExistingCorrupt=2", res)
	}
	gotA, _ := os.ReadFile(filepath.Join(dest, filepath.FromSlash(relA)))
	if string(gotA) != string(dataA) {
		t.Fatalf("arquivo corrompido não foi reparado: %q", gotA)
	}
	gotB, _ := os.ReadFile(filepath.Join(dest, filepath.FromSlash(relB)))
	if string(gotB) != string(dataB) {
		t.Fatalf("arquivo reparado = %q, queria %q", gotB, dataB)
	}
	// Nada de temporário .populate-* sobrando no destino.
	_ = filepath.WalkDir(dest, func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.Contains(d.Name(), ".populate-") {
			t.Fatalf("temporário sobrando: %s", path)
		}
		return nil
	})
}

// Hash da fonte ≠ lista (fonte não-pristine: PSARC recriado/tradução
// appendada) recusa a escrita; entrada ausente dos containers é faltante.
func TestPopulateListDivergenteEMissing(t *testing.T) {
	dir := t.TempDir()
	data := []byte("BYTES-REAIS")
	rel := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	writeFile(t, filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, map[string][]byte{rel: data}))

	dest := filepath.Join(t.TempDir(), "steam")
	bad := entryOf(rel, []byte("BYTES-OUTROS")) // hash não bate com a fonte
	gone := entryOf("ffx_ps2/ffx2/master/new_uspc/menu/menumain.bin", []byte("ninguem"))
	res, err := PopulateList(testEnv(common.PlatformSteam), common.PlatformSteam, dest, ListOptions{
		Roots:   []string{dir},
		Entries: []ListEntry{bad, gone},
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Written != 0 || res.Divergent != 1 || res.Missing != 1 {
		t.Fatalf("resultado = %+v", res)
	}
	if len(res.DivergentList) != 1 || res.DivergentList[0] != rel {
		t.Fatalf("amostra divergente = %v", res.DivergentList)
	}
	if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); !os.IsNotExist(err) {
		t.Fatalf("divergente não devia ter sido escrito: %v", err)
	}
}

// Preview conta sem gravar: indexa os containers, não lê payload nem cria destino.
func TestPreviewListNaoGrava(t *testing.T) {
	dir := t.TempDir()
	data := []byte("BYTES")
	rel := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	writeFile(t, filepath.Join(dir, "FFX_Data.vbf"), buildVBF(t, map[string][]byte{rel: data}))

	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PreviewList(testEnv(common.PlatformSteam), common.PlatformSteam, ListOptions{
		Roots:   []string{dir},
		Dest:    dest,
		Entries: []ListEntry{entryOf(rel, data), entryOf("ffx_ps2/ffx2/master/new_uspc/menu/macrodic.dcp", []byte("x"))},
	})
	if err != nil {
		t.Fatalf("PreviewList: %v", err)
	}
	if res.Total != 2 || res.Found != 1 || res.ToWrite != 1 || res.Missing != 1 {
		t.Fatalf("preview = %+v", res)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("preview criou o destino: %v", err)
	}
}

// Solto do PS3 (LocKit fora do PSARC): a entrada da lista com a caixa REAL
// do dump é achada na raiz solta e gravada com esse caminho em data/ps3.
func TestPopulateListLoosePS3(t *testing.T) {
	usrdir := t.TempDir()
	lockitRel := "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN"
	data := []byte("LOCKIT-PS3")
	writeFile(t, filepath.Join(usrdir, filepath.FromSlash(lockitRel)), data)

	dest := filepath.Join(t.TempDir(), "ps3")
	res, err := PopulateList(testEnv(common.PlatformPS3), common.PlatformPS3, dest, ListOptions{
		Roots:      []string{t.TempDir()}, // nenhum container: solto basta
		LooseRoots: []string{usrdir},
		Entries:    []ListEntry{entryOf(lockitRel, data)},
	})
	if err != nil {
		t.Fatalf("PopulateList: %v", err)
	}
	if res.Written != 1 {
		t.Fatalf("resultado = %+v (failed=%v)", res, res.Failed)
	}
	got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(lockitRel)))
	if err != nil || string(got) != string(data) {
		t.Fatalf("destino = %q, %v", got, err)
	}
}

// Opt-in contra dump real: popula um subconjunto da LISTA EMBUTIDA do steam
// a partir dos .vbf de FFX_CONTAINER_ROOT e confere hash de cada arquivo.
// Sem a env, pula (nunca falha por fixture ausente — regra do repo).
func TestPopulateListRealSteamSubset(t *testing.T) {
	root := os.Getenv(ContainerRootEnv)
	if root == "" {
		t.Skip("defina FFX_CONTAINER_ROOT com a pasta data do Steam para o teste real")
	}
	list, err := LoadList(common.PlatformSteam)
	if err != nil {
		t.Fatal(err)
	}
	var subset []ListEntry
	for _, e := range list {
		if strings.HasPrefix(e.Rel, "ffx_ps2/") {
			subset = append(subset, e)
		}
		if len(subset) >= 25 {
			break
		}
	}
	dest := filepath.Join(t.TempDir(), "steam")
	res, err := PopulateList(testEnv(common.PlatformSteam), common.PlatformSteam, dest, ListOptions{
		Roots:   []string{root},
		Entries: subset,
	})
	if err != nil {
		t.Fatalf("PopulateList real: %v", err)
	}
	if res.Written == 0 {
		t.Fatalf("nada gravado do dump real (failed=%v missing=%d)", res.Failed, res.Missing)
	}
	for _, e := range subset {
		p := filepath.Join(dest, filepath.FromSlash(e.Rel))
		data, err := os.ReadFile(p)
		if err != nil {
			continue // faltante/divergente já contado no resultado
		}
		if xxhash.Sum64(data) != e.Hash {
			t.Fatalf("hash de %s gravado ≠ lista embutida", e.Rel)
		}
	}
}
