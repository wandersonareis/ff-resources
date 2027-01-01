package services

// Testes do export multi do FFX: escopo por versão×plataforma, merge com
// common, ContentOnly (order diferente), divergência de hash, combinação
// inexistente e escopos incompatíveis. Tudo em raiz temporária; nenhum mod
// real é tocado.

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

// writeProbePSARCFile grava um PSARC mínimo com header válido (ProbeFile não
// lê TOC/dados): serve para a checagem de disponibilidade de containers.
func writeProbePSARCFile(t *testing.T, path string) {
	t.Helper()
	hdr := make([]byte, psarc.HeaderSize)
	copy(hdr[0:4], psarc.Magic)
	binary.BigEndian.PutUint16(hdr[4:6], 1)
	binary.BigEndian.PutUint16(hdr[6:8], 4)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], uint32(psarc.HeaderSize+psarc.EntrySize))
	binary.BigEndian.PutUint32(hdr[16:20], psarc.EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], 1)
	binary.BigEndian.PutUint32(hdr[24:28], psarc.DefaultBlockSize)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, hdr, 0o644); err != nil {
		t.Fatal(err)
	}
}

// setupMultiExport monta um Env com exports/ e as árvores das plataformas
// apontando para um diretório temporário.
func setupMultiExport(t *testing.T) (*common.Env, string) {
	t.Helper()
	tmp := tempdir.TempDir(t)
	for _, name := range []string{"exports", "tree_steam", "tree_ps3"} {
		if err := os.MkdirAll(filepath.Join(tmp, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := common.NewEnv(common.EnvConfig{
		Root:        filepath.Join(tmp, "tree_steam"),
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX,
		ModsEnabled: true,
		ModsRoot:    filepath.Join(tmp, "mods"),
		ExportsRoot: filepath.Join(tmp, "exports"),
		PlatformLocations: map[string]string{
			common.PlatformSteam.String(): filepath.Join(tmp, "tree_steam"),
			common.PlatformPS3.String():   filepath.Join(tmp, "tree_ps3"),
		},
	})
	return env, tmp
}

// writeTreeEvent grava um binário de evento na árvore de UMA plataforma.
func writeTreeEvent(t *testing.T, root string, platform common.Platform, version common.GameVersion, id string, texts []string) {
	t.Helper()
	if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
		t.Fatalf("preparar charsets de %s: %v", version, err)
	}
	localEnv := common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    platform,
		Version:     version,
		ModsEnabled: true,
	})
	writeEventBinary(t, localEnv, version, false, id, texts)
}

// readMultiArtifact relê um artefato v4 do export multi.
func readMultiArtifact(t *testing.T, path string) dto.Collection {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := jsonfmt.JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("reler %s: %v", filepath.Base(path), err)
	}
	return c
}

// artifactPlatform devolve o metadata.platform do primeiro registro (o DTO
// não carrega esse campo: é informativo no documento v4).
func artifactPlatform(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]struct {
		Metadata struct {
			Platform string `json:"platform"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, entry := range doc {
		return entry.Metadata.Platform
	}
	return ""
}

// artifactPlatforms conta as plataformas das chaves gtk1 do artefato.
func artifactPlatforms(t *testing.T, path string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, entry := range readMultiArtifact(t, path) {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				t.Fatalf("chave não gtk1 em %s: %v", filepath.Base(path), err)
			}
			out[k.Platform]++
		}
	}
	return out
}

// O USRDIR do PS3 tem ffx_ps2/.../ffx_encoding (só tabelas de encoding): não é
// árvore de texto extraída — o texto real está nos .psarc e precisa ser
// materializado pelo multi-escopo.
func TestIsGameTreeDirNaoContaEncodingDoPS3(t *testing.T) {
	stub := t.TempDir()
	enc := filepath.Join(stub, "ffx_ps2", "ffx", "master", "jppc", "ffx_encoding")
	if err := os.MkdirAll(enc, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(enc, "ffxsjistbl_us.bin"), []byte("enc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(stub, "ffx_ps2", "ffx2", "master", "jppc", "ffx2_encoding"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stub, "ffx_ps2", "ffx2", "master", "jppc", "ffx2_encoding", "ffx2sjistbl_us.bin"), []byte("enc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if isGameTreeDir(stub) {
		t.Fatal("USRDIR do PS3 com só encoding não pode ser árvore extraída")
	}

	tree := t.TempDir()
	loc := filepath.Join(tree, "ffx_ps2", "ffx2", "master", "new_uspc")
	if err := os.MkdirAll(loc, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(loc, "btlend_txt.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isGameTreeDir(tree) {
		t.Fatal("árvore com raiz de localização e arquivo deve contar como extraída")
	}
}

// TestMultiExportPlatformAvailability cobre a consulta leve que a janela
// multi usa para desativar chips: árvore extraída (ffx_ps2/), container/dump
// apontado (PSARC/partes) e pasta vazia/inexistente/sem configuração.
func TestMultiExportPlatformAvailability(t *testing.T) {
	env, tmp := setupMultiExport(t)
	// Steam: árvore extraída local (raiz de localização com arquivo; marcador
	// vazio não conta como fonte utilizável).
	steamLoc := filepath.Join(tmp, "tree_steam", "ffx_ps2", "ffx", "master", "new_uspc")
	if err := os.MkdirAll(steamLoc, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(steamLoc, "marker.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// PS3: container PSARC solto na pasta configurada (header real).
	writeProbePSARCFile(t, filepath.Join(tmp, "tree_ps3", "FFX_Data.psarc"))
	// PS4: dump com partes PSARC.
	ps4Dir := filepath.Join(tmp, "tree_ps4")
	writeProbePSARCFile(t, filepath.Join(ps4Dir, "FFX_Data_P1.psarc"))
	cfg := env.Config()
	if cfg.PlatformLocations == nil {
		cfg.PlatformLocations = map[string]string{}
	}
	cfg.PlatformLocations[common.PlatformPS4.String()] = ps4Dir
	env = common.NewEnv(cfg)

	svc := NewMetadataServiceForEnv(env, nil)
	got := svc.MultiExportPlatformAvailability()
	if len(got) != 4 {
		t.Fatalf("status = %+v, quer as 4 plataformas configuráveis", got)
	}
	want := map[string]struct {
		available bool
		hasReason bool
	}{
		"steam": {true, false},
		"ps3":   {true, false},
		"ps4":   {true, false},
		"nsw":   {false, true}, // GameExeLocation/NSW vazios = não configurada
	}
	for _, st := range got {
		exp, ok := want[st.Platform]
		if !ok {
			t.Fatalf("plataforma inesperada %q", st.Platform)
		}
		if st.Available != exp.available || (st.Reason != "") != exp.hasReason {
			t.Errorf("status %q = %+v, quer available=%v reason?=%v", st.Platform, st, exp.available, exp.hasReason)
		}
	}

	// Sem árvore (pasta vazia) Steam fica indisponível; pasta inexistente no PS3 idem.
	emptyDir := filepath.Join(tmp, "empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg2 := env.Config()
	cfg2.PlatformLocations[common.PlatformSteam.String()] = emptyDir
	cfg2.PlatformLocations[common.PlatformPS3.String()] = filepath.Join(tmp, "nao-existe")
	cfg2.PlatformLocations[common.PlatformPS4.String()] = emptyDir
	svc = NewMetadataServiceForEnv(common.NewEnv(cfg2), nil)
	got = svc.MultiExportPlatformAvailability()
	for _, st := range got {
		if st.Available || st.Reason == "" {
			t.Errorf("status %q sem fonte = %+v, quer indisponível com motivo", st.Platform, st)
		}
	}
	if !strings.Contains(got[0].Reason, "sem jogo ou dados válidos") ||
		!strings.Contains(got[0].Reason, "executável do jogo") {
		t.Errorf("motivo Steam = %q, quer falta de dados e executável", got[0].Reason)
	}
	if !strings.Contains(got[1].Reason, "fonte inexistente") {
		t.Errorf("motivo PS3 = %q, quer fonte inexistente", got[1].Reason)
	}
}

// App limpo com Steam detectada: data/steam vazia, mas a pasta do FFX.exe
// configurada tem os VBFs — a plataforma fica disponível, o menu abre e o
// export materializa o container do jogo.
func TestMultiScopeAvailabilitySteamGameFolder(t *testing.T) {
	tmp := tempdir.TempDir(t)
	dataDir := filepath.Join(tmp, "data_steam")
	gameDir := filepath.Join(tmp, "game")
	for _, dir := range []string{dataDir, gameDir, filepath.Join(tmp, "mods"), filepath.Join(tmp, "exports")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(gameDir, "FFX.exe")
	if err := os.WriteFile(exe, []byte("exe"), 0o644); err != nil {
		t.Fatal(err)
	}
	seed := filepath.Join(tmp, "seed")
	if err := os.MkdirAll(seed, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTreeEvent(t, seed, common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})
	rel, err := event.EventRelPath("azit0000")
	if err != nil {
		t.Fatal(err)
	}
	locRoot := common.GetLocalizationRootForVersion(common.GameVersionFFX, common.DefaultLocalization)
	data, err := os.ReadFile(filepath.Join(seed, locRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	vbfRel := filepath.ToSlash(filepath.Join(locRoot, filepath.FromSlash(rel)))
	if err := os.WriteFile(filepath.Join(gameDir, "FFX_Data.vbf"), buildTestVBF(t, map[string][]byte{vbfRel: data}), 0o644); err != nil {
		t.Fatal(err)
	}

	env := common.NewEnv(common.EnvConfig{
		Platform:        common.PlatformSteam,
		Version:         common.GameVersionFFX,
		ModsEnabled:     true,
		ModsRoot:        filepath.Join(tmp, "mods"),
		ExportsRoot:     filepath.Join(tmp, "exports"),
		GameExeLocation: exe,
		PlatformLocations: map[string]string{
			common.PlatformSteam.String(): dataDir,
			common.PlatformPS3.String():   "",
			common.PlatformPS4.String():   "",
			common.PlatformNSW.String():   "",
		},
	})
	svc := NewMetadataServiceForEnv(env, nil)
	if status := svc.MultiScopeAvailability(); !status.Available || status.Reason != "" {
		t.Fatalf("MultiScopeAvailability Steam detectada = %+v, quer disponível", status)
	}
	availability := svc.MultiExportPlatformAvailability()
	for _, st := range availability {
		switch st.Platform {
		case "steam":
			if !st.Available {
				t.Fatalf("Steam detectada via exe deveria estar disponível: %+v", st)
			}
		case "ps3", "ps4", "nsw":
			if st.Available || st.Reason == "" {
				t.Fatalf("%s sem fonte deveria ficar indisponível com motivo: %+v", st.Platform, st)
			}
		}
	}

	res, err := svc.ExportMultiText(MultiExportRequest{Versions: []string{"ffx"}, Platforms: []string{"steam"}})
	if err != nil {
		t.Fatalf("ExportMultiText Steam pela pasta do jogo: %v", err)
	}
	if len(res.Files) == 0 || res.Rows == 0 {
		t.Fatalf("export Steam pela pasta do jogo não gerou linhas: %+v", res)
	}
}

// Container corrompido: disponibilidade e export reportam erro de leitura com
// o nome do arquivo, nunca um genérico "0 textos".
func TestExportMultiContainerReadErrorIsSpecific(t *testing.T) {
	tmp := tempdir.TempDir(t)
	badDir := filepath.Join(tmp, "bad_steam")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "FFX_Data.vbf"), []byte("nao-e-vbf"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := common.NewEnv(common.EnvConfig{
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX,
		ModsEnabled: true,
		ModsRoot:    filepath.Join(tmp, "mods"),
		ExportsRoot: filepath.Join(tmp, "exports"),
		PlatformLocations: map[string]string{
			common.PlatformSteam.String(): badDir,
		},
	})
	svc := NewMetadataServiceForEnv(env, nil)
	availability := svc.MultiExportPlatformAvailability()
	for _, st := range availability {
		if st.Platform != "steam" {
			continue
		}
		if st.Available {
			t.Fatalf("container corrompido não pode ficar disponível: %+v", st)
		}
		for _, want := range []string{"erro lendo container", "FFX_Data.vbf"} {
			if !strings.Contains(st.Reason, want) {
				t.Fatalf("motivo Steam = %q, quer %q", st.Reason, want)
			}
		}
	}
	if status := svc.MultiScopeAvailability(); status.Available || !strings.Contains(status.Reason, "FFX_Data.vbf") {
		t.Fatalf("MultiScopeAvailability = %+v, quer indisponível com motivo do container", status)
	}

	_, err := svc.ExportMultiText(MultiExportRequest{Versions: []string{"ffx"}, Platforms: []string{"steam"}})
	if err == nil {
		t.Fatal("export de container corrompido deveria falhar")
	}
	for _, want := range []string{"erro lendo container", "FFX_Data.vbf"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("erro do export = %q, quer %q", err, want)
		}
	}
}

// Um artefato por kind com as plataformas selecionadas SEMPRE fundidas e o
// dedupe de plataforma aplicado: comuns viram common; específicas mantêm a
// plataforma real; metadata.platform é multi; nome do app com versão +
// plataformas selecionadas (sem "multi").
func TestExportMultiPlatformsMergedReal(t *testing.T) {
	env, tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello", "World"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "azit0000", []string{"Hello", "World", "Só PS3"})

	res, err := NewMetadataServiceForEnv(env, nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1 artefato (kind events)", res.Files)
	}
	base := filepath.Base(res.Files[0])
	if !strings.HasPrefix(base, "events_all_localizations_") || !strings.Contains(base, "_ffx_steam-ps3.") || strings.Contains(base, "_multi.") {
		t.Fatalf("nome do artefato = %s, quer base events + _ffx_steam-ps3, sem multi", base)
	}
	if res.Common == 0 {
		t.Fatalf("nenhuma linha common: %+v", res)
	}
	if res.Specific == 0 {
		t.Fatalf("nenhuma linha específica (Só PS3): %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] == 0 {
		t.Fatalf("sem platform common: %v", seen)
	}
	if seen["ps3"] == 0 {
		t.Fatalf("a linha exclusiva do ps3 perdeu a plataforma: %v", seen)
	}
	if got := artifactPlatform(t, res.Files[0]); got != "multi" {
		t.Fatalf("metadata.platform = %q, quer multi", got)
	}
}

// Order/arquivo diferente com o mesmo texto: NÃO vira common; conta
// ContentOnly (conteúdo compartilhado, identidade diferente).
func TestExportMultiContentOnly(t *testing.T) {
	env, tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "zaa001", []string{"Hello"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "zbb001", []string{"Hello"})

	res, err := NewMetadataServiceForEnv(env, nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Common != 0 {
		t.Fatalf("identidade diferente não pode virar common: %+v", res)
	}
	if res.ContentOnly == 0 {
		t.Fatalf("esperado ContentOnly: %+v", res)
	}
	if res.Divergences != 0 {
		t.Fatalf("mesmo texto não é divergência: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] != 0 || seen["steam"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("plataformas = %v, quer as reais sem common", seen)
	}
}

// Hash divergente na mesma identidade: divergência, linhas separadas.
func TestExportMultiDivergence(t *testing.T) {
	env, tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})
	writeTreeEvent(t, filepath.Join(tmp, "tree_ps3"), common.PlatformPS3, common.GameVersionFFX, "azit0000", []string{"Ola"})

	res, err := NewMetadataServiceForEnv(env, nil).ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps3"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Divergences == 0 || res.Common != 0 {
		t.Fatalf("esperado divergência sem common: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["steam"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("as duas plataformas deveriam ficar: %v", seen)
	}
}

// Plataforma sem árvore: pulo reportado, sem erro fatal quando outra existe.
func TestExportMultiMissingScope(t *testing.T) {
	env, tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})

	svc := NewMetadataServiceForEnv(env, nil)
	res, err := svc.ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"steam", "ps4"},
	})
	if err != nil {
		t.Fatalf("ps4 ausente não pode ser erro fatal com steam válido: %v", err)
	}
	if res.Skipped != 1 {
		t.Fatalf("skipped = %d, quer 1: %+v", res.Skipped, res.Scopes)
	}
	found := false
	for _, sc := range res.Scopes {
		if sc.Platform == "ps4" && sc.Skipped == 1 && sc.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ps4 deveria estar reportado como pulado: %+v", res.Scopes)
	}

	// Sem nenhuma combinação válida: erro.
	if _, err := svc.ExportMultiText(MultiExportRequest{
		Versions: []string{"ffx"}, Platforms: []string{"ps4"},
	}); err == nil {
		t.Fatal("nenhuma combinação válida deveria ser erro")
	}
}

// Dedupe de conteúdo controlável: marcado (default) colapsa o texto repetido
// em "$hash" no .strings; desmarcado (DisableDedupe) grava os dois literais.
func TestExportMultiContentDedupeToggle(t *testing.T) {
	env, tmp := setupMultiExport(t)
	const phrase = "A long repeated sentence for dedup testing"
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX,
		"azit0000", []string{phrase, phrase})

	svc := NewMetadataServiceForEnv(env, nil)
	run := func(disable bool) string {
		t.Helper()
		res, err := svc.ExportMultiText(MultiExportRequest{
			Versions:      []string{"ffx"},
			Platforms:     []string{"steam"},
			DisableDedupe: disable,
			Format:        "strings",
		})
		if err != nil {
			t.Fatalf("ExportMultiText (disable=%v): %v", disable, err)
		}
		if len(res.Files) != 1 {
			t.Fatalf("arquivos = %v, quer 1", res.Files)
		}
		raw, rerr := os.ReadFile(res.Files[0])
		if rerr != nil {
			t.Fatal(rerr)
		}
		return string(raw)
	}

	enabled := run(false)
	disabled := run(true)
	if got := strings.Count(enabled, phrase); got != 1 {
		t.Fatalf("dedupe ligado: texto literal aparece %d vez(es), quer 1\n%s", got, enabled)
	}
	if got := strings.Count(disabled, phrase); got != 2 {
		t.Fatalf("dedupe desligado: texto literal aparece %d vez(es), quer 2\n%s", got, disabled)
	}
}

// Todas as versões × todas as plataformas: um artefato por kind com tudo no
// conteúdo (versão/plataforma distintas na chave gtk1) e no nome (versões e
// plataformas selecionadas, sem o token "multi").
func TestExportMultiAllVersionsPlatforms(t *testing.T) {
	env, tmp := setupMultiExport(t)
	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		for _, platform := range []common.Platform{common.PlatformSteam, common.PlatformPS3} {
			root := filepath.Join(tmp, "tree_"+platform.String())
			writeTreeEvent(t, root, platform, version, "azit0000", []string{"Hello"})
		}
	}

	res, err := NewMetadataServiceForEnv(env, nil).ExportMultiText(MultiExportRequest{
		Versions:  []string{"ffx", "ffx2"},
		Platforms: []string{"steam", "ps3"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1", res.Files)
	}
	base := filepath.Base(res.Files[0])
	if !strings.HasPrefix(base, "events_all_localizations_") ||
		!strings.Contains(base, "_ffx_ffx2_steam-ps3.") || strings.Contains(base, "_multi.") {
		t.Fatalf("nome do artefato = %s, quer base events + versões/plataformas selecionadas, sem multi", base)
	}
	if res.Common != 2 {
		t.Fatalf("common = %d, quer 2 (uma por versão): %+v", res.Common, res)
	}
	versions := map[string]int{}
	for _, entry := range readMultiArtifact(t, res.Files[0]) {
		for _, row := range entry.Rows {
			k, kerr := textkey.Parse(strings.TrimSpace(row.Key))
			if kerr != nil {
				t.Fatalf("chave não gtk1: %v", kerr)
			}
			versions[k.Version]++
		}
	}
	if versions["ffx"] != 1 || versions["ffx2"] != 1 {
		t.Fatalf("versões no artefato = %v, quer ffx/ffx2", versions)
	}
	// Ordem plataforma-major: todas as versões de uma plataforma antes de
	// passar para a próxima.
	wantScopes := []string{"ffx/steam", "ffx2/steam", "ffx/ps3", "ffx2/ps3"}
	if len(res.Scopes) != len(wantScopes) {
		t.Fatalf("scopes = %+v, quer %d", res.Scopes, len(wantScopes))
	}
	for i, want := range wantScopes {
		got := res.Scopes[i].Version + "/" + res.Scopes[i].Platform
		if got != want {
			t.Fatalf("scope[%d] = %s, quer %s (ordem plataforma-major)", i, got, want)
		}
	}
}

// discoverMultiEventIDs descobre os ids só com ReadDir, sem carregar o store
// global de events (o export multi lê cada event direto da fonte).
func TestDiscoverMultiEventIDsWithoutStoreLoad(t *testing.T) {
	_, tmp := setupMultiExport(t)
	root := filepath.Join(tmp, "tree_steam")
	writeTreeEvent(t, root, common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})

	scanEnv := common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX,
		ModsEnabled: true,
	})
	ids, err := discoverMultiEventIDs(scanEnv, common.GameVersionFFX)
	if err != nil {
		t.Fatalf("discoverMultiEventIDs: %v", err)
	}
	if len(ids) != 1 || ids[0] != "azit0000" {
		t.Fatalf("ids = %v, quer [azit0000]", ids)
	}
	if got := event.GetAllEventIDs(scanEnv, common.GameVersionFFX); len(got) != 0 {
		t.Fatalf("descoberta não pode carregar o store global: %v", got)
	}
}

// Macro: a Metadata.Key é compartilhada pelos chunks (o ID chunk_NN é a
// identidade). O dedupe precisa separar as entries por chunk e preservar a
// Metadata canônica (Key sem o sufixo e ID = chunk_NN), sem divergência.
func TestDedupeMergedCollectionPreservesMacroChunkMetadata(t *testing.T) {
	platforms := []common.Platform{common.PlatformSteam, common.PlatformPS3}
	metaByPath := map[string]dto.Metadata{}
	merged := dto.Collection{}
	for _, chunk := range []int{0, 1} {
		meta := dto.Metadata{Key: "ffx/menu/macrodic.dcp", ID: dto.MacroChunkID(chunk)}
		metaByPath[common.TextRowKeyPath(meta)] = meta
		for _, platform := range platforms {
			rowEnv := newSvcTestEnv("", platform, common.GameVersionFFX, true)
			row := dto.TextRow{
				Index:  0,
				Name:   "name",
				Source: "Same",
				Target: "Mesmo",
				Text:   map[string]string{"us": "Same", "br": "Mesmo"},
			}
			key, err := rowEnv.TextRowKeyOf(common.GameVersionFFX, dto.FileEntry{Metadata: meta}, row, common.DefaultLocalization)
			if err != nil {
				t.Fatalf("chunk_%02d/%s: TextRowKeyOf: %v", chunk, platform, err)
			}
			row.Key = key.String()
			ek := platform.String() + "|ffx|" + meta.ID
			entry := merged[ek]
			entry.Metadata = meta
			entry.Rows = append(entry.Rows, row)
			merged[ek] = entry
		}
	}

	out, stats, _, _, err := dedupeMergedCollection(merged, platforms, metaByPath, true, nil)
	if err != nil {
		t.Fatalf("dedupeMergedCollection: %v", err)
	}
	if stats.Divergences != 0 {
		t.Fatalf("divergências = %d, quer 0 (chunks distintos não colidem)", stats.Divergences)
	}
	if stats.Common != 2 {
		t.Fatalf("common = %d, quer 2 (uma por chunk)", stats.Common)
	}
	if len(out) != 2 {
		t.Fatalf("entries = %d, quer 2 (uma por chunk): %v", len(out), out)
	}
	ids := map[string]bool{}
	for _, entry := range out {
		if entry.Metadata.Key != "ffx/menu/macrodic.dcp" {
			t.Fatalf("Metadata.Key = %q, quer a key canônica sem #chunk", entry.Metadata.Key)
		}
		ids[entry.Metadata.ID] = true
	}
	if !ids["chunk_00"] || !ids["chunk_01"] {
		t.Fatalf("IDs de chunk perdidos: %v", ids)
	}
}

// O export multi grava o log da ação em um .log próprio (separado do log do
// app): modo normal só com o resumo; VERBOSE_MODE=1 com os detalhes completos.
func TestExportMultiWritesActionLogFile(t *testing.T) {
	env, tmp := setupMultiExport(t)
	writeTreeEvent(t, filepath.Join(tmp, "tree_steam"), common.PlatformSteam, common.GameVersionFFX, "azit0000", []string{"Hello"})
	logDir := tempdir.TempDir(t)
	loggingService.ResetForTest(logDir)
	t.Cleanup(func() { loggingService.ResetForTest(tempdir.TempDir(t)) })

	svc := NewMetadataServiceForEnv(env, nil)
	export := func() {
		t.Helper()
		if _, err := svc.ExportMultiText(MultiExportRequest{Versions: []string{"ffx"}, Platforms: []string{"steam"}}); err != nil {
			t.Fatalf("ExportMultiText: %v", err)
		}
	}
	actionLogs := func() []string {
		t.Helper()
		entries, err := os.ReadDir(logDir)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, "ffx-export-multi-") && strings.HasSuffix(name, ".log") {
				out = append(out, filepath.Join(logDir, name))
			}
		}
		return out
	}
	linesOf := func(path string) []string {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.TrimSpace(line) != "" {
				lines = append(lines, line)
			}
		}
		return lines
	}

	t.Setenv("VERBOSE_MODE", "0")
	export()
	logs := actionLogs()
	if len(logs) != 1 {
		t.Fatalf("logs de ação = %v, quer 1", logs)
	}
	normal := linesOf(logs[0])
	if len(normal) != 1 {
		t.Fatalf("modo normal deveria ter 1 linha (resumo), achei %d:\n%s", len(normal), strings.Join(normal, "\n"))
	}
	if !strings.Contains(normal[0], `"event":"action.summary"`) ||
		!strings.Contains(normal[0], `"action":"export-multi"`) {
		t.Fatalf("resumo do export multi ausente: %s", normal[0])
	}
	if !strings.Contains(normal[0], `"timings":{`) ||
		!strings.Contains(normal[0], `"prepare_total_ms":`) ||
		!strings.Contains(normal[0], `"read_wait_ms":`) {
		t.Fatalf("resumo do export multi sem bloco timings: %s", normal[0])
	}
	if strings.Contains(normal[0], `"event":"action.details"`) || strings.Contains(normal[0], "events_all_localizations") {
		t.Fatalf("detalhes não podem entrar no modo normal: %s", normal[0])
	}

	t.Setenv("VERBOSE_MODE", "1")
	export()
	logs = actionLogs()
	if len(logs) != 2 {
		t.Fatalf("logs de ação após verbose = %v, quer 2 arquivos separados", logs)
	}
	foundDetails := false
	for _, path := range logs {
		lines := linesOf(path)
		if len(lines) < 2 {
			continue
		}
		if strings.Contains(lines[1], `"event":"action.details"`) &&
			strings.Contains(lines[1], "events_all_localizations") {
			foundDetails = true
		}
	}
	if !foundDetails {
		t.Fatalf("log verbose sem os detalhes completos: %v", logs)
	}
}
