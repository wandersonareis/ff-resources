package formatters

// Conversão de artefato avulso: arquivo -> arquivo, sem tocar no jogo.
// A leitura aceita qualquer versão/formato dos registry (v1/v2/v3/v4) e a
// escrita é sempre a gramática atual dos formatters (v4, identidade gtk1) —
// converter "para a versão recente" é, portanto, só reler e regravar pelo
// destino. É o mesmo motor de ReadInfo+NewWriter do dedupe, generalizado
// para trocar a extensão em vez de prefixar o nome.
//
// O perfil (Options) é do app chamador: o shared não conhece fonte/alvo
// nem identidade de jogo. Duas normalizações são da conversão, não do
// chamador: StrictSource é desligado (o par declarado no documento
// vence o do perfil, como no dedupe) e CheckWrite é removido (o destino
// é um arquivo avulso ao lado da entrada, não a árvore do jogo).
//
// O lote (convert_batch.go) reutiliza probeArtifact por arquivo e só
// adiciona agrupamento por destino + assinatura de conteúdo.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// ConvertVersion é a versão de formato gravada por todos os formatters na
// escrita nova (v4: identidade gtk1). A leitura continua aceitando v1/v2/v3.
const ConvertVersion = 4

// ErrConvertOutputExists sinaliza destino já existente sem confirmação.
var ErrConvertOutputExists = errors.New("destino já existe")

// ConvertPlan é o sumário da conversão ANTES de gravar: o que a leitura
// encontrou (formato/versão de origem, entradas, rows, idiomas), o que a
// escrita vai produzir (formato, v4, destino) e os avisos de perda.
// Não há "rows modificadas/puladas" como no import: a conversão é troca
// de representação sobre o mesmo DTO — todas as rows entram e saem.
type ConvertPlan struct {
	Input       string   `json:"input"`
	Output      string   `json:"output"`
	FromFormat  string   `json:"from_format"`
	FromVersion int      `json:"from_version"` // versão detectada da origem (legado sem declaração = 1)
	ToFormat    string   `json:"to_format"`
	ToVersion   int      `json:"to_version"`
	SourceLang  string   `json:"source_lang"`
	TargetLang  string   `json:"target_lang"`
	Platform    string   `json:"platform,omitempty"`
	Entries     int      `json:"entries"`
	Rows        int      `json:"rows"`
	Languages   []string `json:"languages"`
	Warnings    []string `json:"warnings"`
	Overwritten bool     `json:"overwritten"`
}

// ConvertResult é o desfecho da gravação: o plano cumprido.
type ConvertResult struct {
	Plan ConvertPlan `json:"plan"`
}

// ConvertOutputPath deriva o destino no NOME PADRÃO do formato novo:
// mesmo diretório e stem, extensão do formatter de destino (SwapExt) —
// sem prefixo. No mesmo formato, o destino é o próprio arquivo (upgrade
// de versão no lugar): o probe marca Overwritten e a escrita exige
// confirmação, nunca silenciosa.
func ConvertOutputPath(path, targetFormat string) (string, error) {
	f, ok := Get(targetFormat)
	if !ok {
		return "", fmt.Errorf("formatter %s não registrado", targetFormat)
	}
	ext := f.Extension()
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return filepath.Join(filepath.Dir(path), stem+ext), nil
}

// canonicalConvertOutput deriva o destino no padrão de nome v3 quando o
// stem segue a convenção (<base>_all_localizations...): insere/atualiza
// o par SRC_DST declarado (ou do perfil) logo após "_all_localizations"
// e a plataforma por último (declarada no documento ou do perfil),
// preservando base, escopo e qualificadores existentes. Nome já
// canônico fica idêntico (upgrade no lugar); nome fora da convenção
// cai no SwapExt simples de ConvertOutputPath.
func canonicalConvertOutput(path, targetFormat, sourceLang, targetLang, platform string) string {
	fallback, err := ConvertOutputPath(path, targetFormat)
	if err != nil {
		return filepath.Join(filepath.Dir(path), filepath.Base(path))
	}
	f, _ := Get(targetFormat)
	ext := f.Extension()
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	before, after, ok := strings.Cut(stem, "_all_localizations")
	if !ok {
		return fallback
	}
	head := before
	tail := strings.TrimPrefix(after, "_")
	segs := []string{}
	if tail != "" {
		segs = strings.Split(tail, "_")
	}
	// Remove o sufixo de par legado (dois códigos de 2 letras em caixa
	// alta) e a plataforma final conhecida, se houverem.
	if len(segs) >= 2 && isLangSeg(segs[0]) && isLangSeg(segs[1]) {
		segs = segs[2:]
	}
	if len(segs) > 0 && isPlatformSeg(segs[len(segs)-1]) {
		segs = segs[:len(segs)-1]
	}
	pair, err := LanguagePairSuffix(sourceLang, targetLang)
	if err != nil {
		return fallback
	}
	var name strings.Builder
	name.WriteString(head + "_all_localizations" + pair)
	for _, q := range segs {
		if q != "" {
			name.WriteString("_" + q)
		}
	}
	if platform != "" {
		if seg, perr := PlatformSegment(platform); perr == nil {
			name.WriteString("_" + seg)
		}
	}
	return filepath.Join(filepath.Dir(path), name.String()+ext)
}

func isLangSeg(s string) bool {
	if len(s) != 2 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

var knownPlatformSegs = map[string]bool{
	"steam": true, "ps3": true, "ps4": true, "ps5": true, "nsw": true,
	"x360": true, "pc": true, "win32": true,
}

func isPlatformSeg(s string) bool {
	return knownPlatformSegs[strings.ToLower(s)]
}

// ProbeConvertFile lê o artefato e devolve o plano da conversão para o
// formato pedido, sem gravar nada. Erro de leitura/parse — e o caso
// mesma versão + mesmo formato, que não é conversão — voltam como erro;
// avisos de perda voltam no plano.
func ProbeConvertFile(path, targetFormat string, opts Options) (ConvertPlan, error) {
	plan, _, _, err := probeConvert(path, targetFormat, opts)
	return plan, err
}

// ConvertFile executa a conversão: lê, aplica o perfil normalizado e
// grava no destino derivado. Com overwrite=false e destino existente,
// devolve ErrConvertOutputExists (embrulhado com o caminho) sem gravar.
func ConvertFile(path, targetFormat string, opts Options, overwrite bool) (ConvertResult, error) {
	plan, c, normOpts, err := probeConvert(path, targetFormat, opts)
	if err != nil {
		return ConvertResult{}, err
	}
	if plan.Overwritten && !overwrite {
		return ConvertResult{}, fmt.Errorf("%w: %s", ErrConvertOutputExists, plan.Output)
	}
	tf, _ := Get(targetFormat)
	// O conversor grava SEMPRE a gramática atual, qualquer que seja o
	// WriteVersion do perfil do chamador.
	normOpts.WriteVersion = ConvertVersion
	returned, err := NewWriter(tf, c, plan.Output, normOpts).Write()
	if err != nil {
		return ConvertResult{}, err
	}
	plan.Output = returned
	return ConvertResult{Plan: plan}, nil
}

// probeConvert é o motor único: lê uma vez e devolve plano, Collection e
// Options normalizadas. Mesma versão + mesmo formato vira erro aqui —
// no lote, probeArtifact expõe o caso como flag para virar outcome.
func probeConvert(path, targetFormat string, opts Options) (ConvertPlan, dto.Collection, Options, error) {
	pa, err := probeArtifact(path, targetFormat, opts)
	if err != nil {
		return pa.plan, nil, opts, err
	}
	if pa.blocked {
		return pa.plan, nil, opts, fmt.Errorf(
			"origem já está em %s v%d: nada para converter (escolha outro formato)",
			pa.plan.FromFormat, ConvertVersion)
	}
	return pa.plan, pa.collection, pa.opts, nil
}

// probedArtifact é a leitura completa de UM arquivo para conversão:
// plano, DTO para a escrita, perfil normalizado, assinatura canônica de
// conteúdo (para o agrupamento do lote) e o flag de bloqueio.
type probedArtifact struct {
	plan         ConvertPlan
	collection   dto.Collection
	opts         Options
	signature    string
	blocked      bool
	incompatible bool
}

func probeArtifact(path, targetFormat string, opts Options) (probedArtifact, error) {
	plan := ConvertPlan{ToVersion: ConvertVersion}
	path = strings.TrimSpace(path)
	targetFormat = strings.ToLower(strings.TrimSpace(targetFormat))
	if path == "" {
		return probedArtifact{plan: plan}, fmt.Errorf("artefato vazio")
	}
	if !IsTextFormat(targetFormat) {
		return probedArtifact{plan: plan}, fmt.Errorf("formato de destino não suportado: %s (use json, strings, csv, xlsx ou po)", targetFormat)
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if !IsTextFormat(ext) {
		return probedArtifact{plan: plan}, fmt.Errorf("formato de origem não suportado: .%s (use .json, .strings, .csv, .xlsx ou .po)", ext)
	}
	sf, ok := Get(ext)
	if !ok {
		return probedArtifact{plan: plan}, fmt.Errorf("formatter %s não registrado", ext)
	}

	// O utilitário não pertence a kind/part/versão de jogo: leitura
	// tolerante ao par declarado, e é ele quem vence na escrita.
	opts.StrictSource = false
	opts.CheckWrite = nil
	c, info, err := ReadInfo(sf, path, opts)
	if err != nil {
		return probedArtifact{plan: plan}, err
	}
	if len(c) == 0 {
		return probedArtifact{plan: plan}, fmt.Errorf("arquivo sem entradas")
	}
	// Detector de versão: todo formatter que lê um arquivo sabe a
	// versão dele (v1 inclusive). O 0 residual é gramática legada sem
	// declaração nenhuma (ex.: PO antigo sem header de versão) — nunca
	// "versão desconhecida" para um arquivo já lido com sucesso.
	fromVersion := info.FormatVersion
	if fromVersion == 0 {
		fromVersion = 1
	}
	plan.Input = path
	plan.FromFormat = ext
	plan.FromVersion = fromVersion
	plan.ToFormat = targetFormat
	if info.Declared {
		opts.SourceLang = info.SourceLang
		opts.TargetLang = info.TargetLang
		opts.TargetLanguageName = info.TargetLang
	}
	plan.SourceLang = opts.Source()
	plan.TargetLang = opts.Target()
	// Plataforma efetiva da conversão: escolha explícita > declarada no
	// documento > perfil (plataforma ativa do app). O metadata v3 da
	// saída acompanha a mesma escolha (opts.Platform).
	platform := info.Platform
	if platform == "" {
		platform = opts.Platform
	}
	if o := strings.TrimSpace(opts.PlatformOverride); o != "" {
		platform = o
	}
	opts.Platform = platform
	plan.Platform = platform
	// Destino no nome padrão v3 quando o stem segue a convenção
	// (_all_localizations): par SRC_DST + plataforma efetiva. Fora da
	// convenção, SwapExt simples.
	plan.Output = canonicalConvertOutput(path, targetFormat, plan.SourceLang, plan.TargetLang, platform)
	if _, statErr := os.Stat(plan.Output); statErr == nil {
		plan.Overwritten = true
	}

	plan.Entries = len(c)
	langs := map[string]bool{}
	rowsNoGTK := 0
	for _, id := range c.SortedKeys() {
		for _, r := range c[id].Rows {
			plan.Rows++
			if !rowHasGTK1(r.Key) {
				rowsNoGTK++
			}
			for lang := range r.Text {
				langs[lang] = true
			}
		}
	}
	for lang := range langs {
		plan.Languages = append(plan.Languages, lang)
	}
	sort.Strings(plan.Languages)

	sameFormat := ext == targetFormat
	switch {
	case sameFormat:
		// Upgrade de versão no mesmo arquivo (v1/v2/v3 -> v4): o probe já
		// marcou Overwritten — a escrita exige confirmação.
		plan.Warnings = append(plan.Warnings,
			fmt.Sprintf("a saída será regravada como v%d (origem v%d)", ConvertVersion, fromVersion))
	case !info.Declared && fromVersion == 1:
		plan.Warnings = append(plan.Warnings,
			"origem legada v1 sem declaração: a saída será gravada como v4")
	}
	if targetFormat == "po" {
		var extra []string
		for _, lang := range plan.Languages {
			if lang != plan.SourceLang && lang != plan.TargetLang {
				extra = append(extra, lang)
			}
		}
		if len(extra) > 0 {
			plan.Warnings = append(plan.Warnings,
				fmt.Sprintf("PO traduz só o par %s→%s: %s sai como referência, não como entrada editável",
					plan.SourceLang, plan.TargetLang, strings.Join(extra, ", ")))
		}
	}
	if rowsNoGTK > 0 {
		how := "upgrade padrão de chave"
		if opts.RowKey != nil {
			how = "hook RowKey do app"
		}
		plan.Warnings = append(plan.Warnings,
			fmt.Sprintf("%d linha(s) sem gtk1: a saída v4 gera a chave pelo %s", rowsNoGTK, how))
	}
	// Ferramentas avulsas nunca emitem neutro quando o app resolve
	// variante: carimba a Collection lida (converter/separar/unir).
	StampVariants(c, opts, path)
	return probedArtifact{
		plan:       plan,
		collection: c,
		opts:       opts,
		signature:  collectionSignature(c, opts),
		// Mesma versão + mesmo formato não é conversão: nada mudaria.
		blocked: sameFormat && fromVersion >= ConvertVersion,
		// Guarda de app: com prefixos declarados, artefato de outro app
		// é marcado incompatível (o chamador decide ignorar/avisar).
		incompatible: !CollectionCompatible(c, opts.ArtifactKeyPrefixes),
	}, nil
}
