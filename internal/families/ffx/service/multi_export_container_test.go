package services

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/testdata/ffx/tempdir"
)

// buildTestVBF monta um .vbf legível por vbf.Open com os arquivos informados
// (todos menores que um bloco de 64 KiB, blocos crus).
func buildTestVBF(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)

	var nameTable []byte
	nameOff := map[string]int{}
	for _, n := range names {
		nameOff[n] = len(nameTable)
		nameTable = append(nameTable, n...)
		nameTable = append(nameTable, 0)
	}
	blocks := 0
	for _, n := range names {
		if len(files[n]) > 0 {
			blocks++
		}
	}
	headerLen := 16 + len(names)*48 + 4 + len(nameTable) + blocks*2

	var buf bytes.Buffer
	u32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		buf.Write(b[:])
	}
	u64 := func(v uint64) {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v)
		buf.Write(b[:])
	}
	u16 := func(v uint16) {
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], v)
		buf.Write(b[:])
	}

	u32(vbf.Magic)
	u32(uint32(headerLen))
	u64(uint64(len(names)))
	for range names {
		buf.Write(make([]byte, md5.Size))
	}
	off := uint64(headerLen)
	block := uint32(0)
	for _, n := range names {
		data := files[n]
		u32(block)
		u32(0)
		u64(uint64(len(data)))
		u64(off)
		u64(uint64(nameOff[n]))
		if len(data) > 0 {
			off += uint64(len(data))
			block++
		}
	}
	u32(uint32(4 + len(nameTable)))
	buf.Write(nameTable)
	for _, n := range names {
		if len(files[n]) > 0 {
			u16(uint16(len(files[n])))
		}
	}
	for _, n := range names {
		buf.Write(files[n])
	}
	trailer := md5.Sum(buf.Bytes()[:headerLen])
	buf.Write(trailer[:])
	return buf.Bytes()
}

// TestExportMultiContainerMaterializedOncePerPlatform exporta duas versões a
// partir de um VBF (fonte em container, não árvore extraída): a plataforma é
// materializada uma vez e as duas versões leem do mesmo temp tree.
func TestExportMultiContainerMaterializedOncePerPlatform(t *testing.T) {
	tmp := tempdir.TempDir(t)
	files := map[string][]byte{}
	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		seed := filepath.Join(tmp, "seed_"+version.String())
		if err := os.MkdirAll(seed, 0o755); err != nil {
			t.Fatal(err)
		}
		writeTreeEvent(t, seed, common.PlatformSteam, version, "azit0000", []string{"Hello " + version.String()})
		rel, err := event.EventRelPath("azit0000")
		if err != nil {
			t.Fatal(err)
		}
		locRoot := common.GetLocalizationRootForVersion(version, common.DefaultLocalization)
		data, err := os.ReadFile(filepath.Join(seed, locRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		vbfRel := filepath.ToSlash(filepath.Join(locRoot, filepath.FromSlash(rel)))
		files[vbfRel] = data
	}

	containerDir := filepath.Join(tmp, "steam_container")
	if err := os.MkdirAll(containerDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(containerDir, "FFX_Data.vbf"), buildTestVBF(t, files), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := interactions.NewAppConfig()
	cfg.SetGameVersion(common.GameVersionFFX)
	cfg.SetLocation("ModsLocation", filepath.Join(tmp, "mods"))
	cfg.SetLocation("ExportsLocation", filepath.Join(tmp, "exports"))
	interactions.NewInteractionServiceWithConfig(cfg)
	cfg.SetPlatformLocation(common.PlatformSteam, containerDir)

	res, err := NewMetadataService(nil).ExportMultiText(MultiExportRequest{
		Versions:  []string{"ffx", "ffx2"},
		Platforms: []string{"steam"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1 artefato (events)", res.Files)
	}
	if res.Specific != 2 || res.Rows != 2 {
		t.Fatalf("specific=%d rows=%d, quer 2/2 (uma row por versão): %+v", res.Specific, res.Rows, res)
	}
	if len(res.Scopes) != 2 || res.Scopes[0].Version != "ffx" || res.Scopes[1].Version != "ffx2" {
		t.Fatalf("scopes = %+v, quer ffx/ffx2 na mesma plataforma", res.Scopes)
	}
}
