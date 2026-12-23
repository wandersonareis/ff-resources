# textkey — chave genérica de texto `gtk1` e dedupe de conteúdo v2

**Estado:** pacote `internal/shared/textkey` implementado e validado contra o
corpus completo local (FFX e FF13, todas as plataformas dos configs do app).
Ainda **não é consumido por nenhum app**: a integração aos serviços e aos
formatos de exportação é trabalho futuro (ver §8).
**Origem:** identidade lógica de uma linha de texto independente do índice
posicional no arquivo, com dedupe de conteúdo separado da identidade.

## 1. Esquema `gtk1`

```
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>|src=<src>|dst=<dst>
```

| Campo | Obrigatório | Conteúdo |
|---|---|---|
| `gtk1` | sim | prefixo da gramática |
| `title` | sim | família/jogo (`FFX`, `FF13`) |
| `version` | sim | versão do jogo (`ffx`, `ffx2`, `lastmiss`, `eternalcalm`; `hd` no FF13) |
| `platform` | sim | plataforma de origem (`steam`/`ps3`/`ps4`; `win32`/`ps3`/`x360`) |
| `part` | não | parte do jogo (`part1`..`part3` no FF13; vazio no FFX) |
| `locale` | sim | idioma canônico (`us`, `jp`, `br`, …) |
| `path` | sim | caminho interno real do arquivo/unidade de texto |
| `variant` | não | slot/variante quando existir (ex.: sigla de áudio no FF13); vazio se não houver |
| `order` | sim | ordem intrínseca da linha no escopo, 12 dígitos decimais |
| `xxh64` | sim | XXH64 do texto-fonte, 16 hex minúsculos |
| `raw` | não (pode vazio) | chave crua intrínseca do arquivo (ex.: ID do ZTR no FF13, `Name` no FFX); vazio se ausente |
| `src`/`dst` | opcionais | par de idiomas; os dois juntos ou nenhum |

## 2. Regras

- **Percent-encoding mínimo e canônico:** `%` → `%25`, `|` → `%7C` e todo
  caractere de controle (C0 `U+0000–U+001F`, DEL `U+007F`, C1
  `U+0080–U+009F`) → `%XX` **maiúsculo** sobre os bytes UTF-8 do caractere.
  Espaço, unicode imprimível e `/` permanecem legíveis. UTF-8 inválido é
  rejeitado (`ErrField`); a codificação é injetora.
- **Locale canônico:** caixa baixa, `_` → `-` e aliases documentados com
  evidência no próprio repo (`internal/shared/artifact/options.go`,
  `white/languages/ff13.go`, `ffx/profile/common/languages.go`):
  `en→us, ja→jp, fra→fr, de→gr, ita→it, es→sp, zh→ch, ko→kr, pt-br→br`.
  Locale desconhecido é preservado (o pacote não inventa mapeamento).
- **`order`**: decimal não negativo com exatamente 12 dígitos; separa linhas
  dentro do escopo (nunca identifica conteúdo).
- **`xxh64`**: referência **imutável de conteúdo** (`ContentHash`), não de
  posição. O mesmo texto em arquivos, ordens ou plataformas diferentes tem o
  mesmo hash; texto vazio e só-espaços têm hash próprio (sem fallback
  posicional).
- **`raw`**: chave crua intrínseca quando o arquivo oferece uma; desempata textos distintos que
  compartilham o mesmo hash no mesmo escopo (ex.: FF13) e pode ser vazio.
- **Chave de referência sem par**: chave sem `src`/`dst` é de idioma de
  referência; o par pertence à chave da linha source/target, não à referência
  de conteúdo do pool.
- **`Parse` é estrito**: prefixo, contagem, order, `xxh64` e par consistente
  (`src != dst`, locale em `{src,dst}`); escapes hex são aceitos em qualquer
  caixa e reescritos na forma canônica.

## 3. Decisões de compatibilidade

- **FFX desacoplado do índice**: a identidade não é a posição no binário; o
  `order` carrega a posição intrínseca, e o `path` o arquivo real. Inserir,
  remover ou traduzir uma linha não muda a identidade das demais.
- **FF13 com ID bruto como desempate**: o `.ztr` tem IDs próprios e o mesmo ID
  pode aparecer em unidades diferentes (ver `docs/ff13-ztr-chaves.md`); o
  `path` da unidade + `order` + `raw`/`xxh64` desempatam sem confiar no ID cru.
- **`kind` inferido do `path`**, fora da chave: o tipo de texto (event, book,
  resident, …) é uma propriedade do caminho, não da identidade.
- **Sem mistura de jogos**: vocabulário e pool nunca são compartilhados entre
  FFX e FF13 (nem entre versões/plataformas/parts).
- **Separação por versão/plataforma/part/locale**: todos entram no escopo da
  chave; o mesmo texto em builds diferentes são chaves diferentes.

## 4. Cópia source→target, desfazer e promover

- **Copiar source→target**: a tradução é a mesma chave com só o `locale`
  trocado (`src` do par → `dst`); escopo, `order`, `xxh64` e `raw` ficam
  iguais (`Builder.AddTranslation`).
- **Desfazer**: voltar o `locale` ao source restaura exatamente a chave
  original.
- **Promover**: a tradução vira chave sem par (locale = source, `src`/`dst`
  limpos) mantendo o `xxh64` do conteúdo promovido; a forma textual volta aos
  11 segmentos base.

## 5. Dedupe de conteúdo v2

- O pool é indexado por **`(locale canônico, xxh64)`** (`ContentPool`). A
  primeira ocorrência guarda o texto e devolve célula **literal**; as
  seguintes devolvem **referência** ao hash. Cem chaves distintas podem
  compartilhar uma única entrada do pool.
- **Chaves não são deduplicadas**: cada identidade lógica tem a sua entrada no
  `Dictionary`; `Len()` conta chaves, nunca conteúdos.
- **Resolução por locale**: `Resolve(locale, hash)` devolve o texto daquele
  idioma; o mesmo hash em `us` e `br` resolve `Hello!` e `Olá!` porque a tupla
  é por locale.
- **Colisão de hash é erro** (`ErrHashCollision`): texto diferente na mesma
  tupla nunca substitui o armazenado. Referência sem tupla no pool é
  `ErrUnresolvedRef`.
- `DedupeVersion = 2`; a versão é do CONTEÚDO, não da chave (o formato `gtk1`
  não muda).

## 5.1 Dedupe de plataforma v1

`PlatformDedupe` casa TEXTO entre plataformas pelo escopo de conteúdo
`title+version+part+locale+xxh64` (nunca path/order/variant/raw): a primeira
plataforma da configuração é a ORIGEM e as demais são COMPLEMENTOS. Cada grupo
portável gera uma entrada canônica (preferência à origem) e as outras viram
aliases; grupos sem a origem ficam específicos das plataformas que os têm. Em
paralelo, a identidade fina (tudo menos `platform`/`xxh64`) é acompanhada: a
mesma identidade com hashes diferentes vira divergência e nunca é colapsada
(caso conhecido do FF13).

A ordem recomendada é primeiro o dedupe de plataforma
(`PlatformDedupe.Result().ByPlatform()`) e depois o de conteúdo
(`Builder`/`ContentPool`), que interna o texto uma vez e transforma as chaves
repetidas em referências. O levantamento real (FFX steam/ps3/ps4/nsw e FF13
win32/ps3/x360) e os números de portabilidade estão em
[`platform-portability.md`](platform-portability.md), gerado pelo teste gated
`TEXTKEY_PORTABILITY=1` de `internal/shared/textkey/portability`.

## 6. Validação no corpus completo

Teste full temporário (removido do repositório) lendo os arquivos reais dos
configs `apps/ffx/bin/config/config.json` e `apps/ff13/ff13.config.json` (mais
o dump NSW do yuzu e a raiz explícita do FF13 part3 x360), em memória.
Construção e reconstrução (`Parse(String(k)) == k`, resolução do texto, ordem
por `Entries()` após embaralhamento) validadas em **3.472.997 chaves**,
**0 colisões**.

| Jogo | Plataforma | Linhas |
|---|---|---|
| FFX | steam | 657.709 |
| FFX | ps3 | 506.006 |
| FFX | ps4 | 487.105 |
| FFX/FFX-2 | nsw (dump yuzu, .vbf) | 368.828 (ffx 185.617 + ffx2 183.211) |
| FF13 part1 | steam / ps3 / x360 | 138.574 / 67.738 / 67.738 |
| FF13 part2 | steam / ps3 / x360 | 276.665 / 228.669 / 228.565 |
| FF13 part3 | steam / ps3 / x360 | 257.063 / 94.192 / 94.145 |

Nenhuma plataforma presente nos configs/dumps ficou de fora: o part3 x360,
ausente do config, foi lido por raiz explícita, e o NSW vem do dump do yuzu.
Arquivos ilegíveis: 110 no FF13 part1/x360 (dump multi-disco, “região fora do
white bin”) e 9 `.bin` não-texto no PS3 (zlib inválido); não reduzem o corpus
de texto.

## 7. Dedupe v2 no corpus completo

Mesmo corpus das 23 fontes, com uma pool por
`title+version+platform+part` e `Builder`:

| Jogo | Linhas | Conteúdos únicos (pool) | Referências | Redução (lit/linhas) |
|---|---|---|---|---|
| FFX steam | 657.709 | 371.594 | 286.115 | 0,565 |
| FFX ps3 | 506.006 | 284.207 | 221.799 | 0,562 |
| FFX ps4 | 487.105 | 272.285 | 214.820 | 0,559 |
| FFX nsw | 368.828 | 241.132 | 127.696 | 0,654 |
| FF13 part1 | 274.050 | 213.672 | 60.378 | 0,780 |
| FF13 part2 | 733.899 | 632.676 | 101.223 | 0,862 |
| FF13 part3 | 445.400 | 399.602 | 45.798 | 0,897 |
| **Total** | **3.472.997** | **2.415.168** | **1.057.829** | **0,695** |

`ErrHashCollision` = 0, `ErrUnresolvedRef` = 0, `ErrDuplicateKey` = 0; todas as
células resolveram para o texto original no seu locale e a ordem reconstruída
após embaralhamento ficou exata em todos os grupos. (Os pools são por escopo;
o total de conteúdos únicos é a soma entre escopos, sem compartilhamento.)

## 8. Integração ao branch principal

A chave `gtk1` já está ligada aos dois backends no worktree
`F:\ff-resources-wt\generic-text-key` (branch `feat/generic-text-key`), ainda
sem commit. O que foi feito:

- **Formatos v4**: JSON, CSV, XLSX, PO e `.strings` gravam
  `format_version: 4` com a `key` gtk1 (`internal/shared/artifact/*/v4.go`,
  `tabular/parse_v4.go`, `textkey.go`) e continuam lendo v1–v4. O conversor e
  separar/unir preservam a versão da entrada ou sobem para v4 quando pedido.
- **Hooks por app**: o FFX fornece a chave em `profile/common/gtk1.go`
  (`TextRowKey`) e o FF13 em `service/text/textkey.go` (`FF13RowKeyHook`),
  entregues pelos `formatters.Options` (`App`, `Version`, `Platform`, `RowKey`).
- **Reconciliação no import**: o FFX casa a row do artefato v4 por gtk1
  (`reconcileImportEntryGTK1`) e mantém o caminho `SourceKey` para v1–v3; o
  FF13 deriva unidade/variante do path da chave (`rowTextKeyScope`) e usa o ID
  bruto do ZTR como nome da row.
- **Display**: a entry-view também recebe gtk1 em `row.Key` (FFX em
  `service/original.go` via `displayTextKey`; FF13 em
  `TextService.GetTextEntry`), preservando `Name`/ID bruto, `Index` e a
  capacidade de regravar na coordenada original.
- **UI**: badge e cópia da identidade (`textkey-badge.tsx`, `lib/textkey.ts`),
  rótulos de versão (`lib/artifact-version.ts`) e o aviso no resumo de import
  (`import/version-notice.tsx`). O `ImportSummary` transporta `format_version`
  (FFX e FF13): a UI mostra gtk1 na v4 e o aviso de legado/`SourceKey` nas
  v1–v3; num lote misto vale a MAIOR versão detectada, para nunca rotular um v4
  como legado.

Validado no navegador com o app em modo server (raiz de mods temporária, sem
importar nada): o badge gtk1 apareceu no FFX (`ffx · ps3 · us · src`) e no FF13
(`ff13 · win32 · part1 · us · src`). Os builds de uso também passaram:
`task build:ffx` → `apps/ffx/bin/spira.exe` e `task build:ff13` →
`apps/ff13/bin/pulse.exe`. A promoção de tradução existe no shared e no nível do
dicionário (`Builder.AddTranslation`, §4), mas fica desabilitada nos dois apps:
a fonte exibida é o pristine somente leitura e o único slot gravável é o `us`.
Depois, commitar no worktree e levar para a `main` por cherry-pick/merge:

```powershell
# no worktree: commit das mudanças (nunca de dados de jogo)
git -C F:\ff-resources-wt\generic-text-key add -A
git -C F:\ff-resources-wt\generic-text-key commit -m "feat(shared): chave gtk1 v4 nos artefatos de texto"

# na main (prefira cherry-pick: a branch pode ter outros commits)
git -C F:\ff-resources cherry-pick <commit>
# ou, se a branch estiver só com o que se quer:
git -C F:\ff-resources merge feat/generic-text-key
```

## 9. Limitações

- Só foi validado o que o corpus local cobre: FFX steam/ps3/ps4/nsw e FF13
  steam/ps3/x360 (part3 x360 por raiz explícita). O FF13 não tem versão PS4 —
  não é lacuna de plataforma. O NSW do FFX/FFX-2 foi validado pelo dump do yuzu.
- Números se referem a linhas de texto não vazias que os leitores do app
  conseguem ler; 110 arquivos do x360 e 9 `.bin` não-texto do PS3 não foram
  lidos (motivos acima).
- O pacote é em memória: não há formato de serialização/artefato definido, nem
  alegação de desempenho além do que o teste full temporário exercitou.
