# Plano: fidelidade de bytes do encoding (forma ambígua)

**Estado:** investigado e medido; **correção adiada por decisão** — a
limitação está documentada em `docs/architecture.md` ("Encoding do FFX e a
limitação conhecida do CJK"). O encode CJK é funcional (o round-trip
semântico passa em todas as tabelas); o que falta é fidelidade de
**bytes** no locale ch (forma ambígua), e o encoding não precisa ser
byte-perfeito. A correção fica em aberto para quem tiver conhecimento do
idioma.
**Origem:** avaliação da suíte de testes do FFX. Das falhas reais encontradas,
esta é a única de código.

## O sintoma

`TestCodecRoundTripCorpusDisponivel` (codecs/event) falha em **497 dos
13.629 arquivos** do corpus:

```
roundtrip_corpus_test.go:173: row 8: encode(decode(bytes)) != bytes (regular):
"{MCR:s06:l18:"奇諾克"}{TEXT_NEWLINE}赤木隊員選扳５最終演習－－開始！"
```

A asserção (1) do teste é *fidelidade por string*: os bytes do arquivo
original têm de sair iguais do `StringToBytes(BytesToString(bytes))`.

Distribuição das falhas:

| locale | arquivos | motivo |
|---|---|---|
| `new_chpc` (event + battle) | 490 | janela ambígua 1 (0x410..0x43F) |
| `menu/model.bin` (8 locales) | 7 | janela ambígua 2 (0xD0..0xFF) + linha de lixo |

**O texto NUNCA é perdido**: as asserções (2) round-trip semântico e
(3) ponto fixo passam em todos os 497. O que diverge são BYTES.

## A causa raiz

O encoding do jogo tem **duas formas de gravar o mesmo slot**. Ambas
decodificam para o mesmo índice flat, mas gravam bytes diferentes:

| janela | índices flat | forma que o encoder emite | forma que o jogo usa |
|---|---|---|---|
| 1 | `0x410..0x43F` | seção: `2F D0..2F FF` | extensão: `04 00..04 2F` |
| 2 | `0xD0..0xFF` | byte único: `D0..FF` | seção: `2C 00..2C 2F` |

Exemplo real (`akagi0400.bin`, row 8):

```
original:  ... 2E D3 [04 04] 35 ...
re-encode: ... 2E D3 [2F D4] 35 ...
                     ^^^^^^^^ índice flat 0x414, as duas formas
```

(`04 04` → `0x410 + 4 = 0x414`; `2F D4` → seção 4 × 0xD0 + 0xD4 = 0x414.)

`indexBytes` (`converter/string_to_bytes.go`) escolhe sempre a primeira
forma que caiba — a canônica — sem saber qual o autor do arquivo usou.

### Evidência medida

Teste novo: `internal/families/ffx/codecs/event/shape_alias_test.go`
(aborta sem fixture — os bins do jogo não são versionados).

```
slots com duas formas: 48 (janela 0x410..0x43F)
amostra: 400 arquivos | divergências: seção=0 extensão(04)=622 outras=0
```

**622 divergências, todas com o jogo usando a forma `04`; zero com a forma
seção.** A direção da correção não é palpite: o encoder tem de emitir a
forma que o jogo escreve.

A janela 2 (`D0..FF` → `2C 00..2F`) aparece nas 7 falhas de `model.bin`,
em rows de **lixo** (a linha 3307 de `model.bin` não é texto: são bytes de
tabela interpretados como string, cheios de `{UNKOP}` e `<Missing>`).

## Por que não é simplesmente "consertar a tabela"

A ambiguidade não está na tabela de caracteres (não há glyph duplicado):
está na **aritmética de encode**, que tem dois caminhos válidos para o mesmo
índice. Duas correções parciais deixam metade do corpus falhando.

## Soluções possíveis

### A. Emitir a forma estendida na janela 1 (mínima, direcionada)

Em `indexBytes`, forçar `{0x04, index-0x410}` quando `0x410 <= index <= 0x43F`.

- **Ganho:** as 490 falhas do `new_chpc` desaparecem (a medição aponta 622
  divergências → 0).
- **Risco:** baixo e medível — o corpus de 400 arquivos serve de rede.
- **Custo:** ~5 linhas + teste.
- **Lacuna:** as 7 falhas de `model.bin` permanecem.

### B. A + emitir a forma seção na janela 2

Estender A para `0xD0..0xFF` → `2C 00..2C 2F`.

- **Ganho:** teoricamente as 7 restantes.
- **Risco:** alto e não medido. A janela 2 tem 48 slots usados por texto
  comum; se algum arquivo escrever esses glyphs como byte único, a troca
  **cria** divergência onde hoje não há. Exige medição prévia em todos os
  locales (us/jp/kr), não só no `chpc`.
- **Recomendação:** só depois de medir; caso a medição mostre uso das duas
  formas nessa janela, descartar.

### C. Preservar a forma do arquivo no writer (robusta, geral)

O `FieldString` já guarda `RegularBytes`/`SimplifiedBytes` — os bytes
ORIGINAIS. Quando o texto não muda, o writer re-emitiria esses bytes em
vez de re-codificar.

- **Ganho:** elimina a classe inteira de problema (qualquer aliasing
  desconhecido, inclusive o das rows de lixo), e o arquivo regravado fica
  byte-a-byte igual ao original quando ninguém editou nada.
- **Risco:** médio. Exige auditar todos os caminhos que montam
  `FieldString`/`LocalizedFieldStringObject` (sintéticos, import v3, PS3
  sem pristine) para não reemitir bytes de outra plataforma. O
  `ModsPathForSource` já separa por plataforma, o que ajuda.
- **Custo:** maior; toca `EncodeLocalizedStrings` e os callers.

### D. Relaxar a asserção do teste (não recomendado)

Mudar (1) para comparar `decode(encode(bytes))` em vez de bytes.

- **Ganho:** suíte verde imediato.
- **Perda:** o teste deixa de garantir o que promete, e o binário regravado
  continua diferente do original — o que some com sinal quando o writer
  realmente quebrar algo.

## Recomendação

**Atualizada após a medição por locale** (ver `shape_alias_test.go`,
`TestCorpusFormaUsadaPeloJogo`):

1. **A — NÃO fazer.** A medição por locale mostra que a forma varia por
   locale: o `ch` usa a extensão (`0x04`) na janela ambígua, e
   `jp`/`kr`/`cn`/`us` usam a seção. Forçar a extensão globalmente foi
   testado e **piorou**: a suíte foi de 497 para 2.457 falhas, quebrando
   jp/kr. Uma escolha única no encoder não serve.
2. **C — a correção de fato**, quando alguém for fazer: preservar os bytes
   originais no writer quando o texto não muda. Mata a classe inteira
   (slots repetidos, formas alternativas, linhas de lixo) sem depender de
   adivinhar a forma do autor.
3. **B — só com medição prévia por locale**; hoje sabendo que a forma
   varia, B tende a criar divergência onde não havia.
4. **D — não.**

Enquanto isso não acontece, o comportamento está documentado em
`docs/architecture.md` e os testes de `shape_alias_test.go` medem e
registram o estado.

## Critério de aceite

- `TestCodecRoundTripCorpusDisponivel` verde em `FFX_TESTDATA_ROOT` com a
  árvore `new_chpc` completa.
- `TestEncodingTemFormasAmbiguas` e `TestCorpusFormaUsadaPeloJogo`
  (`shape_alias_test.go`) continuam passando — são a rede de regressão.
- `TestCorpreservaTextoEncodingApesarDaForma` passa: o texto sobrevive
  sempre, mesmo quando os bytes regravam diferente.
- Sem fixture, os três abortam com `t.Skip` (nunca falham).

## Ordem de execução

Este plano é **posterior** às três frentes já feitas nesta mesma leva:

1. `AGENTS.md`: fixtures de teste nunca no git (regra + `.gitignore`).
2. `testdata/fixtures`: resolvedor (ambiente → `data/steam` → extração do
   container `.vbf`/PSARC → `data/`) e aborto dos testes dependentes.
3. `appcore.PopulateData` / `PopulateDataBetweenPlatforms` + pacote
   `internal/families/ffx/populate`: popular `/data` entre plataformas
   (para o `appmenu` wirear depois).

Só então o item 4 entra — com a suíte já limpa de ruído de fixture, a
medição fica comparável.