package artifact

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	csvfmt "ffresources/internal/shared/artifact/csv"
	jsonfmt "ffresources/internal/shared/artifact/json"
	stringsfmt "ffresources/internal/shared/artifact/strings"
	xlsxfmt "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

func writeDedupeArtifact(t *testing.T, path, ext string, c dto.Collection) {
	t.Helper()
	f, ok := formatters.Get(ext)
	if !ok {
		t.Fatalf("formatter %s não registrado", ext)
	}
	opts := text.TextArtifactOptions(config.LoadEnv())
	opts.DisableDedup = true
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("gravando %s: %v", ext, err)
	}
}

func dedupeCollection() (dto.Collection, string) {
	text := "texto repetido para dedupe"
	h := hash.Sum64Hex(text)
	entry := dto.FileEntry{
		Metadata: dto.Metadata{Key: "part1/unit", ID: "unit", RowCount: 2},
		Rows: []dto.TextRow{
			{Index: 0, Key: "k0", Name: "k0", Text: map[string]string{"us": text}, Hash: map[string]string{"us": h}},
			{Index: 1, Key: "k1", Name: "k1", Text: map[string]string{"us": text}, Hash: map[string]string{"us": h}},
		},
	}
	return dto.Collection{"part1/unit": entry}, h
}

func TestArtifactDedupeDupeFormats(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}

	for _, ext := range []string{"json", "strings", "csv", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			c, h := dedupeCollection()
			path := filepath.Join(dir, "artifact."+ext)
			writeDedupeArtifact(t, path, ext, c)

			deduped, err := svc.DedupeArtifact(path, 0, "")
			if err != nil {
				t.Fatalf("DedupeArtifact: %v", err)
			}
			if deduped.Overwritten {
				t.Fatal("primeira gravação não deveria estar marcada como sobrescrita")
			}
			if filepath.Base(deduped.Output) != "dedupe_artifact."+ext {
				t.Fatalf("output = %q", deduped.Output)
			}

			expanded, err := svc.DupeArtifact(deduped.Output, 0, "")
			if err != nil {
				t.Fatalf("DupeArtifact: %v", err)
			}
			if filepath.Base(expanded.Output) != "dupe_dedupe_artifact."+ext {
				t.Fatalf("output dupe = %q", expanded.Output)
			}

			// JSON v3 é autocontido: o source sai literal, sem ref de dedup.
			// .strings/CSV mantêm o dedup do próprio formato (a ref é resolvida
			// pelo arquivo na leitura, o que o loop abaixo confere).
			if ext == "json" {
				raw, err := os.ReadFile(deduped.Output)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(raw), "$"+h) {
					t.Fatalf("json v3 não pode ter ref de dedup:\n%s", raw)
				}
			}
			f, ok := formatters.Get(ext)
			if !ok {
				t.Fatalf("formatter %s", ext)
			}
			opts := text.TextArtifactOptions(config.LoadEnv())
			opts.StrictSource = false
			for _, out := range []string{deduped.Output, expanded.Output} {
				got, _, err := formatters.ReadInfo(f, out, opts)
				if err != nil {
					t.Fatalf("lendo %s: %v", filepath.Base(out), err)
				}
				total := 0
				for _, entry := range got {
					total += len(entry.Rows)
					for _, row := range entry.Rows {
						if row.Text["us"] != "texto repetido para dedupe" {
							t.Fatalf("texto não literal em %s: %q", filepath.Base(out), row.Text["us"])
						}
					}
				}
				if total != 2 {
					t.Fatalf("rows em %s = %d", filepath.Base(out), total)
				}
			}

			again, err := svc.DedupeArtifact(path, 0, "")
			if err != nil {
				t.Fatalf("segundo dedupe: %v", err)
			}
			if !again.Overwritten {
				t.Fatal("segunda gravação deveria ser marcada como sobrescrita")
			}
		})
	}
}

func TestArtifactDedupeRejectsPO(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	path := filepath.Join(servicetest.TempDir(t), "artifact.po")
	if err := os.WriteFile(path, []byte("msgid \"\"\nmsgstr \"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := &ArtifactService{}
	if _, err := svc.DedupeArtifact(path, 0, ""); err == nil {
		t.Fatal("esperava erro para PO")
	}
}

func TestArtifactPrefixedPath(t *testing.T) {
	tests := []struct {
		path, prefix, want string
	}{
		{filepath.Join("tmp", "a.json"), ArtifactPrefixDedupe, filepath.Join("tmp", "dedupe_a.json")},
		{filepath.Join("tmp", "a.strings"), ArtifactPrefixDupe, filepath.Join("tmp", "dupe_a.strings")},
	}
	for _, tc := range tests {
		if got := ArtifactPrefixedPath(tc.path, tc.prefix); got != tc.want {
			t.Fatalf("ArtifactPrefixedPath = %q, want %q", got, tc.want)
		}
	}
}

func detectedJSONVersion(t *testing.T, path string) int {
	t.Helper()
	f, _ := formatters.Get("json")
	_, info, err := formatters.ReadInfo(f, path, text.TextArtifactOptions(config.LoadEnv()))
	if err != nil {
		t.Fatalf("ReadInfo %s: %v", path, err)
	}
	if info.FormatVersion == 0 {
		return 1
	}
	return info.FormatVersion
}

func TestArtifactDedupeVersionPolicy(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}
	c, _ := dedupeCollection()

	// Entrada v2 gravada de propósito.
	v2opts := text.TextArtifactOptions(config.LoadEnv())
	v2opts.WriteVersion = 2
	path := filepath.Join(dir, "events.json")
	jf, _ := formatters.Get("json")
	if _, err := formatters.NewWriter(jf, c, path, v2opts).Write(); err != nil {
		t.Fatalf("gravando v2: %v", err)
	}

	out, err := svc.DedupeArtifact(path, 0, "")
	if err != nil {
		t.Fatalf("DedupeArtifact: %v", err)
	}
	if out.FromVersion != 2 || out.ToVersion != 2 {
		t.Fatalf("versões: %d -> %d, want 2 -> 2 (mantida)", out.FromVersion, out.ToVersion)
	}
	if v := detectedJSONVersion(t, out.Output); v != 2 {
		t.Fatalf("saída detectada v%d, want v2 mantida", v)
	}

	out, err = svc.DedupeArtifact(path, 3, "")
	if err != nil {
		t.Fatalf("DedupeArtifact upgrade: %v", err)
	}
	if out.FromVersion != 2 || out.ToVersion != 3 {
		t.Fatalf("versões upgrade: %d -> %d, want 2 -> 3", out.FromVersion, out.ToVersion)
	}
	if v := detectedJSONVersion(t, out.Output); v != 3 {
		t.Fatalf("saída upgrade detectada v%d, want v3", v)
	}
}

func TestArtifactDedupeV1ForcedUpgrade(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}
	c, _ := dedupeCollection()
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "events.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := svc.DedupeArtifact(path, 0, "")
	if err != nil {
		t.Fatalf("DedupeArtifact v1: %v", err)
	}
	if out.FromVersion != 1 || out.ToVersion != 4 {
		t.Fatalf("versões v1: %d -> %d, want 1 -> 4 forçado", out.FromVersion, out.ToVersion)
	}
	if v := detectedJSONVersion(t, out.Output); v != 4 {
		t.Fatalf("saída v1 detectada v%d, want v4", v)
	}
}

func TestArtifactDedupeGuard(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}

	// Artefato do FFX (chave ffx/...) neste app: probe marca
	// incompatível e a engine recusa sem gravar.
	foreign := dto.Collection{
		"ffx/event/test": {
			Metadata: dto.Metadata{Key: "ffx/event/test", ID: "test"},
			Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "texto"}}},
		},
	}
	path := filepath.Join(dir, "foreign.json")
	writeDedupeArtifact(t, path, "json", foreign)

	probe, err := svc.ProbeDedupe(path)
	if err != nil {
		t.Fatalf("ProbeDedupe: %v", err)
	}
	if probe.Compatible {
		t.Fatal("artefato ffx/... deveria ser incompatível no app FF13")
	}
	if _, err := svc.DedupeArtifact(path, 0, ""); err == nil || !strings.Contains(err.Error(), "incompatível") {
		t.Fatalf("esperava erro de incompatível, veio: %v", err)
	}
}

func TestArtifactDedupeVariantStampAndProbe(t *testing.T) {
	t.Setenv(appconfig.EnvPath, filepath.Join(servicetest.TempDir(t), "config.json"))
	dir := servicetest.TempDir(t)
	svc := &ArtifactService{}
	c, _ := dedupeCollection() // chave neutra "part1/unit"

	// Neutro sem variante no nome: probe pede escolha.
	neutral := filepath.Join(dir, "artifact.json")
	writeDedupeArtifact(t, neutral, "json", c)
	probe, err := svc.ProbeDedupe(neutral)
	if err != nil {
		t.Fatalf("ProbeDedupe: %v", err)
	}
	if !probe.NeedsVariantChoice || probe.VariantResolved {
		t.Fatalf("probe neutro: %+v", probe)
	}
	if probe.Part != "part1" {
		t.Fatalf("probe part = %q, want part1", probe.Part)
	}

	// Com a variante no nome do arquivo: resolvido pelo nome.
	named := filepath.Join(dir, "resident_all_localizations_US_BR_part1_c_steam.json")
	writeDedupeArtifact(t, named, "json", c)
	probe, err = svc.ProbeDedupe(named)
	if err != nil {
		t.Fatalf("ProbeDedupe nomeado: %v", err)
	}
	if !probe.VariantResolved || probe.Variant != "c" || probe.NeedsVariantChoice {
		t.Fatalf("probe nomeado: %+v", probe)
	}

	// Sem escolha forçada: carimba a do nome na saída.
	out, err := svc.DedupeArtifact(named, 0, "")
	if err != nil {
		t.Fatalf("DedupeArtifact: %v", err)
	}
	if out.Variant != "c" {
		t.Fatalf("variante da saída = %q, want c", out.Variant)
	}
	jf, _ := formatters.Get("json")
	got, _, err := formatters.ReadInfo(jf, out.Output, text.TextArtifactOptions(config.LoadEnv()))
	if err != nil {
		t.Fatalf("relendo saída: %v", err)
	}
	for _, entry := range got {
		if !strings.HasPrefix(entry.Metadata.Key, "part1_c/") {
			t.Fatalf("chave sem carimbo: %q", entry.Metadata.Key)
		}
	}

	// Variante forçada pelo menu vence a do nome.
	out, err = svc.DedupeArtifact(named, 0, "u")
	if err != nil {
		t.Fatalf("DedupeArtifact forçado: %v", err)
	}
	if out.Variant != "u" {
		t.Fatalf("variante forçada = %q, want u", out.Variant)
	}
}

// Referências explícitas para os formatters ficarem registrados mesmo quando
// o teste roda sozinho (-run).
var (
	_ formatters.Formatter = jsonfmt.JSONFormatter{}
	_ formatters.Formatter = stringsfmt.StringsFormatter{}
	_ formatters.Formatter = csvfmt.CSVFormatter{}
	_ formatters.Formatter = xlsxfmt.XLSXFormatter{}
)
