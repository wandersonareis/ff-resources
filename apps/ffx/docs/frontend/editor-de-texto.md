# Editor de texto

O editor central do Spira: como os textos do jogo são exibidos, editados e
protegidos. A implementação vive no pacote compartilhado
`frontend/shared/src/editor/` e é montada no diálogo de tradução pelo
`LazyGameTextEditor` (carregamento sob demanda do chunk do TipTap). A base é
**TipTap (ProseMirror)**.

## Como o texto do jogo aparece

Os binários não guardam texto puro: entre as palavras há **tags de controle**
(cor, itálico, botões do controle, ícones, macros, variáveis, comandos
calculados pelo jogo). O parser (`game-text-parser.ts`) converte o texto
canônico em um documento rico:

- `{CLR:NOME}` / `{COLOR:NOME}` viram marca de **cor** (no FFX, a paleta do
  jogo: `BLUE`, `RED`, `YELLOW`, `GREY`, `PINK`, `OL_PURPLE`, `OL_CYAN`,
  `WHITE` como reset; `{CLR:88}` e outros bytes canônicos são reconhecidos);
- `{TEXT_ITALIC}` / `{TEXT_NORMAL}` ligam/desligam **itálico**;
- quebras reais (`\n`, `\r\n`) e `{TEXT_NEWLINE}` viram **parágrafos** (na
  serialização do FFX as quebras saem como `{TEXT_NEWLINE}`);
- todo o resto vira um **chip atômico** (`gameTag`): `{PC:…}`, `{MCR:…}`,
  `{BUTTON:…}`, `{ICON:…}`, `{PAUSE}`, `{CHOICE-END}`, `{CMD:…}`, `{HEX:…}`,
  `{VAR:…}`, `{UNK…}`, `{PUA:…}`, etc. O chip guarda o valor original e o
  serializer o reemite **verbatim** (round-trip byte-idêntico).

Exemplo:

```
{CLR:BLUE}Potion{TEXT_NORMAL} restores {BUTTON:31:X} HP.
```

No editor, `Potion` aparece colorido, `{BUTTON:31:X}` vira o glifo do botão na
arte do jogo (sprite do pad) e o resto é texto normal. Botões/direcionais com
glifo mapeado (`BUTTON_ITEMS`/`DPAD_ITEMS` em `editor-templates.ts`) são
desenhados como sprites; códigos sem glifo e todas as demais tags ficam como
chip textual com o rótulo extraído (`extractChipLabel`: `{CLR:BLUE}` → nome do
último segmento, `VAR` → `Variável`, `{CMD:…}`/`{HEX:…}`/`{UNK…}` mostram a
tag inteira, `{PC:01:YUNA}` → `YUNA` etc.).

`game-text-tags.ts` concentra a paleta e a normalização de cores:
`getResolvedColorFromTag` aceita o nome da paleta, o byte canônico
(`{CLR:88}` = BLUE) e versões antigas por engano (`{CLR:#RRGGBB}`,
`{CLR:RGB(...)}`); `getColorTagName` converte uma cor CSS arbitrária (por
exemplo `rgb(...)` vindo de conteúdo externo) na cor da paleta mais próxima —
a serialização nunca emite `{CLR:RGB(...)}`.

### Extensões do editor

| Módulo | Papel |
|---|---|
| `game-tag.extension.ts` | Nó `gameTag` atômico (attrs `value`, `label`, `locked`, `invalid`), render dos chips/sprites |
| `typed-tag.extension.ts` | Converte `{…}` digitado em chip ao fechar `}` (mesmo validador do parser) |
| `locked-tags.extension.ts` | Veta Backspace/Delete sobre ou ao redor de chip bloqueado |
| `paste-handler.extension.ts` + `clipboard.ts` | Colagem higienizada (ver abaixo) |
| `tag-autocomplete.extension.ts` + `tag-catalog.ts` + `tag-suggestion-popup.ts` | Autocomplete de tags e valores |
| `protected-tags.ts` | Tags protegidas: ausência, restauração por LCS/âncoras e trecho `{…` aberto |
| `leading-empty-block.extension.ts` + `leading-padding.ts` | Padding de tela do início |
| `double-click-selection.extension.ts` | Duplo clique sem o espaço final |
| `clean-marks.extension.ts` | Remove marcas `textStyle` vazias (sem entrar no histórico) |
| `game-text-style.extension.ts` | `TextStyle` que guarda a tag canônica da cor em `data-game-color` (`gameColor`) além do CSS |
| `game-text-format.ts` | Formatação pura para exibição/busca (`formatGameTextForDisplay`, `formatGameTextSnippetForSearch`) |
| `find-in-text.ts` | Busca & substituição local no texto visível (usada pela tabela) |
| `line-breaks.ts` | Tokens de quebra (`{TEXT_NEWLINE}`, `\n`, `\r\n`) |
| `blank-us.ts` | `isBlankText`/`isBlankSourceRow` (espelho do predicado do backend) |
| `bytes.ts` | Formatação de tamanhos (`formatBytes`) usada nas telas |
| `editor-templates.ts` | `BUTTON_ITEMS`, `DPAD_ITEMS` e `ICON_TEMPLATES` da toolbar |
| `plain-text.ts` | `gameTextToPlainText` (cópia das referências) e `formatReferencesForCopy` |

## O que é editável e o que é protegido

| Tipo de tag | Exemplo | Pode editar? |
|---|---|---|
| Texto livre | qualquer coisa fora de `{...}` | sim |
| Tag de valor | `{BUTTON:31:X}`, `{CLR:BLUE}`, `{PC:00:TIDUS}`, `{MCR:…}`, `{ICON:…}` | sim — inserir/remover pela toolbar e autocomplete |
| Tag calculada/protegida | `CMD`, `HEX`, `UNK*`, `VAR`, `PUA` | **não** — chip bloqueado |

- **Chips bloqueados** (`isLockedTagInner`: `CMD`, `HEX`, `UNKCHR`,
  `UNKDBLCHR`, `UNKTPLCHR`, `VAR`) recusam `Backspace`/`Delete` sobre ou ao
  redor (`locked-tags.extension.ts`; com seleção contendo um chip bloqueado, a
  exclusão é vetada por inteiro).
- **Tags protegidas** (`protected-tags.ts`): `isProtectedTagInner` inclui os
  chips bloqueados e qualquer `UNK*` e `PUA:` (o byte exato importa). Editar por
  cima/recortar pode remover um chip mesmo com o lock de teclado — por isso o
  gate compara o texto editado com a base (`baseText`) e bloqueia o Salvar e a
  navegação (`attempt`) quando:
  - falta alguma tag protegida do original — `missingProtectedTags` conta por
    multiplicidade (duas iguais, uma sumiu → uma faltando) e devolve a lista
    em ordem; o diálogo mostra `N tag(ns) protegida(s) removida(s)`, a
    explicação `Tags calculadas pelo jogo não podem ser recriadas pela
    tradução. Restaure para continuar.` e as primeiras 20 tags (`… +N`);
  - há um **trecho de tag aberto** novo (`newUnclosedFragment` =
    `findUnclosedFragment` do editado que não existia na base): mostra
    `Trecho de tag aberto` e `O trecho "<fragmento>" não foi fechado com }.
    Remova-o ou complete a tag para continuar.`.
- Ações do gate: **Restaurar** (reinsere as protegidas ausentes com
  `restoreProtectedTags`: alinhamento LCS tokenizado, com teto de
  `MAX_LCS_CELLS = 2_500_000` células; acima disso usa `restoreByAnchors`, que
  ancora no trecho vizinho de 24 caracteres; depois reavalia a ação pendente),
  **Remover trecho** (`removeUnclosedFragment` corta o sufixo aberto e
  reavalia; preserva espaço/tab final se a base já terminava assim) e
  **Voltar** (fecha o gate sem aplicar a ação).
- Tags digitadas que não sobrevivem ao round-trip viram chip **inválido**
  (`invalid: !validator(inner)`, marca `data-invalid`, classe `.invalid`). A
  validação (`tag-catalog.ts`) é dupla: gramática (espelho do `ParseCommand`
  do backend) e catálogo de valores da versão/idioma
  (`loadTagCatalog(version, api, lang='us')`, cacheado; `createChipValidator`).
  O mesmo validador é usado no parse, na colagem e nas tags digitadas.

## Toolbar do editor

`ui/editor-toolbar.tsx` (mais `color-popover.tsx`,
`sprite-template-dropdown.tsx`, `template-dropdown.tsx`):

- **Itálico** — tooltip `Itálico ({TEXT_ITALIC})`; alterna o itálico
  (`game-text-style` + `{TEXT_NORMAL}` ao encerrar);
- **Normal** — tooltip `Texto normal ({TEXT_NORMAL})`, botão com ícone de
  borracha (`unsetItalic`), encerra o itálico sem remover cor;
- **Botões ({BUTTON:…})** — dropdown com os glifos dos botões do controle
  (na arte do jogo, `BUTTON_ITEMS`: triângulo/círculo/X/quadrado na ordem do
  `buttonMap`, L1/R1/L2/R2, START/SELECT);
- **Direcionais ({BUTTON:…})** — dropdown com o D-pad e as combinações de
  setas (`DPAD_ITEMS`), incluindo `Direcional` e `Direcional All` (cursor);
- **Ícones ({ICON:…})** — dropdown `ICON_TEMPLATES` (Red/Green/Yellow/Blue
  Gate);
- **Cores (`{CLR:...}`)** — `ColorPopover` com a paleta (`paletteFromCatalog`;
  no FFX, as cores conhecidas), cor ativa destacada e reset para branco;
  cores fora da paleta são aproximadas para a mais próxima na serialização;
- **Desfazer** / **Refazer** — habilitados conforme `canUndo`/`canRedo`;
- a inserção de um template usa o mesmo critério do parse: um template que não
  valida no catálogo entra marcado como inválido.

O aviso de **padding** (abaixo da toolbar) tem o texto
`␍ padding de tela:` seguido do resumo (`{TEXT_NEWLINE} ×N · ␣ ×M`), com
tooltip explicando que são espaços/quebras intencionais preservados
automaticamente; o hover/focus revela a **lixeira** (`Remover o padding de
tela (espaços/quebras iniciais) desta tradução`), que remove o prefixo só do
rascunho (até Salvar).

## Padding de tela e quebras

`splitLeadingPadding` separa do texto o prefixo contínuo de espaços, tabs,
`\n`/`\r` e tags de quebra (`{TEXT_NEWLINE}`): esse prefixo é o
**padding de tela** — o jogo usa para alinhar o texto. O editor mostra só o
corpo, o aviso resume o padding e a serialização recoloca o prefixo
(`padding + serializeJSONToGameText(...)`). O dado canônico nunca perde o
padding sem o clique da lixeira.

- `Enter` no início do primeiro bloco ou colagem que cria bloco vazio à frente
  transforma o espaço/quebra em padding (`leading-empty-block.extension.ts`);
- apagar o conteúdo do primeiro bloco **descarta a quebra** que sobra, em vez
  de transformá-la em padding;
- o duplo clique seleciona a palavra **sem** o espaço final (e sem espaços/tabs
  finais do trecho), para aplicar cor/itálico sem alterar o espaço seguinte; só
  age em `dblclick` (detail 2) dentro do mesmo bloco.

## Autocomplete de tags

Digitar `{` abre o popup de sugestão (`tag-autocomplete.extension.ts`):

1. **Estágio 1** — nomes de tag: o catálogo da versão (`PC`, `MCR`, `BUTTON`,
   `ICON` no FFX; cai na lista estática `TAG_NAMES` quando o catálogo não
   carregou). Texto corrido após `{` que não parece tentativa de tag
   (`looksLikeTagAttempt`) não abre popup nem decoração;
2. **Estágio 2** — após `TAG:`, os valores do catálogo filtrados por chave ou
   rótulo (`computeSuggestions`), limitados a `MAX_VALUES = 200` por query.

Concluir com `Enter`/`Tab`/clique insere sempre um valor atômico: no estágio 1
o prefixo de texto (`{PC:`); no estágio 2 um chip `gameTag` validado.
`↑`/`↓` movem a seleção no popup. `Esc` fecha o
popup e remove o trecho parcial `{query` (só se ainda for idêntico ao que o
suggestion exibia); fechar por clique fora **não** apaga o que foi digitado — o
`{…` aberto fica no texto e o gate "Trecho de tag aberto" segura antes de
salvar/navegar. O popup é montado no container do diálogo para que cliques e
`Esc` nele não fechem o modal.

## Colar de fora

`paste-handler.extension.ts`: a colagem lê `text/plain` do clipboard,
intercepta o comportamento padrão do TipTap e converte o texto pelo mesmo
parser (`parseGameTextToHTML(pastedText, validate)`), com o mesmo validador.
O texto colado é higienizado: tags canônicas viram chips/cores/itálico; tags
que não sobrevivem ao round-trip ficam marcadas como inválidas. O gate de tags
protegidas do salvamento é a rede final.

- `\n`/`\r\n` nas pontas do texto colado (comum ao copiar a linha inteira) são
  descartados;
- **um parágrafo** colado entra **inline** no parágrafo do cursor
  (`unwrapSingleParagraphHtml`), sem criar quebra antes/depois;
- mais de um parágrafo (quebras reais no meio) é inserido como blocos, e cada
  quebra vira a tag de quebra na serialização (`{TEXT_NEWLINE}` no FFX).

`clipboard.ts` (`copyTextToClipboard`) usa o clipboard do navegador com
fallback de execução; o diálogo usa esse caminho para copiar as referências
como texto puro.

## Foco: o editor nunca é recriado

O editor é criado **uma vez** quando o catálogo de tags da versão termina de
carregar (`use-game-text-editor.ts`: `catalog === undefined` segura a criação).
O `value` fica **fora** das dependências do efeito de criação: o diálogo
grava o rascunho a cada tecla, então recriar o editor a cada mudança tiraria o
`contenteditable` do DOM e o foco iria para o `body`.

- mudanças externas de `value` (troca de linha, revisão) são aplicadas pelo
  efeito de sincronia com `setContent(html, { emitUpdate: false })`, que
  preserva cursor e seleção;
- a sincronia só reconstrói o documento quando o `value` não é o último texto
  que o próprio editor emitiu (`lastEmittedValue`), comparando a string e não
  o HTML literal;
- `onUpdate` serializa o documento e reenvia `padding + gameText`;
- o editor só é recriado se o catálogo/paleta/versão mudar (outra versão do
  jogo ou retry de catálogo); `lazy-game-text-editor.tsx` faz o lazy load do
  componente pesado.

Guards: `apps/ffx/frontend/src/lib/ffx/game-text-editor.test.tsx` (o editor
continua o mesmo quando o valor muda, lixeira do padding, apagar o bloco
inicial não vira padding), `plain-text.test.ts`, `protected-tags.test.ts`,
`leading-padding.test.ts`, `game-text-parser.test.ts` e
`game-text-tags.test.ts`; no shared, `frontend/shared/src/editor/protected-tags.test.ts`,
`find-in-text.test.ts` e `game-text-format.test.ts`.

## Diálogo de tradução

O componente é `TranslationCellDialog` (compartilhado, em
`frontend/shared/src/components/dialogs/translation/`); o app FFX o liga ao
store da view (`translation-dialog.tsx`) e passa `sourceLang = us`. O fluxo:

- título `Linha #{índice}` + ` · {nome}` e badge `TextKeyBadge` da chave `gtk1`
  da row; botões **Anterior** / **Próxima** e setas `←`/`→` (`attempt`: se há
  edição pendente, valida o gate e aplica como rascunho antes de navegar; a
  navegação nunca troca de arquivo e fica desabilitada quando o alvo é a def
  de outra entrada/cópia);
- descrição `Este editor salva apenas o rascunho; o botão Salvar do app grava
  no binário.`;
- checkbox **Salvar como divergência nesta cópia** (`A edição fica só nesta
  cópia; as demais continuam ligadas à definição.`) quando aberto numa ref;
- **Referências** — os idiomas do catálogo (exceto `us`), cada um com nome e
  código e o texto original via `GameTextView` (`—` quando ausente); o botão
  de copiar no hover copia o texto puro no formato `Nome (código)` com linhas
  em branco entre idiomas (vazio/só tags são pulados);
- rótulo `Tradução (us) — rascunho até salvar em binário`, botão **Promover
  tradução** (desabilitado no FFX: `A fonte não é editável neste contexto`, pois
  o FFX edita só o slot `us`) e **Copiar source → target** (`Preenche a célula
  target com o texto source (não salva)`);
- `LazyGameTextEditor` com `value`, `onValueChange`, `version`, `lang`;
- o bloco do **gate** (protegidas ou trecho aberto) com `Restaurar`/`Remover
  trecho`/`Voltar`;
- rodapé com a dica `←` `→` `entre linhas`, **Cancelar** (descarta o rascunho,
  sem aplicar) e **Salvar** (habilitado só se `text !== baseText`; aplica o
  rascunho; o botão Salvar do app é quem grava no binário). `Esc` fecha; ao
  fechar, só há mudança se o texto for diferente de `baseText`.

## Busca no texto (borda do editor)

`find-in-text.ts` é o motor puro da busca e substituição local da tabela: casa
apenas o **texto visível** (tags `{…}` e quebras não participam da comparação)
e a substituição reescreve só trechos visíveis — por construção nenhuma tag é
alterada. Os offsets são em **code points** do texto bruto, compatíveis com o
parser. `game-text-format.ts` usa o mesmo parser para a exibição (`GameTextView`
mostra o padding resumido + corpo formatado) e para os snippets da busca geral,
destacando intervalos em `<mark>` (o match atual recebe `find-current`). A
tabela liga o chip `LF` no fim de cada quebra real (`newlineChip`) para
distinguir a quebra do jogo do wrap de linha do CSS.

## Linhas órfãs (só em `mods/`) e a poda no save

A tabela é a **união** de `data/` e `mods/`: uma linha que só existe na
tradução aparece com o Original vazio (marcado com `—`) e pode existir por
edição/ponteiro errado no binário traduzido (ex.: o `macrodic.dcp` com um
ponteiro `simplified` apontando para dentro do standard). O tratamento é pelo
backend (`internal/families/ffx/builders/prune.go` e
`internal/families/ffx/service/prune.go`) com o frontend:

- **Exclusão manual** — a linha órfã tem a lixeira na célula Traduzido; o
  diálogo `Excluir linha órfã?` mostra índice, campo e o texto completo e
  avisa que a gravação é permanente no próximo Salvar (`Confirmar` marca a
  exclusão no rascunho; nada é gravado até o Salvar);
- **Poda no save** — `PruneNotInOriginal(c, original)` remove do payload o que
  não existe no original da mesma entrada, **por idioma**: linha ausente sai
  inteira; linha que existe no original só em alguns idiomas perde os textos
  dos idiomas extras; se sobrar linha sem texto, vira placeholder para a
  posição. A guarda é que as linhas do original são intocáveis: se o payload
  tiver menos linhas exigidas do que o original, a poda aborta
  (`builders.PruneNotInOriginal`); o preenchimento da tradução parcial usa as
  originais. Casamento por chave estável (`SourceKey` do pristine) quando há
  chave; sem chave em nenhuma row (artefato legado), posicional
  `(Index, Name)`;
- **antes de salvar**, o frontend coleta as órfãs não deletadas de todas as
  versões/kinds abertos (`save-all.ts`): para o dicionário consulta a prévia do
  backend (`PreviewSavePrune` → `previewMacroPrune`, que reconstrói o
  dicionário inteiro), nos demais usa as órfãs conhecidas do rascunho. Havendo
  órfãs, abre `PruneOrphansDialog` (`N linha(s) sem par no original serão
  excluídas`) com a lista completa agrupada por arquivo (bloco, índice, nome,
  idiomas e texto); **Cancelar aborta o save inteiro**; **Excluir N e salvar**
  marca as órfãs como deletadas e segue o save;
- **log** — até 5 linhas (`pruneLogThreshold = 5`) a janela de logs mostra uma
  linha por exclusão (`Save`: `<arquivo> · bloco NN · índice N (idioma x)` ou
  `linha inteira — sem par no original (excluída)`); acima disso, um resumo por
  arquivo (`<arquivo> · blocos … — N linha(s) sem par no original
  excluída(s) (detalhes no log de diagnóstico)`). O arquivo de diagnóstico da
  sessão (`logs/ffx-*.log`, chave `save-poda/<arquivo>`) guarda sempre a lista
  completa (índices/blocos);
- guards Go: `internal/families/ffx/builders/prune_test.go` e
  `prune_dictionary_test.go` (teste com o dicionário real quando há fixture).

## Como o texto chega ao binário

1. Editar no diálogo (ou usar a busca e substituição da tabela) → **rascunho**
   (`edit-draft`); nada é gravado no binário ainda. O rascunho é por fonte
   (`data/` ou o `.vbf` do container) e por versão/kind/entrada.
2. **Salvar** (`Ctrl+S` ou botão da aba) → `saveAllDrafts` (`save-all.ts`):
   - coleta/poda as linhas órfãs (com o modal de confirmação, quando há);
   - roda o gate de tags protegidas (`editDraft.restoreProtectedTags()`):
     restaura o que sumiu e avisa (`Tags protegidas restauradas em N
     célula(s).`);
   - se ainda houver tag obrigatória ausente (`unresolved`) ou `{` aberto
     (`unclosed`), **bloqueia o salvamento** com o toast que lista as duas
     contagens (`N célula(s) sem tag protegida obrigatória e N célula(s) com
     tag aberta ({…)`, conforme o caso) e pede para abrir a linha e usar
     Restaurar/Corrigir;
   - agrupa os rascunhos por versão/kind (e por raiz `.vbf`, quando a tabela
     veio do container) e aplica via `ApplyTextCollection` /
     `ApplyVbfTextCollection` — o backend recalcula os ponteiros
     ([motor de strings](../motor-strings.md)) e grava em `mods/`;
   - ao concluir, mostra `Alterações salvas no jogo.` e invalida busca/render
     da versão.
3. O import de artefato segue o mesmo aplicador, mas só com o `target` do
   arquivo (ver [JSON / Strings](../formatos/exportacao-json-strings.md)).
