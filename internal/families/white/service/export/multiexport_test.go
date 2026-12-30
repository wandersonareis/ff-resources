package export

// Testes do export multi: um artefato por kind com todas as versões ×
// plataformas × idiomas de áudio selecionados, dedupe de plataforma (common/
// specific), ContentOnly (order diferente), divergência de hash, combinação
// inexistente e nomes com versões/plataformas reais (sem "multi"). Tudo em
// raiz temporária; nenhum mod real é tocado.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/servicetest"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

func setupMultiExport(t *testing.T) string {
	t.Helper()
	root := servicetest.TempDir(t)
	cfg := filepath.Join(root, "ff13.config.json")
	if err := os.WriteFile(cfg, []byte(
		`{"platform":"win32","defaultLanguage":"us","targetLanguage":"br","layoutVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FF_RESOURCES_CONFIG", cfg)
	t.Setenv("FF_RESOURCES_DATA", filepath.Join(root, "data"))
	t.Setenv("FF_RESOURCES_MODS", filepath.Join(root, "mods"))
	t.Setenv("FF_RESOURCES_GAME_ROOT", "")
	return root
}

func writeMultiUnit(t *testing.T, root, platform, part, unitID string, ids, texts []string) {
	t.Helper()
	sub := common.DataSubdir(common.ParsePlatform(platform))
	servicetest.WriteFile(t, filepath.Join(root, "data", sub, part, unitID+"_us.ztr"),
		testZtrBlob(t, ids, texts))
}

func readMultiArtifact(t *testing.T, path string) dto.Collection {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	c, err := f.Unmarshal(raw)
	if err != nil {
		t.Fatalf("reler %s: %v", filepath.Base(path), err)
	}
	return c
}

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

func artifactPlatforms(t *testing.T, path string) map[string]int {
	t.Helper()
	c := readMultiArtifact(t, path)
	out := map[string]int{}
	for _, entry := range c {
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

func artifactParts(t *testing.T, path string) map[string]int {
	t.Helper()
	c := readMultiArtifact(t, path)
	out := map[string]int{}
	for _, entry := range c {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				t.Fatalf("chave não gtk1 em %s: %v", filepath.Base(path), err)
			}
			out[k.Part]++
		}
	}
	return out
}

func artifactVariants(t *testing.T, path string) map[string]int {
	t.Helper()
	c := readMultiArtifact(t, path)
	out := map[string]int{}
	for _, entry := range c {
		for _, row := range entry.Rows {
			k, err := textkey.Parse(strings.TrimSpace(row.Key))
			if err != nil {
				t.Fatalf("chave não gtk1 em %s: %v", filepath.Base(path), err)
			}
			out[k.Variant]++
		}
	}
	return out
}

// TestMultiExportPlatformAvailability cobre a consulta leve que a janela
// multi usa para desativar chips: dados em data/<plataforma>/partN tornam a
// plataforma disponível; plataforma sem dados/instalação fica indisponível.
func TestMultiExportPlatformAvailability(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1"}, []string{"Hello"})

	svc := ExportService{}
	got := svc.MultiExportPlatformAvailability()
	if len(got) != 3 {
		t.Fatalf("status = %+v, quer as 3 plataformas configuráveis", got)
	}
	want := map[string]bool{"steam": true, "ps3": true, "x360": false}
	for _, st := range got {
		exp, ok := want[st.Platform]
		if !ok {
			t.Fatalf("plataforma inesperada %q", st.Platform)
		}
		if st.Available != exp {
			t.Errorf("status %q = %+v, quer available=%v", st.Platform, st, exp)
		}
		if !exp && st.Reason == "" {
			t.Errorf("status %q indisponível sem motivo", st.Platform)
		}
		if exp && st.Reason != "" {
			t.Errorf("status %q disponível com motivo %q", st.Platform, st.Reason)
		}
	}
}

// Menu multi-escopo: app limpo com Steam (data/steam utilizável) mantém os
// itens ativos; trocar para Xbox 360 sem pasta/data desativa com motivo.
func TestMultiScopeAvailabilityActivePlatform(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})

	env := config.LoadEnv()
	var svc ExportService
	svc.SetEnvProvider(func() *common.Env { return env })
	if status := svc.MultiScopeAvailability(); !status.Available || status.Reason != "" {
		t.Fatalf("Steam com data válida = %+v, quer disponível", status)
	}

	x360Env := env.WithPlatform(common.PlatformX360)
	svc.SetEnvProvider(func() *common.Env { return x360Env })
	status := svc.MultiScopeAvailability()
	if status.Available {
		t.Fatal("Xbox 360 sem pasta/data não pode deixar os itens multi ativos")
	}
	reason := status.Reason
	for _, want := range []string{"Xbox 360", "não configurada", "data/x360"} {
		if !strings.Contains(reason, want) {
			t.Fatalf("motivo = %q, quer %q", reason, want)
		}
	}
}

// Pasta configurada mas inválida (filelist ilegível): disponibilidade e export
// reportam a mensagem real da validação, não um genérico "0 itens".
func TestExportMultiInvalidGameRootReportsValidation(t *testing.T) {
	root := setupMultiExport(t)
	badRoot := filepath.Join(root, "bad_x360")
	sys := filepath.Join(badRoot, "weiss_data", "sys")
	servicetest.WriteFile(t, filepath.Join(sys, "filelist2u.x360.bin"), []byte("nao-e-filelist"))
	servicetest.WriteFile(t, filepath.Join(sys, "white_img2u.x360.bin"), make([]byte, 16))
	cfg := map[string]any{
		"platform":        "x360",
		"defaultLanguage": "us",
		"targetLanguage":  "br",
		"layoutVersion":   2,
		"roots":           map[string]string{"part3|x360": badRoot},
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ff13.config.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	var svc ExportService
	got := svc.MultiExportPlatformAvailability()
	for _, st := range got {
		if st.Platform != "x360" {
			continue
		}
		if st.Available {
			t.Fatalf("pasta inválida não pode ficar disponível: %+v", st)
		}
		for _, want := range []string{"instalação de Xbox 360", "filelist principal inválido"} {
			if !strings.Contains(st.Reason, want) {
				t.Fatalf("motivo = %q, quer %q", st.Reason, want)
			}
		}
	}
	if status := svc.MultiScopeAvailability(); status.Available || !strings.Contains(status.Reason, "filelist principal inválido") {
		t.Fatalf("MultiScopeAvailability = %+v, quer indisponível com erro de filelist", status)
	}

	_, err = svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part3"}, Platforms: []string{"x360"}, AudioLangs: []string{"en"},
	})
	if err == nil {
		t.Fatal("export com pasta inválida deveria falhar")
	}
	for _, want := range []string{"Xbox 360", "part3", "filelist principal inválido"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("erro do export = %q, quer %q", err, want)
		}
	}
}

// Unidade de texto corrompida em data/: o erro aponta a leitura da unidade
// (ZTR) em vez de sumir e virar "unidades sem linhas de texto".
func TestExportMultiCorruptDataUnitReportsReadError(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		[]byte("nao-e-ztr"))

	svc := ExportService{}
	_, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32"}, AudioLangs: []string{"en"},
	})
	if err == nil {
		t.Fatal("export com ZTR corrompido deveria falhar")
	}
	for _, want := range []string{"erro lendo unidades de texto", unitID} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("erro do export = %q, quer %q", err, want)
		}
	}
}

// Um artefato por kind com as plataformas selecionadas fundidas e o dedupe de
// plataforma sempre aplicado: comuns viram common; exclusivas mantêm a
// plataforma real; nome traz versão/plataformas reais e o base do kind.
func TestExportMultiPlatformsMerged(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2", "id4"}, []string{"Hello", "World", "Só Steam"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1", "id2", "id3"}, []string{"Hello", "World", "Só PS3"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1 artefato (kind resident)", res.Files)
	}
	base := filepath.Base(res.Files[0])
	if !strings.HasPrefix(base, "resident_all_localizations_") || !strings.Contains(base, "_part1_en_steam-ps3.") || strings.Contains(base, "_multi.") {
		t.Fatalf("nome do artefato = %s, quer base resident + _part1_en_steam-ps3, sem multi", base)
	}
	if got := artifactPlatform(t, res.Files[0]); got != "multi" {
		t.Fatalf("metadata.platform = %q, quer multi", got)
	}
	if res.Common != 2 || res.Specific != 2 {
		t.Fatalf("common=%d specific=%d, quer 2/2: %+v", res.Common, res.Specific, res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] != 2 || seen["steam"] != 1 || seen["ps3"] != 1 {
		t.Fatalf("plataformas = %v, quer common=2 steam=1 ps3=1", seen)
	}
}

// Inglês/Japonês são semânticos: a sigla real é resolvida por part
// (part1 u/c, part3 steam a/v) e o nome usa en/ja, nunca a sigla.
func TestExportMultiAudioLanguages(t *testing.T) {
	root := setupMultiExport(t)
	const part1Unit = "txtres/resident/book/txtres"
	const part3Unit = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", part1Unit, []string{"id1"}, []string{"Hello"})
	writeMultiUnit(t, root, "win32", "part3", part3Unit, []string{"id1"}, []string{"Hello"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts:      []string{"part1", "part3"},
		Platforms:  []string{"win32"},
		AudioLangs: []string{"en", "ja"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1", res.Files)
	}
	base := filepath.Base(res.Files[0])
	if !strings.Contains(base, "_part1-part3_en-ja_steam.") {
		t.Fatalf("nome = %s, quer token semântico en-ja", base)
	}
	variants := artifactVariants(t, res.Files[0])
	// part1: u/c; part3 steam: a/v.
	for _, want := range []string{"u", "c", "a", "v"} {
		if variants[want] == 0 {
			t.Fatalf("variantes no artefato = %v, quer %q presente", variants, want)
		}
	}
}

// A sigla de áudio do part3 segue a plataforma: Steam a/v; PS3 e Xbox 360 u.
func TestAudioSiglaPlatforms(t *testing.T) {
	cases := []struct {
		part, platform, lang, want string
	}{
		{"part1", "steam", "en", "u"},
		{"part1", "x360", "ja", "c"},
		{"part2", "x360", "en", "u"},
		{"part3", "steam", "en", "a"},
		{"part3", "steam", "ja", "v"},
		{"part3", "ps3", "en", "u"},
		{"part3", "ps3", "ja", "u"},
		{"part3", "x360", "en", "u"},
		{"part3", "x360", "ja", "u"},
	}
	for _, c := range cases {
		if got := audioSigla(c.part, c.platform, c.lang); got != c.want {
			t.Errorf("audioSigla(%s, %s, %s) = %q, quer %q", c.part, c.platform, c.lang, got, c.want)
		}
	}
}

// Kinds diferentes geram artefatos separados, cada um com toda a seleção.
func TestExportMultiSeparatedByKind(t *testing.T) {
	root := setupMultiExport(t)
	const residentUnit = "txtres/resident/book/txtres"
	const eventUnit = "txtres/event/ev_aaea_010/txtres"
	writeMultiUnit(t, root, "win32", "part1", residentUnit, []string{"id1"}, []string{"Resident"})
	writeMultiUnit(t, root, "win32", "part1", eventUnit, []string{"id1"}, []string{"Event"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32"}, AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 2 {
		t.Fatalf("arquivos = %v, quer 2 (resident e event)", res.Files)
	}
	names := map[string]bool{}
	for _, file := range res.Files {
		names[filepath.Base(file)] = true
	}
	hasResident, hasEvent := false, false
	for name := range names {
		if strings.HasPrefix(name, "resident_all_localizations_") && strings.Contains(name, "_part1_en_steam.") {
			hasResident = true
		}
		if strings.HasPrefix(name, "event_all_localizations_") && strings.Contains(name, "_part1_en_steam.") {
			hasEvent = true
		}
	}
	if !hasResident || !hasEvent {
		t.Fatalf("nomes = %v, quer resident_* e event_*", names)
	}
}

// Comuns viram common; a exclusiva de uma plataforma mantém a plataforma
// real; metadata.platform é multi.
func TestExportMultiMergeCommon(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1", "id2", "id3"}, []string{"Hello", "World", "Só PS3"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1", res.Files)
	}
	if base := filepath.Base(res.Files[0]); !strings.Contains(base, "_part1_en_steam-ps3.") || strings.Contains(base, "_multi.") {
		t.Fatalf("nome do artefato = %s, quer _part1_en_steam-ps3 e sem multi", base)
	}
	if res.Common == 0 {
		t.Fatalf("nenhuma linha common: %+v", res)
	}
	if res.Specific == 0 {
		t.Fatalf("nenhuma linha específica (id3 do ps3): %+v", res)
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

// Order diferente entre plataformas: NÃO vira common; conta ContentOnly.
func TestExportMultiContentOnly(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1", "id2"}, []string{"Hello", "World"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id2", "id1"}, []string{"World", "Hello"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if res.Common != 0 {
		t.Fatalf("order diferente não pode virar common: %+v", res)
	}
	if res.ContentOnly == 0 {
		t.Fatalf("esperado ContentOnly: %+v", res)
	}
	seen := artifactPlatforms(t, res.Files[0])
	if seen["common"] != 0 || seen["steam"] == 0 || seen["ps3"] == 0 {
		t.Fatalf("plataformas = %v, quer as reais sem common", seen)
	}
}

// Hash divergente na mesma identidade: divergência, linhas separadas.
func TestExportMultiDivergence(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})
	writeMultiUnit(t, root, "ps3", "part1", unitID, []string{"id1"}, []string{"Ola"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "ps3"}, AudioLangs: []string{"en"},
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

// Combinação inexistente: pulo reportado, sem erro fatal quando outra existe.
func TestExportMultiMissingScope(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	writeMultiUnit(t, root, "win32", "part1", unitID, []string{"id1"}, []string{"Hello"})

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"win32", "x360"}, AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("x360 ausente não pode ser erro fatal com win32 válido: %v", err)
	}
	if res.Skipped != 1 {
		t.Fatalf("skipped = %d, quer 1: %+v", res.Skipped, res.Scopes)
	}
	found := false
	for _, sc := range res.Scopes {
		if sc.Platform == "x360" && sc.Skipped == 1 && sc.Reason != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("x360 deveria estar reportado como pulado: %+v", res.Scopes)
	}

	// Sem nenhuma combinação válida: erro.
	if _, err := svc.ExportMultiText(MultiExportRequest{
		Parts: []string{"part1"}, Platforms: []string{"x360"}, AudioLangs: []string{"en"},
	}); err == nil {
		t.Fatal("nenhuma combinação válida deveria ser erro")
	}
}

// Dedupe de conteúdo controlável: marcado (default) colapsa o texto repetido
// em "$hash" no .strings; desmarcado (DisableDedupe) grava os dois literais.
func TestExportMultiContentDedupeToggle(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	const phrase = "A long repeated sentence for dedup testing"
	writeMultiUnit(t, root, "win32", "part1", unitID,
		[]string{"id1", "id2"}, []string{phrase, phrase})

	svc := ExportService{}
	run := func(disable bool) string {
		t.Helper()
		res, err := svc.ExportMultiText(MultiExportRequest{
			Parts:         []string{"part1"},
			Platforms:     []string{"win32"},
			AudioLangs:    []string{"en"},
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

// Filtro de idiomas: a seleção (Languages) corta as referências extras no
// artefato; vazio = todos os idiomas da row.
func TestExportMultiLanguagesFilter(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	sub := common.DataSubdir(common.ParsePlatform("win32"))
	ids := []string{"id1"}
	servicetest.WriteFile(t, filepath.Join(root, "data", sub, "part1", unitID+"_us.ztr"),
		testZtrBlob(t, ids, []string{"Hello"}))
	servicetest.WriteFile(t, filepath.Join(root, "data", sub, "part1", unitID+"_fr.ztr"),
		testZtrBlob(t, ids, []string{"Bonjour"}))

	svc := ExportService{}
	run := func(langs []string) string {
		t.Helper()
		res, err := svc.ExportMultiText(MultiExportRequest{
			Parts:      []string{"part1"},
			Platforms:  []string{"win32"},
			AudioLangs: []string{"en"},
			Languages:  langs,
		})
		if err != nil {
			t.Fatalf("ExportMultiText (langs=%v): %v", langs, err)
		}
		raw, rerr := os.ReadFile(res.Files[0])
		if rerr != nil {
			t.Fatal(rerr)
		}
		return string(raw)
	}

	if all := run(nil); !strings.Contains(all, "Bonjour") {
		t.Fatalf("sem filtro deveria incluir a referência fr:\n%s", all)
	}
	if usOnly := run([]string{"us"}); strings.Contains(usOnly, "Bonjour") {
		t.Fatalf("Languages=[us] não pode incluir a referência fr:\n%s", usOnly)
	}
}

// Todas as versões × todas as plataformas: um artefato por kind com tudo no
// conteúdo (part/plataforma distintos na chave gtk1) e no nome (versões e
// plataformas selecionadas, sem o token "multi").
func TestExportMultiAllVersionsPlatforms(t *testing.T) {
	root := setupMultiExport(t)
	const unitID = "txtres/resident/book/txtres"
	for _, part := range []string{"part1", "part2", "part3"} {
		for _, platform := range []string{"win32", "ps3", "x360"} {
			writeMultiUnit(t, root, platform, part, unitID, []string{"id1"}, []string{"Hello"})
		}
	}

	svc := ExportService{}
	res, err := svc.ExportMultiText(MultiExportRequest{
		Parts:      []string{"part1", "part2", "part3"},
		Platforms:  []string{"win32", "ps3", "x360"},
		AudioLangs: []string{"en"},
	})
	if err != nil {
		t.Fatalf("ExportMultiText: %v", err)
	}
	if len(res.Files) != 1 {
		t.Fatalf("arquivos = %v, quer 1", res.Files)
	}
	base := filepath.Base(res.Files[0])
	if !strings.HasPrefix(base, "resident_all_localizations_") ||
		!strings.Contains(base, "_part1-part2-part3_en_steam-ps3-x360.") || strings.Contains(base, "_multi.") {
		t.Fatalf("nome do artefato = %s, quer versões e plataformas selecionadas, sem multi", base)
	}
	if res.Common != 3 {
		t.Fatalf("common = %d, quer 3 (uma por part): %+v", res.Common, res)
	}
	parts := artifactParts(t, res.Files[0])
	// O part3 usa a no Steam e u no console: o inglês vira uma linha common
	// no console + uma específica do Steam (o gtk1 carrega a variante bruta).
	if parts["part1"] != 1 || parts["part2"] != 1 || parts["part3"] != 2 {
		t.Fatalf("parts no artefato = %v, quer part1=1 part2=1 part3=2", parts)
	}
	if seen := artifactPlatforms(t, res.Files[0]); seen["common"] != 3 {
		t.Fatalf("plataformas = %v, quer common=3", seen)
	}
	// Ordem plataforma-major: todas as parts de uma plataforma antes de
	// passar para a próxima.
	wantScopes := []string{
		"part1/steam", "part2/steam", "part3/steam",
		"part1/ps3", "part2/ps3", "part3/ps3",
		"part1/x360", "part2/x360", "part3/x360",
	}
	if len(res.Scopes) != len(wantScopes) {
		t.Fatalf("scopes = %+v, quer %d", res.Scopes, len(wantScopes))
	}
	for i, want := range wantScopes {
		got := res.Scopes[i].Part + "/" + res.Scopes[i].Platform
		if got != want {
			t.Fatalf("scope[%d] = %s, quer %s (ordem plataforma-major)", i, got, want)
		}
	}
}

// multiLocalizationSet: vazio = todos; seleção = só os pedidos + o primário.
func TestMultiLocalizationSet(t *testing.T) {
	unit := &core.TextUnit{Files: map[string]string{"us": "a_us.ztr", "fr": "a_fr.ztr", "jp": "a_jp.ztr"}}
	if got := multiLocalizationSet(unit, "us", nil); len(got) != 3 {
		t.Fatalf("sem seleção deveria ler todos: %v", got)
	}
	onlyUS := multiLocalizationSet(unit, "us", []string{"us"})
	if !onlyUS["us"] || onlyUS["fr"] || onlyUS["jp"] {
		t.Fatalf("seleção us: %v", onlyUS)
	}
	onlyFR := multiLocalizationSet(unit, "us", []string{"fr"})
	if !onlyFR["us"] || !onlyFR["fr"] || onlyFR["jp"] {
		t.Fatalf("seleção fr deveria manter us + fr: %v", onlyFR)
	}
}
