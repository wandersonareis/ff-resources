# Encoding do texto

O texto da trilogia **não é ASCII nem UTF-8**: cada idioma usa um **codepage**
próprio (Shift-JIS, Big5 ou EUC-KR) e os bytes carregam **tags de controle**
(cor, ícone, botão, variável, contador, quebra, espaço especial e bytes
crus). A fronteira texto ↔ bytes vive em dois pacotes:

- `internal/families/white/codecs/ztr/encoding` — codecs de texto por
  (jogo, codepage): charset, tags de par, glifos, PUA e paleta de cores;
- `internal/families/white/codecs/ztr/encoding/tags` — tabelas explícitas por
  jogo e idioma (`table.go`, `color.go`, `icon.go`, `button.go`, `special.go`,
  `raw.go`, `control.go`, `glyph.go`).

O serviço escolhe o codec pelo **idioma do arquivo** (`core.TextCodecForLang`),
não por um "slot global": o mesmo texto no `.ztr` `_ch` é Big5 e no `_kr` é
EUC-KR.

## Modelo

A identidade de uma tag de par é **(classe, B1, B2)**. O nome e o swatch são
apenas display: o mesmo nome pode existir em bytes diferentes entre jogos e
idiomas, e **o hex manda** no encode.

```
{CLASSE:B1:B2:NOME}   com nome
{CLASSE:B1:B2}        sem nome
```

| Classe | Exemplo | Papel |
|---|---|---|
| `CLR` | `{CLR:F9:40:White}` | cor do trecho (o nome é display, o reset é `White`) |
| `ICON` | `{ICON:F0:40:Clock}` | ícone |
| `BTN` | `{BTN:F1:40:A}` | botão do controle |
| `VAR` | `{VAR:F4:40}` | variável do jogo (valor calculado) |
| `CTR` | `{CTR:F7:40}` | contador |
| `KEY` | `{KEY:F6:40}` | item-chave |
| `PAGE` | `{PAGE:40:70}` | quebra de página |
| `NL` | `{NL:40:72}` | quebra de linha (o editor serializa parágrafos assim no FF13) |
| `SPACE` | `{SPACE:85:60}` | espaço sem quebra |
| `RAW` | `{RAW:81:40}` | par de bytes cru |
| `B` | `{B:FF}` | byte isolado |

Controles nomeados (sem par): `{END}`, `{ESC}`, `{TEXT_ITALIC}`,
`{TEXT_NORMAL}`, `{TEXT_U3000}`, `{LINE}`, `{ART}`, `{ART2}`.

Regras de compatibilidade do codec:

- `{COLOR:Nome}` e `{TAB:...}` **não** existem no FF13: a cor exige os dois
  bytes do idioma e o antigo "text tab" é o espaço sem quebra (`SPACE`);
- `{TEXT_NORMAL}` é **alias de encode** de `{TEXT_ITALIC}`: os dois gravam o
  mesmo byte `0x02`; o decode canônico continua emitindo `{TEXT_ITALIC}`;
- `{SPACE:85:60}` não é tabulação: é o espaço sem quebra (U+00A0; no francês,
  U+202F). O catálogo do editor mostra `NBSP`/`NNBSP` conforme o idioma;
- `{TEXT_U3000}` é o espaço ideográfico de largura total (U+3000), que no
  Shift-JIS é o par `81 40`; o encode também aceita o alias legado
  `{RAW:81:40}` e o próprio caractere U+3000;
- as cores `Ex00..Ex28` são semitransparentes e ficam num grupo secundário no
  editor; `White` é o reset de cor (não é cor de paleta).

## Idiomas e codepages

O catálogo canônico (`internal/families/white/languages`) é:

```
us  jp  fr  gr  it  sp  ch  kr  ck  uk  ru
```

| Idioma | Codepage | `White` |
|---|---|---|
| `us`, `jp`, `fr`, `gr`, `it`, `sp`, `ck`, `uk`, `ru` | Shift-JIS (LatinJapanese) | `F9:40` |
| `ch` | Big5 | `FE:40` |
| `kr` | EUC-KR | `AC:A1` |

- `ck/uk/ru` são traduções comunitárias e usam o codepage do slot editável
  (Shift-JIS); continuam no catálogo de referência/export, mas não são
  oferecidas como idioma fonte;
- `de` é apenas alias legado de chamadas antigas (`gr` é o alemão nos
  arquivos);
- idioma vazio resolve para `us` (`NormalizeLanguage`);
- idioma fora do catálogo em `GetTagCatalog` falha com
  `paleta de cores indisponível para o idioma XX` (`ErrPaletteUnavailable`);
  a leitura de um arquivo com sufixo desconhecido cai no charset Shift-JIS,
  mas o catálogo do editor é estrito;
- a **paleta de cores também é por idioma** (os bytes de `White` mudam entre
  LJ/Ch/Kr): nunca usar os bytes do `us` para editar um arquivo `ch`/`kr`.

### Glifos e PUA

- Pares que o jogo renderiza como caracteres viram **runas** no decode, não
  tags (ex.: `0x85 0x57` → `-`);
- o bloco canônico dos acentuados latinos nos binários de `data/` é
  `0x85 0x9F..0xDE` = `U+00C0..U+00FF` (`À..ÿ`); o bloco compacto
  `0x85 0x81..0x9D` é um alias legado dos mesmos caracteres e fica depois do
  canônico na tabela, então o encode normaliza para o par canônico (arquivos
  antigos com o alias continuam lendo igual);
- a área PUA do Shift-JIS (`0xF040..0xF9FC` ↔ `U+E000..U+E757`) é mapeada em
  `userpairs.go` e faz round-trip.

## Ordem de consulta

Há **uma só ordem** para decode e encode:

```
pair controls, colors, icons, buttons, glyphs, PAGE, NL, SPACE, VAR, CTR, KEY, RAW
```

Nenhum par pode existir em duas categorias — `scripts/tagtables_check` falha
se isso quebrar e valida as contagens por (jogo, codepage).

### Decode (bytes → texto)

`TextCodec.DecodeLine` / `DecodeLines` percorrem a linha byte a byte:

1. trail de multibyte do charset (acumula no segmento do charset);
2. controles de byte único `0x00..0x05` (o par `00 00` é o terminador final
   da linha e é consumido em silêncio);
3. par de controle nomeado (`{TEXT_U3000}`), par por categoria na ordem
   acima (glifos viram runa) ou PUA;
4. `0xFF` isolado vira `{B:FF}`;
5. os demais bytes vão ao charset e são decodificados em segmentos contíguos
   (para uma tag nunca atravessar o charset).

Tag desconhecida não é adivinhada: o `{` vira literal e o conteúdo reprocessa
como texto (`EncodeLine` faz o mesmo rewind quando a tag não casa).

### Encode (texto → bytes)

`TextCodec.EncodeLine` / `EncodeLines` percorrem runas:

1. `{...}` é tentado como tag (`encodeTag`, conteúdo até 32 runas); se a tag
   não casar, emite `{` literal e reprocessa o restante como texto;
2. runa ASCII (< 0x80) vira byte único (o reverse prefere índices baixos:
   `-` é `0x2D`, não o glifo `0x85 0x56`);
3. runa de glifo vira o par de 2 bytes da tabela;
4. runa PUA vira o par cru correspondente;
5. o resto é codificado pelo charset em segmentos contíguos; uma runa sem
   mapeamento no codepage falha com erro (não há best-fit silencioso).

`EncodeLine` devolve a linha com o terminador `00 00` incluso — o mesmo
contrato de `ztr.File.Lines`.

### API principal

```go
// encoding
func (tc *TextCodec) DecodeLine(raw []byte) (string, error)
func (tc *TextCodec) DecodeLines(raw [][]byte) ([]string, error)
func (tc *TextCodec) EncodeLine(s string) ([]byte, error)
func (tc *TextCodec) EncodeLines(lines []string) ([][]byte, error)
func (tc *TextCodec) EncodeTag(inner string) ([]byte, bool)
func (tc *TextCodec) HasTag(inner string) bool

func PrepareTextCodec(game GameCode, cp Codepage) error
func EnsureTextCodec(game GameCode, cp Codepage) error
func TextCodecFor(game GameCode, cp Codepage) (*TextCodec, error)
func ClearTextCodecs()

func Languages() []string
func NormalizeLanguage(lang string) string
func CodepageForLanguage(lang string) (Codepage, bool)
func IsFrench(lang string) bool

func AcceptsTag(game GameCode, lang, class string, b1, b2 byte) bool
func ExpectedPairs(game GameCode, lang, class string) []Tag
func CharsetFor(cp Codepage) (Charset, error)
```

O serviço usa `core.TextCodecForLang(part, lang)` (codec do jogo × codepage
do idioma) e cacheia o codec por `part|lang` no batch de import.

## Catálogo de tags do editor (`service/catalog`)

`CatalogService.GetTagCatalog(part, lang)` é o binding `GetTagCatalog` que
alimenta o autocomplete, a validação de chips e a paleta do editor. Ele só
expõe as classes que o tradutor pode inserir — `CLR`, `ICON`, `BTN`, `VAR`,
`CTR`, `KEY`, `PAGE`, `NL` e `SPACE` — com os **valores do codec do idioma
pedido**. `RAW` e `B` não entram (são bytes crus de slots desconhecidos).

- `version` = `part1|part2|part3`; `lang` = idioma normalizado (vazio usa o
  source da config);
- cada entrada tem `tag`, `prefix` (`{CLR:`), `hint` e `values` com `tag`
  completa, `label`, `key` (`B1:B2`) e `hex` (só `CLR`);
- `CLR` traz `White` com `reset: true` e as `Ex*` com `group: "ex"` e
  `semiTransparent: true`; `SPACE` tem `label` `NBSP` ou `NNBSP`/hint
  U+202F no francês;
- os valores mudam por part e por jogo (ex.: `{ICON:F2:5C:Shield}` só existe
  no ff133; `{CLR:F9:32:Ex00}` só no ff131; `{CLR:FE:40:White}` no `ch`).

Contagens atuais (validadas por `service/catalog/catalog_test.go`):

| Part | CLR | ICON | BTN | VAR | CTR | KEY | PAGE | NL | SPACE |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| part1 (FFXIII) | 43 | 54 | 33 | 4 | 3 | 1 | 1 | 1 | 1 |
| part2 (FFXIII-2) | 31 | 88 | 33 | 4 | 3 | 1 | 1 | 1 | 1 |
| part3 (LRFFXIII) | 31 | 90 | 35 | 4 | 3 | 1 | 1 | 1 | 1 |

## Lint de tags no import (`internal/shared/textlint` + `service/text`)

Antes de aplicar o target, o import roda o lint **pareado** (source × target)
e a checagem de bytes contra a tabela do jogo/idioma de destino
(`LintTextRowFF13`). O source é diagnóstico; só os problemas **target-only**
contam, e os bloqueantes (`MandatoryClosure`) fazem a row ser ignorada com
motivo no resumo e coordenada no log.

Regras estruturais e bloqueantes:

- tag sem `}`, vazia, malformada, desconhecida;
- valor fora do catálogo fixo do codec (`FixedValue` = `HasTag`);
- `CLR` sem o reset (`White` = o par de reset do idioma) antes de nova cor;
- `{TEXT_ITALIC}` sem `{TEXT_NORMAL}` correspondente;
- LF/CR/CRLF cru no texto do target (**nunca** é convertido em `{NL}`: é
  bloqueante e exige correção manual);
- tag depois de `{END}`/`{ESC}` (só `{ESC}`, `{ART}`, `{ART2}`, `{LINE}` são
  aceitas depois de `END`, e nada depois de `ESC`);
- descompasso de runs de quebra em relação ao source (`nl-mismatch`);
- controles estruturais ausentes no target (`control-tag-missing`);
- **bytes de tag estrangeiros** (`foreign-tag-bytes`): `(classe, B1, B2)` do
  target que não existe na tabela do jogo/idioma de destino — o multiset do
  source é descontado; `{TEXT_U3000}`/`{RAW:81:40}` só valem no destino
  `jp`;
- cauda depois do último `{END}`/`{ESC}`: acima de 30 runas vira aviso
  (`long-tail`), acima de 60 é bloqueante (`tail-too-long`).

Avisos não bloqueantes (`long-tail`, `control-tag-extra`) são registrados em
`DiagWarn`/resumo, mas a row é aplicada. No artefato, `{RAW:81:40}` e
`{TEXT_U3000}` são comparados como a mesma grafia para não gerar `no-op` nem
falso "origem divergente".

## Garantias (testes)

- `encoding`: round-trip byte a byte (`Encode(Decode(raw)) == raw`) para as
  linhas dos oráculos em `ztr/testdata` e dos `.ztr` reais; re-empacotamento
  idêntico; tags desconhecidas não corrompem; pares fora da tabela logam e
  degradam para `{RAW:..}` visível;
- `encoding/tags` + `scripts/tagtables_check`: contagens por categoria,
  nenhum par em duas categorias, paleta por idioma;
- `catalog`: catálogo por part/idioma, todos os valores sugeridos codificam,
  `White` é reset, Ex semitransparente, `SPACE` por idioma e erro de paleta;
- `textlint`/`service/text`: lint pareado, bytes estrangeiros, `{TEXT_NORMAL}`
  como alias no FF13 e full-import de `.ztr`/WPD.
