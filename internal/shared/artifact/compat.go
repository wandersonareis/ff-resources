package formatters

// Guarda de compatibilidade por APP e política de versão de escrita das
// ferramentas avulsas (separar/unir e dedupe/resolver). O formato do
// artefato é universal; quem dita se um artefato pertence ao app é a
// lista de prefixos de Options.ArtifactKeyPrefixes da factory do app —
// um app "família completa" declara a união de todos os prefixos e
// tudo passa, sem tocar neste arquivo.

import (
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// CollectionCompatible diz se TODAS as entradas da Collection pertencem
// ao app dono dos prefixos. Lista vazia = sem guarda (compatível). A
// varredura para na primeira entrada estranha: o veredito é do artefato
// inteiro porque a unidade da operação é o arquivo — filtrar por
// entrada descartaria dados em silêncio no separar e mesclaria metade
// de um arquivo alheio no unir. Chave vazia reprova (artefato real
// sempre carrega Metadata.Key nos cinco formatos).
func CollectionCompatible(c dto.Collection, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, id := range c.SortedKeys() {
		if !keyHasAnyPrefix(c[id].Metadata.Key, prefixes) {
			return false
		}
	}
	return true
}

func keyHasAnyPrefix(key string, prefixes []string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, p := range prefixes {
		p = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(p, "/")))
		if p == "" {
			continue
		}
		if k == p || strings.HasPrefix(k, p+"/") {
			return true
		}
	}
	return false
}

// StampVariants carimba a variante de áudio/fonte nas entradas neutras
// da Collection (chave sem segmento de variante), resolvendo por:
// variante declarada no nome do arquivo -> Options.VariantFor(part).
// Entrada já carimbada fica como está; sem resolver, a chave não muda
// (apps sem variantes não são afetados). É o que garante que converter,
// separar, unir, dedupe e resolver nunca EMITEM neutro quando o app
// tem variantes — o neutro legado desaparece no primeiro uso.
func StampVariants(c dto.Collection, opts Options, filename string) {
	for id, entry := range c {
		_, part, variant := dto.VariantOfKey(entry.Metadata.Key)
		if part == "" {
			continue
		}
		if variant == "" {
			variant = VariantFromFilename(filename, part)
		}
		if variant == "" && opts.VariantFor != nil {
			variant = strings.ToLower(strings.TrimSpace(opts.VariantFor(part)))
		}
		if variant != "" {
			entry.Metadata.Key = dto.WithVariantPrefix(entry.Metadata.Key, variant)
			c[id] = entry
		}
	}
}

// VariantFromFilename lê o segmento de variante do nome canônico
// ("<base>_all_localizations<par>_<part>_<variant>_…"): procura o par
// "<part>_<variant>" nos segmentos do stem.
func VariantFromFilename(filename, part string) string {
	stem := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	segs := strings.Split(stem, "_")
	for i := 0; i+1 < len(segs); i++ {
		if segs[i] == part {
			switch segs[i+1] {
			case "u", "c", "a", "v":
				return segs[i+1]
			}
		}
	}
	return ""
}

// CollectionVariants são as variantes não-vazias declaradas nas chaves
// das entradas, ordenadas (para o bloqueio de mistura no unir).
func CollectionVariants(c dto.Collection) []string {
	seen := map[string]bool{}
	for _, entry := range c {
		if _, _, v := dto.VariantOfKey(entry.Metadata.Key); v != "" {
			seen[v] = true
		}
	}
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// UniformVariant devolve a variante quando TODAS as entradas carimbadas
// declaram a mesma (export: qualificador do nome; "" = mista/neutra).
func UniformVariant(c dto.Collection) string {
	vs := CollectionVariants(c)
	if len(vs) == 1 {
		return vs[0]
	}
	return ""
}

// KeepVersion é a versão de escrita do modo "manter a da entrada": a
// própria versão — EXCETO v1, que não tem gravador em nenhum formato e
// sobe forçosamente para a gramática atual (v4). A v4 é o piso: v2/v3
// continuam sendo mantidos quando aplicáveis (o artefato legado é
// regravado na própria gramática), e quem chama avisa o usuário quando
// o v1 sobe (v2/v3/v4 mantidos não geram aviso).
func KeepVersion(fromVersion int) int {
	if fromVersion <= 1 {
		return ConvertVersion
	}
	return fromVersion
}

// OutputVersion resolve a versão de saída: requested 0 = manter a da
// entrada (KeepVersion); requested explícito nunca fica abaixo da
// versão mantida — a política nunca regrava para uma gramática mais
// antiga que a origem.
func OutputVersion(fromVersion, requested int) int {
	keep := KeepVersion(fromVersion)
	if requested < keep {
		return keep
	}
	return requested
}
