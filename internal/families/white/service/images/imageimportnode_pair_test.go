package images

// Import do PAR completo (tabela + payload .imgb) no contexto da árvore: o
// usuário aponta uma metade e a outra é resolvida ao lado dela. Estes testes
// cobrem a validação do par (preview) e a gravação dos dois arquivos com o
// dedup de append do InsertBlobs (reimportar o par idêntico não infla o bin).

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/shared/dto"
)

// pairGTEXSection monta uma seção SEDB+GTEX válida com um mip de mipSize
// bytes (a mesma régua do testGTEXSection do pacote core): o extent da tabela
// de mips é mipSize, então o payload .imgb pareado tem de ter esse tamanho.
func pairGTEXSection(format imgbcore.GTEXFormat, width, height uint16, mipSize uint32) []byte {
	section := make([]byte, 48+20+8)
	binary.LittleEndian.PutUint32(section[0:4], imgbcore.SectionMagic)
	binary.LittleEndian.PutUint32(section[4:8], imgbcore.SectionTypeTxb)
	binary.BigEndian.PutUint32(section[8:12], 1)
	binary.BigEndian.PutUint32(section[16:20], uint32(len(section)))
	copy(section[48:52], "GTEX")
	h := 52
	section[h+0] = 1 // version
	section[h+2] = byte(format)
	section[h+3] = 1 // mips
	section[h+5] = byte(imgbcore.GTEXTypeClassic)
	binary.BigEndian.PutUint16(section[h+6:h+8], width)
	binary.BigEndian.PutUint16(section[h+8:h+10], height)
	binary.BigEndian.PutUint16(section[h+10:h+12], 1)
	binary.BigEndian.PutUint32(section[h+12:h+16], 20)
	binary.BigEndian.PutUint32(section[68:72], 0)       // mip 0: offset
	binary.BigEndian.PutUint32(section[72:76], mipSize) // mip 0: size
	return section
}

// pairWPD embrulha a seção num container WPD de um registro (tex.txb).
func pairWPD(t *testing.T, sec []byte) []byte {
	t.Helper()
	raw, err := wpd.WriteFromParts([]wpd.Part{{Name: "tex", Extension: "txb", Data: sec}})
	if err != nil {
		t.Fatalf("wpd.WriteFromParts: %v", err)
	}
	return raw
}

// pairSectionVar é a seção com um byte do campo Junk trocado: os registros
// (nome + GTEX) ficam idênticos, mas os bytes do arquivo diferem — é o par
// "modificado" usado nos testes de gravação/dedup.
func pairSectionVar(t *testing.T) []byte {
	t.Helper()
	sec := pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48)
	sec[24] ^= 0xFF // Junk (20..48): antes do magic GTEX (48)
	return sec
}

// TestPreviewImportImageNodeBinaryPair cobre a validação do par no preview
// (ref de data/, sem instalação): par completo passa; falta qualquer metade é
// erro nomeando o caminho; payload de tamanho errado é recusado.
func TestPreviewImportImageNodeBinaryPair(t *testing.T) {
	setupInsertEnv(t)
	dataDir, err := config.LoadEnv().PartRoot("data", "part1")
	if err != nil {
		t.Fatal(err)
	}

	// Alvo em data/: a tabela + o .imgb pareado (48 bytes = extent da tabela).
	targetTable := pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48))
	targetPayload := bytes.Repeat([]byte{'A'}, 48)
	servicetest.WriteFile(t, filepath.Join(dataDir, "gui", "pair", "title.win32.xgr"), targetTable)
	servicetest.WriteFile(t, filepath.Join(dataDir, "gui", "pair", "title.win32.imgb"), targetPayload)

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     "gui/pair/title.win32.xgr",
		Payload:  "gui/pair/title.win32.imgb",
		Platform: "win32",
	})

	// O par escolhido (tabela com os mesmos registros + payload do tamanho).
	pickDir := servicetest.TempDir(t)
	candTable := pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48))
	candPayload := bytes.Repeat([]byte{'B'}, 48)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title.win32.xgr"), candTable)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title.win32.imgb"), candPayload)

	svc := ImageService{}
	opts := dto.ImageImportOptions{WriteMods: true}

	t.Run("par completo é compatível", func(t *testing.T) {
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(pickDir, "title.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if !summary.Compatible {
			t.Fatalf("esperava compatível, veio %+v", summary)
		}
		if !summary.Binary {
			t.Fatal("summary Binary=false")
		}
	})

	t.Run("container sem o .imgb irmão falha nomeando o caminho", func(t *testing.T) {
		dir := servicetest.TempDir(t)
		servicetest.WriteFile(t, filepath.Join(dir, "lonely.win32.xgr"), candTable)
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(dir, "lonely.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal("par sem o .imgb deveria ser incompatível")
		}
		if len(summary.Errors) == 0 || !strings.Contains(summary.Errors[0], "lonely.win32.imgb") {
			t.Fatalf("erro deveria nomear o .imgb esperado, veio %+v", summary.Errors)
		}
	})

	t.Run(".imgb sem a tabela ao lado falha como par incompleto", func(t *testing.T) {
		dir := servicetest.TempDir(t)
		servicetest.WriteFile(t, filepath.Join(dir, "title.win32.imgb"), candPayload)
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(dir, "title.win32.imgb"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal(".imgb sem a tabela deveria ser incompatível")
		}
		if len(summary.Errors) == 0 || !strings.Contains(summary.Errors[0], "par incompleto") {
			t.Fatalf("erro deveria dizer par incompleto, veio %+v", summary.Errors)
		}
	})

	t.Run(".imgb apontado resolve o par pela mesma base + extensão do alvo", func(t *testing.T) {
		dir := servicetest.TempDir(t)
		// O par completo com a MESMA base do container alvo (title.win32.*).
		servicetest.WriteFile(t, filepath.Join(dir, "title.win32.xgr"), candTable)
		servicetest.WriteFile(t, filepath.Join(dir, "title.win32.imgb"), candPayload)
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(dir, "title.win32.imgb"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if !summary.Compatible {
			t.Fatalf("par completo apontado pelo .imgb deveria ser compatível: %+v", summary)
		}
	})

	t.Run("o alvo vem pelo nome do par apontado na pasta do nó (nó placeholder não importa)", func(t *testing.T) {
		// Cenário real do LRFFXIII: o nó é um placeholder (`title0_us.win32.xgr`,
		// 128 bytes sem registros) na pasta gui/pair, e o usuário aponta o par
		// `title.win32.*` de outra origem. O alvo são as entradas homônimas do
		// par na pasta do nó (`gui/pair/title.win32.*`), que existem em data/.
		placeholderRef := core.EncodeImageRef(core.ImageRef{
			Source:   "data",
			Path:     "gui/pair/title0_us.win32.xgr",
			Payload:  "gui/pair/title0_us.win32.imgb",
			Platform: "win32",
		})
		summary, err := svc.PreviewImportImageNodeBinary("part1", placeholderRef,
			filepath.Join(pickDir, "title.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if !summary.Compatible {
			t.Fatalf("o par homônimo na pasta do nó deveria ser compatível: %+v", summary)
		}
	})

	t.Run("par sem entrada homônima na pasta do nó falha nomeando a entrada", func(t *testing.T) {
		dir := servicetest.TempDir(t)
		servicetest.WriteFile(t, filepath.Join(dir, "custom.win32.xgr"), candTable)
		servicetest.WriteFile(t, filepath.Join(dir, "custom.win32.imgb"), candPayload)
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(dir, "custom.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal("par sem entrada homônima deveria ser incompatível")
		}
		if len(summary.Errors) == 0 || !strings.Contains(summary.Errors[0], "gui/pair/custom.win32.xgr") {
			t.Fatalf("erro deveria nomear a entrada esperada, veio %+v", summary.Errors)
		}
	})

	t.Run("payload de tamanho errado é recusado", func(t *testing.T) {
		dir := servicetest.TempDir(t)
		servicetest.WriteFile(t, filepath.Join(dir, "title.win32.xgr"), candTable)
		servicetest.WriteFile(t, filepath.Join(dir, "title.win32.imgb"), bytes.Repeat([]byte{'C'}, 16))
		summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
			filepath.Join(dir, "title.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal("payload curto deveria ser incompatível")
		}
		found := false
		for _, e := range summary.Errors {
			if strings.Contains(e, "payload incompatível") {
				found = true
			}
		}
		if !found {
			t.Fatalf("erro de payload esperado, veio %+v", summary.Errors)
		}
	})
}

// TestPreviewImportImageNodeBinaryTargetStub cobre o alvo homônimo que existe
// mas é um placeholder vazio (ex.: os .xgr de idioma ~128 bytes do LRFFXIII):
// o erro diz que o container alvo não tem registros de imagem com GTEX.
func TestPreviewImportImageNodeBinaryTargetStub(t *testing.T) {
	setupInsertEnv(t)
	dataDir, err := config.LoadEnv().PartRoot("data", "part1")
	if err != nil {
		t.Fatal(err)
	}
	// Alvo: um WPD com apenas um registro ykd — não tem registros de imagem.
	stub, err := wpd.WriteFromParts([]wpd.Part{{Name: "screen", Extension: "ykd", Data: []byte("stub")}})
	if err != nil {
		t.Fatal(err)
	}
	servicetest.WriteFile(t, filepath.Join(dataDir, "gui", "stub.win32.xgr"), stub)
	servicetest.WriteFile(t, filepath.Join(dataDir, "gui", "stub.win32.imgb"), bytes.Repeat([]byte{'A'}, 48))

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "data",
		Path:     "gui/stub.win32.xgr",
		Payload:  "gui/stub.win32.imgb",
		Platform: "win32",
	})

	// Par completo em disco com o MESMO nome do alvo (stub.win32.*).
	pickDir := servicetest.TempDir(t)
	servicetest.WriteFile(t, filepath.Join(pickDir, "stub.win32.xgr"),
		pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48)))
	servicetest.WriteFile(t, filepath.Join(pickDir, "stub.win32.imgb"), bytes.Repeat([]byte{'B'}, 48))

	svc := ImageService{}
	summary, err := svc.PreviewImportImageNodeBinary("part1", ref,
		filepath.Join(pickDir, "stub.win32.xgr"), dto.ImageImportOptions{WriteMods: true})
	if err != nil {
		t.Fatalf("PreviewImportImageNodeBinary: %v", err)
	}
	if summary.Compatible {
		t.Fatal("alvo placeholder sem registros deveria ser incompatível")
	}
	if len(summary.Errors) == 0 || !strings.Contains(summary.Errors[0], "sem registros de imagem") {
		t.Fatalf("erro do stub esperado, veio %+v", summary.Errors)
	}
}

// TestImportImageNodeBinaryPairWritesAndDedups grava o par completo (mods +
// filelist) e prova o dedup: reimportar o MESMO par não reanexa nada (o bin
// não infla), porque o InsertBlobs compara com os bytes que o white bin já tem.
func TestImportImageNodeBinaryPairWritesAndDedups(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	filelistPath := filepath.Join(sysDir, "filelistu.win32.bin")
	binPath := filepath.Join(sysDir, "white_imgu.win32.bin")

	// Alvo no white bin: a tabela no setor 0, o payload (48 bytes) no setor 1.
	targetTable := pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48))
	targetPayload := bytes.Repeat([]byte{'A'}, 48)
	bin := make([]byte, 4096)
	copy(bin, targetTable)
	copy(bin[2048:], targetPayload)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("gui/pair.win32.xgr", 0, uint32(len(targetTable))),
		testEntry("gui/pair.win32.imgb", 1, uint32(len(targetPayload)))), 0o644); err != nil {
		t.Fatal(err)
	}
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	ref := core.EncodeImageRef(core.ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/pair.win32.xgr",
		Payload:  "gui/pair.win32.imgb",
		Platform: "win32",
	})

	// O par escolhido: mesma tabela (registros idênticos, bytes diferentes) e
	// payload de 48 bytes com outro conteúdo.
	pickDir := servicetest.TempDir(t)
	candTable := pairWPD(t, pairSectionVar(t))
	candPayload := bytes.Repeat([]byte{'B'}, 48)
	servicetest.WriteFile(t, filepath.Join(pickDir, "pair.win32.xgr"), candTable)
	servicetest.WriteFile(t, filepath.Join(pickDir, "pair.win32.imgb"), candPayload)

	svc := ImageService{}
	opts := dto.ImageImportOptions{WriteMods: true, InsertFilelist: true, Variant: "u"}
	picked := filepath.Join(pickDir, "pair.win32.xgr")

	summary, err := svc.ImportImageNodeBinary("part1", ref, picked, opts)
	if err != nil {
		t.Fatalf("ImportImageNodeBinary: %v", err)
	}
	if !summary.Compatible {
		t.Fatalf("esperava compatível, veio %+v", summary)
	}

	// Os DOIS arquivos do par foram para mods/.
	modsTable := filepath.Join(modsRoot, "steam", "part1_u", "gui", "pair.win32.xgr")
	modsPayload := filepath.Join(modsRoot, "steam", "part1_u", "gui", "pair.win32.imgb")
	gotTable, err := os.ReadFile(modsTable)
	if err != nil {
		t.Fatalf("tabela não gravada em mods: %v", err)
	}
	if !bytes.Equal(gotTable, candTable) {
		t.Fatal("tabela em mods difere da escolhida")
	}
	gotPayload, err := os.ReadFile(modsPayload)
	if err != nil {
		t.Fatalf("payload não gravado em mods: %v", err)
	}
	if !bytes.Equal(gotPayload, candPayload) {
		t.Fatal("payload em mods difere do escolhido")
	}

	// O filelist agora aponta para os bytes novos (os dois).
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	for _, item := range []struct {
		rel  string
		want []byte
	}{
		{"gui/pair.win32.xgr", candTable},
		{"gui/pair.win32.imgb", candPayload},
	} {
		f, rerr := filelist.ResolveImageFile(config.LoadEnv(), "part1", core.ImageRef{
			Source: "filelist", Root: filelistPath, Path: item.rel, Platform: "win32",
		})
		if rerr != nil {
			t.Fatalf("ResolveImageFile(%s): %v", item.rel, rerr)
		}
		got, rerr := f.Read()
		if rerr != nil {
			t.Fatalf("Read(%s): %v", item.rel, rerr)
		}
		if !bytes.Equal(got, item.want) {
			t.Fatalf("filelist devolve bytes diferentes para %s", item.rel)
		}
	}

	// Dedup: reimportar o MESMO par não reanexa — o bin não infla.
	st, err := os.Stat(binPath)
	if err != nil {
		t.Fatal(err)
	}
	sizeAfterFirst := st.Size()
	if _, err := svc.ImportImageNodeBinary("part1", ref, picked, opts); err != nil {
		t.Fatalf("reimport do par: %v", err)
	}
	st, err = os.Stat(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != sizeAfterFirst {
		t.Fatalf("reimport inflou o white bin: %d -> %d (dedup falhou)", sizeAfterFirst, st.Size())
	}
}

// TestImportImageNodeBinaryTargetsByNameOnStubNode reproduz o cenário do
// LRFFXIII: o nó clicado é um placeholder vazio (`title0_us.win32.xgr`, sem
// entrada de payload no índice) e o usuário aponta o par `title0.win32.*`.
// O alvo são as entradas homônimas do par na pasta do nó (o placeholder fica
// intocado) e a inserção reaponta as duas entradas.
func TestImportImageNodeBinaryTargetsByNameOnStubNode(t *testing.T) {
	gameRoot, modsRoot := setupInsertEnv(t)
	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	filelistPath := filepath.Join(sysDir, "filelistu.win32.bin")
	binPath := filepath.Join(sysDir, "white_imgu.win32.bin")

	stub := make([]byte, 128)
	copy(stub, []byte("WPD\x00"))
	targetTable := pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48))
	targetPayload := bytes.Repeat([]byte{'A'}, 48)
	bin := make([]byte, 6144)
	copy(bin[0:], stub)
	copy(bin[2048:], targetTable)
	copy(bin[4096:], targetPayload)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("gui/resident/title0_us.win32.xgr", 0, uint32(len(stub))),
		testEntry("gui/resident/title0.win32.xgr", 1, uint32(len(targetTable))),
		testEntry("gui/resident/title0.win32.imgb", 2, uint32(len(targetPayload)))), 0o644); err != nil {
		t.Fatal(err)
	}
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	nodeRef := core.EncodeImageRef(core.ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/resident/title0_us.win32.xgr",
		Payload:  "gui/resident/title0_us.win32.imgb",
		Platform: "win32",
	})

	pickDir := servicetest.TempDir(t)
	candTable := pairWPD(t, pairSectionVar(t))
	candPayload := bytes.Repeat([]byte{'B'}, 48)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title0.win32.xgr"), candTable)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title0.win32.imgb"), candPayload)

	svc := ImageService{}
	opts := dto.ImageImportOptions{WriteMods: true, InsertFilelist: true, Variant: "u"}
	picked := filepath.Join(pickDir, "title0.win32.xgr")

	preview, err := svc.PreviewImportImageNodeBinary("part1", nodeRef, picked, opts)
	if err != nil {
		t.Fatalf("PreviewImportImageNodeBinary: %v", err)
	}
	if !preview.Compatible {
		t.Fatalf("preview deveria ser compatível pelo nome do par: %+v", preview)
	}

	summary, err := svc.ImportImageNodeBinary("part1", nodeRef, picked, opts)
	if err != nil {
		t.Fatalf("ImportImageNodeBinary: %v", err)
	}
	if !summary.Compatible {
		t.Fatalf("esperava compatível, veio %+v", summary)
	}

	// As entradas homônimas do par receberam os bytes; o placeholder não.
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	readEntry := func(rel string) []byte {
		f, rerr := filelist.ResolveImageFile(config.LoadEnv(), "part1", core.ImageRef{
			Source: "filelist", Root: filelistPath, Path: rel, Platform: "win32",
		})
		if rerr != nil {
			t.Fatalf("ResolveImageFile(%s): %v", rel, rerr)
		}
		raw, rerr := f.Read()
		if rerr != nil {
			t.Fatalf("Read(%s): %v", rel, rerr)
		}
		return raw
	}
	if got := readEntry("gui/resident/title0.win32.xgr"); !bytes.Equal(got, candTable) {
		t.Fatal("entrada title0.win32.xgr não recebeu a tabela do par")
	}
	if got := readEntry("gui/resident/title0.win32.imgb"); !bytes.Equal(got, candPayload) {
		t.Fatal("entrada title0.win32.imgb não recebeu o payload do par")
	}
	if got := readEntry("gui/resident/title0_us.win32.xgr"); !bytes.Equal(got, stub) {
		t.Fatal("placeholder title0_us.win32.xgr não deveria ser alterado")
	}

	// Os dois arquivos foram para mods/ (não para os nomes do placeholder).
	if _, serr := os.Stat(filepath.Join(modsRoot, "steam", "part1_u", "gui", "resident", "title0.win32.xgr")); serr != nil {
		t.Fatalf("tabela não gravada em mods: %v", serr)
	}
	if _, serr := os.Stat(filepath.Join(modsRoot, "steam", "part1_u", "gui", "resident", "title0.win32.imgb")); serr != nil {
		t.Fatalf("payload não gravado em mods: %v", serr)
	}
}

// TestPreviewImportImageNodeBinaryRejectsMissingIndexEntries recusa o par
// cujas entradas homônimas não existem no índice da pasta do nó (o InsertBlobs
// só reaponta entradas existentes; a mensagem nomeia a entrada que falta).
func TestPreviewImportImageNodeBinaryRejectsMissingIndexEntries(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)
	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	filelistPath := filepath.Join(sysDir, "filelistu.win32.bin")
	binPath := filepath.Join(sysDir, "white_imgu.win32.bin")

	// Índice: SÓ a tabela title0.win32.xgr (sem a entrada do payload .imgb).
	targetTable := pairWPD(t, pairGTEXSection(imgbcore.GTEXFormatDXT1, 64, 32, 48))
	bin := make([]byte, 4096)
	copy(bin, targetTable)
	if err := os.WriteFile(binPath, bin, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filelistPath, testFilelistData(t,
		testEntry("gui/resident/title0.win32.xgr", 0, uint32(len(targetTable)))), 0o644); err != nil {
		t.Fatal(err)
	}
	filelist.InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	nodeRef := core.EncodeImageRef(core.ImageRef{
		Source:   "filelist",
		Root:     filelistPath,
		Path:     "gui/resident/title0_us.win32.xgr",
		Payload:  "gui/resident/title0_us.win32.imgb",
		Platform: "win32",
	})

	pickDir := servicetest.TempDir(t)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title0.win32.xgr"), targetTable)
	servicetest.WriteFile(t, filepath.Join(pickDir, "title0.win32.imgb"), bytes.Repeat([]byte{'B'}, 48))
	servicetest.WriteFile(t, filepath.Join(pickDir, "other.win32.xgr"), targetTable)
	servicetest.WriteFile(t, filepath.Join(pickDir, "other.win32.imgb"), bytes.Repeat([]byte{'B'}, 48))

	svc := ImageService{}
	opts := dto.ImageImportOptions{WriteMods: true, InsertFilelist: true}

	t.Run("falta a entrada do payload no índice", func(t *testing.T) {
		summary, err := svc.PreviewImportImageNodeBinary("part1", nodeRef,
			filepath.Join(pickDir, "title0.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal("par sem a entrada do payload no índice deveria ser incompatível")
		}
		if len(summary.Errors) == 0 ||
			!strings.Contains(summary.Errors[0], "gui/resident/title0.win32.imgb") ||
			!strings.Contains(summary.Errors[0], "não existe no filelist") {
			t.Fatalf("erro deveria nomear a entrada do payload ausente, veio %+v", summary.Errors)
		}
	})

	t.Run("falta a entrada da tabela no índice", func(t *testing.T) {
		summary, err := svc.PreviewImportImageNodeBinary("part1", nodeRef,
			filepath.Join(pickDir, "other.win32.xgr"), opts)
		if err != nil {
			t.Fatalf("PreviewImportImageNodeBinary: %v", err)
		}
		if summary.Compatible {
			t.Fatal("par sem a entrada da tabela no índice deveria ser incompatível")
		}
		if len(summary.Errors) == 0 ||
			!strings.Contains(summary.Errors[0], "gui/resident/other.win32.xgr") ||
			!strings.Contains(summary.Errors[0], "não existe no filelist") {
			t.Fatalf("erro deveria nomear a entrada da tabela ausente, veio %+v", summary.Errors)
		}
	})
}
