package formatters

import (
	"slices"
	"strings"

	"ffresources/internal/shared/dto"
)

// Options são os parâmetros de UMA chamada de serialização/importação. O
// shared não conhece nenhum jogo: a família diz quais idiomas existem, qual é
// o slot fonte/alvo, qual é a identidade da row e como validar o destino.
type Options struct {
	// SourceLang é o idioma cujo texto é a fonte (e o slot deduplicado).
	SourceLang string
	// TargetLang é o rótulo do slot de tradução no formato (ex.: FFX "br").
	TargetLang string
	// TargetLanguageName é o nome humano do alvo em metadados (ex.: "pt-BR").
	TargetLanguageName string
	// Languages filtra os idiomas exportados (nil/vazio = todos os da row).
	Languages []string
	// Identity diz como casar a row no import (Index ou Key).
	Identity dto.Identity
	// Ordered indica que a ordem de Index é semântica (FFX). Falso = ordem
	// por chave (FF13), que também é a saída determinística.
	Ordered bool
	// DisableDedup desliga o colapso de texto repetido em "$hash". Default
	// (false) = dedup ligado.
	DisableDedup bool
	// ReservedKeyPrefixes são prefixos que NÃO podem abrir a chave da row no
	// formato .strings (ex.: versões do FFX). O shared não conhece a lista;
	// quem chama fornece.
	ReservedKeyPrefixes []string
	// CheckWrite valida o destino antes da gravação (ex.: trava do FFX).
	// Nil = sem validação.
	CheckWrite func(path string) error
	// StrictSource exige que formatos que DECLARAM o idioma fonte no próprio
	// arquivo (.strings v2/v3, JSON v2/v3 e CSV/XLSX v2/v3) usem o mesmo
	// código de Options.SourceLang. Formatos sem declaração (v1 de todos e
	// PO antigo) continuam aceitos para não perder traduções antigas.
	StrictSource bool
	// Platform é o rótulo da plataforma de origem do artefato (ex.: "steam"|
	// "ps3") — informativo no metadata do JSON v3, nunca critério de
	// casamento. O shared não conhece as plataformas; a família fornece.
	Platform string
	// PlatformOverride força a plataforma em CONVERSÕES (nome canônico e
	// metadata), vencendo a declarada no documento e a do perfil. Vazio =
	// mantém a detecção (documento > Platform). É a escolha explícita do
	// usuário no select da janela do conversor — existe porque formatos
	// como PO não declaram plataforma e a "ativa" pode não ser a da origem.
	PlatformOverride string
	// App identifica a família/jogo dono do artefato (ex.: "FFX", "FF13").
	// Entra como title da chave gtk1 no upgrade padrão de conversões
	// legadas (ver DefaultRowKey); o shared não conhece os valores.
	App string
	// Version é a versão do jogo (ex.: "ffx", "ffx2", "hd"), usada como
	// version da chave gtk1 no upgrade padrão de conversões legadas.
	Version string
	// WriteVersion é a gramática de escrita pedida, por constante:
	// VersionCurrent (0 também vale) = v4 com gtk1; Version3 = mantém a
	// gramática v3 (SourceKey legada); Version2 = v2. Só as ferramentas
	// avulsas de reestruturação (separar/unir) e o atalho dedupe/resolver
	// setam o campo a partir de KeepVersion/OutputVersion — export e
	// conversor sempre gravam a atual.
	WriteVersion int
	// RowKey constrói a chave gtk1 de uma linha na escrita v4 quando a
	// origem não traz gtk1 (conversão de artefato v1/v2/v3): recebe a
	// entrada, a row e o idioma da linha emitida (fonte, alvo ou
	// referência, canônico) e devolve a chave. Nil = DefaultRowKey, o
	// upgrade padrão determinístico (limitações documentadas lá).
	RowKey RowKeyFunc
	// ArtifactKeyPrefixes são os prefixos de dto.Metadata.Key que o app
	// chamador aceita como "artefato meu" (ex.: FFX "ffx/", "ffx2/"; FF13
	// "part1/", "part2/", "part3/"). Vazio = sem guarda (o formato é
	// universal e o conversor avulso é agnóstico de propósito). Quem
	// preenche a guarda é o probe das ferramentas avulsas — ver
	// CollectionCompatible e probeArtifact.
	ArtifactKeyPrefixes []string
	// VariantFor resolve a variante de áudio/fonte ALVO de uma part
	// (sigla real "u"/"c"/"a"/"v") para o carimbo das ferramentas
	// avulsas: entrada neutra (chave sem segmento de variante) sai
	// carimbada com a variante resolvida — nunca neutra — quando este
	// resolver existe. Nil = sem carimbo (apps sem variantes, ex. FFX).
	// A decisão é do app; o shared só aplica no probe (ver StampVariants).
	VariantFor func(part string) string
}

// Gramáticas de escrita aceitas por Options.WriteVersion. Cada formatter
// decide explicitamente o que grava: a atual (v4, identidade gtk1), a v3
// (SourceKey legada) ou a v2. O valor 0 é o mesmo que VersionCurrent.
const (
	// VersionCurrent é a gramática atual: v4.
	VersionCurrent = 4
	// Version4 grava a v4 (gtk1) explicitamente.
	Version4 = 4
	// Version3 mantém a gramática v3 (chave SourceKey legada).
	Version3 = 3
	// Version2 mantém a gramática v2.
	Version2 = 2
)

// DefaultOptions mantém o comportamento dos helpers antigos: fonte "us",
// alvo "br"/pt-BR (rótulo do slot de tradução no artefato), identidade
// posicional e dedup ligado. As famílias passam o perfil explícito; estes
// defaults existem para os testes/CLI legados.
func DefaultOptions() Options {
	return Options{
		SourceLang:          "us",
		TargetLang:          "br",
		TargetLanguageName:  "pt-BR",
		Identity:            dto.IdentityIndex,
		Ordered:             true,
		ReservedKeyPrefixes: []string{"ffx", "ffx2", "lastmiss", "eternalcalm"},
	}
}

// withWriteVersion devolve o perfil com a gramática de escrita trocada.
func (o Options) withWriteVersion(v int) Options {
	o.WriteVersion = v
	return o
}

// Source devolve o idioma fonte normalizado.
func (o Options) Source() string {
	if s := strings.TrimSpace(o.SourceLang); s != "" {
		return s
	}
	return "us"
}

// Target devolve o rótulo do slot alvo (default: o próprio fonte).
func (o Options) Target() string {
	if t := strings.TrimSpace(o.TargetLang); t != "" {
		return t
	}
	return o.Source()
}

// TargetLanguage devolve o nome humano do alvo (default: o código).
func (o Options) TargetLanguage() string {
	if n := strings.TrimSpace(o.TargetLanguageName); n != "" {
		return n
	}
	return o.Target()
}

// DedupEnabled informa se o colapso de repetições está ligado.
func (o Options) DedupEnabled() bool { return !o.DisableDedup }

// Includes diz se o idioma entra no filtro (nil/vazio = todos).
func (o Options) Includes(lang string) bool {
	if len(o.Languages) == 0 {
		return true
	}
	for _, l := range o.Languages {
		if strings.TrimSpace(l) == lang {
			return true
		}
	}
	return false
}

// IdentityOf devolve a identidade configurada (default posicional).
func (o Options) IdentityOf() dto.Identity {
	if o.Identity == dto.IdentityKey {
		return dto.IdentityKey
	}
	return dto.IdentityIndex
}

// AliasTarget devolve uma lista de códigos de idioma aceitos como equivalentes
// ao idioma alvo configurado. Isso permite compatibilidade retroativa: quando o
// alvo configurado é "br", também aceitamos "pt-BR" (o nome PO) e "br" itself.
var TargetAliases = map[string][]string{
	"br": {"br", "pt-BR"},
}

// SourceAliases é o equivalente para o idioma fonte. Formatos antigos/novos
// podem usar o código ISO ("en") enquanto o jogo usa "us"; a comparação
// estrita precisa aceitar os dois.
var SourceAliases = map[string][]string{
	"us": {"us", "en"},
	"jp": {"jp", "ja"},
	"fr": {"fr", "fra"},
	"gr": {"gr", "de"},
	"it": {"it", "ita"},
	"sp": {"sp", "es"},
	"ch": {"ch", "zh"},
	"kr": {"kr", "ko"},
}

// AliasSource diz se checked é equivalente ao source configurado.
func AliasSource(configSource, checkedSource string) bool {
	if configSource == checkedSource {
		return true
	}
	return slices.Contains(SourceAliases[configSource], checkedSource)
}

// AliasTarget verifica se o código alvo informado é aceito como equivalente ao
// alvo configurado. Retorna true se o código for o alvo configurado ou se
// corresponder a um alias definido.
func AliasTarget(configTarget, checkedTarget string) bool {
	if configTarget == checkedTarget {
		return true
	}
	aliases, ok := TargetAliases[configTarget]
	if !ok {
		return false
	}
	return slices.Contains(aliases, checkedTarget)
}

// SortedRows devolve uma cópia ordenada conforme a identidade/ordem.
func (o Options) SortedRows(rows []dto.TextRow) []dto.TextRow {
	out := make([]dto.TextRow, len(rows))
	copy(out, rows)
	if o.IdentityOf() == dto.IdentityKey || !o.Ordered {
		dto.SortRowsBy(out, dto.IdentityKey)
		return out
	}
	dto.SortRowsBy(out, dto.IdentityIndex)
	return out
}

// RowIdentityName devolve o valor da coluna "name" conforme a identidade:
// chave estável (Key) ou qualificador de segmento (Name).
func RowIdentityName(r dto.TextRow, opts Options) string {
	if opts.IdentityOf() == dto.IdentityKey && r.Key != "" {
		return r.Key
	}
	return r.Name
}

// RowMatches diz se a row existente é a mesma, conforme a identidade.
func RowMatches(r dto.TextRow, index int, name string, opts Options) bool {
	if opts.IdentityOf() == dto.IdentityKey {
		return r.KeyFor(dto.IdentityKey) == name || r.Name == name
	}
	return r.Index == index && r.Name == name
}
