# Editor de texto

O editor central do Pulse: como os textos do jogo são exibidos, editados e
protegidos. A implementação é do pacote compartilhado
`frontend/shared/src/editor/` (`@ff-resources/ui`) e é montada no diálogo de
tradução pelo `LazyGameTextEditor` (carregamento sob demanda do chunk do
TipTap). A base é **TipTap (ProseMirror)**.

No FF13 o editor recebe `version` = `part1`/`part2`/`part3` e `lang` = idioma
fonte editável (o `SOURCE_LANG` da config, default `us`). O catálogo de tags e
a paleta de cores são carregados **para essa part e esse idioma**; a regra é
nunca usar a paleta/bytes de outro idioma.

## Como o texto do jogo aparece

Os `.ztr` guardam texto no codepage do idioma + tags de controle. O parser
(`game-text-parser.ts`) converte o texto canônico em um documento rico:

- `{CLR:B1:B2:Nome}` vira **marca de cor** (o valor canônico da tag fica em
  `data-game-color`, ex.: `{CLR:F9:42:Gold}`) — no FF13 a cor é sempre o par
  de bytes do idioma; uma cor fora da paleta do catálogo (ou de outro idioma)
  **não** vira marca: vira chip inválido e preserva os bytes;
- `{TEXT_ITALIC}` / `{TEXT_NORMAL}` ligam/desligam **itálico** (o
  `{TEXT_NORMAL}` é alias de encode de `{TEXT_ITALIC}` no backend; o decode
  emite `{TEXT_ITALIC}`);
- quebras `{NL:B1:B2}` (normalmente `{NL:40:72}`), `{TEXT_NEWLINE}` e reais
  `\n`/`\r\n` viram **parágrafos**. Ao serializar, o FF13 grava as quebras
  como `{NL:40:72}` (`newlineTag`), nunca como `{TEXT_NEWLINE}`;
- todo o resto vira um **chip atômico** (`gameTag`): `{ICON:...}`, `{BTN:...}`,
  `{VAR:...}`, `{CTR:...}`, `{KEY:...}`, `{PAGE:...}`, `{SPACE:...}`,
  `{RAW:...}`, `{B:...}`, `{TEXT_U3000}`, `{END}`, `{ESC}`, `{LINE}`,
  `{ART}`, `{ART2}`, bytes desconhecidos do backend (`{RAW:..}`/`{B:..}`) e
  os demais controles. O chip guarda o valor original e o serializer o reemite
  **verbatim** (round-trip byte-idêntico).

Exemplo:

```
{CLR:F9:42:Gold}Poção{TEXT_NORMAL}{NL:40:72}restaura {BTN:F1:40:A} de HP.
```

No editor, `Poção` aparece dourado, a quebra vira parágrafo, e `{BTN:F1:40:A}`
/ `{ICON:...}` / `{VAR:...}` aparecem como chips. O rótulo do chip sai de
`extractChipLabel`: tags do FF13 sem segmento de nome (`{VAR:F4:40}`,
`{RAW:81:40}`, `{B:FF}`, `{PAGE:40:70}`) mostram a tag inteira em vez de um
"segundo byte" sem sentido; `{SPACE...}`/`{TEXT_U3000}` mostram um símbolo
visível (`?`); tags com nome mostram o último segmento (`{ICON:F0:40:Clock}` →
`Clock`, `{CLR:F9:40:White}` → `White`); os chips bloqueados `CMD/HEX/UNK*`
mostram a tag completa.

O `game-text-style.extension.ts` guarda a tag canônica da cor em
`data-game-color` (`gameColor`) além do CSS; a serialização usa essa tag
quando existe. Cores legadas por nome (`{CLR:BLUE}`) são do FFX e **não**
existem no FF13; a forma só-nome não valida no FF13.

### Extensões do editor

| Módulo | Papel |
|---|---|
| `game-tag.extension.ts` | nó `gameTag` atômico (`value`, `label`, `locked`, `invalid`) |
| `typed-tag.extension.ts` | converte `{...}` digitado em chip ao fechar `}` (mesmo validador do parser); tags de formatação (`CLR`, `COLOR`, `NL`) ficam fora |
| `locked-tags.extension.ts` | veta Backspace/Delete sobre ou ao redor de chip bloqueado |
| `paste-handler.extension.ts` + `clipboard.ts` | colagem higienizada |
| `tag-autocomplete.extension.ts` + `tag-catalog.ts` + `tag-suggestion-popup.ts` | autocomplete de classes e valores do catálogo |
| `protected-tags.ts` | tags protegidas: ausência, restauração por LCS/âncoras e trecho `{.` aberto |
| `leading-empty-block.extension.ts` + `leading-padding.ts` | padding de tela do início |
| `double-click-selection.extension.ts` | duplo clique sem o espaço final |
| `clean-marks.extension.ts` | remove marcas `textStyle` vazias sem entrar no histórico |
| `game-text-style.extension.ts` | `TextStyle` com a tag canônica da cor em `gameColor` |
| `game-text-format.ts` | formatação pura para exibição/busca (`formatGameTextForDisplay`, snippets) |
| `find-in-text.ts` | busca & substituição local no texto visível |
| `line-breaks.ts` | tokens de quebra (`{NL:B1:B2}`, `{TEXT_NEWLINE}`, `\n`, `\r\n`) e `newlineTag(version)` |
| `blank-us.ts` | `isBlankText`/`isBlankSourceRow` (espelho do predicado do backend) |
| `bytes.ts` | formatação de tamanhos |
| `editor-templates.ts` | `BUTTON_ITEMS`, `DPAD_ITEMS`, `ICON_TEMPLATES` (templates fixos do shared) |
| `plain-text.ts` | `gameTextToPlainText`/`formatReferencesForCopy` (cópia das referências) |

## O que é editável e o que é protegido

| Tipo de tag | Exemplos FF13 | Pode editar? |
|---|---|---|
| Texto livre | qualquer coisa fora de `{...}` | sim |
| Conteúdo do tradutor | `{CLR:F9:..:Nome}`, `{ICON:..}`, `{BTN:..}`, `{SPACE:85:60}`, `{TEXT_ITALIC}`, `{TEXT_NORMAL}` | sim (pelas ferramentas/autocomplete; nomes são display, o hex manda) |
| Valor calculado pelo jogo | `VAR`, `CTR`, `KEY`, `PAGE`, `RAW`, `B` | **não** — chip bloqueado |
| Controles genéricos do parser | `CMD`, `HEX`, `UNKCHR`, `UNKDBLCHR`, `UNKTPLCHR` | **não** — chip bloqueado |

- **Chips bloqueados** (`isLockedTagInner`): `VAR` (e `VAR:...`), `CTR:`,
  `KEY:`, `PAGE:`, `RAW:`, `B:` no FF13, mais `CMD:`, `HEX:`, `UNKCHR:`,
  `UNKDBLCHR:`, `UNKTPLCHR:`. Recusam `Backspace`/`Delete` sobre ou ao redor
  (`locked-tags.extension.ts`); com seleção contendo um chip bloqueado, a
  exclusão é vetada por inteiro.
- **Tags protegidas** (`protected-tags.ts`): `isProtectedTagInner` inclui os
  chips bloqueados (ou seja, `VAR/CTR/KEY/PAGE/RAW/B` + `CMD/HEX/UNK*`) e
  `PUA:` (slot duplicado do encoding: o byte exato importa). `CLR`, `ICON`,
  `BTN`, `SPACE`, `NL` e os controles `TEXT_*` não são protegidos.
- Como editar/recortar/colar por cima pode remover um chip mesmo com o lock
  de teclado, o **gate** compara o editado com o texto-base (`baseText`) e
  bloqueia Salvar e a navegação (`attempt`) quando:
  - falta alguma tag protegida do original — `missingProtectedTags` conta por
    multiplicidade (duas iguais, uma sumiu → uma faltando) e lista as
    primeiras 20 (`. +N`); o diálogo mostra `N tag(ns) protegida(s)
    removida(s)` e `Tags calculadas pelo jogo não podem ser recriadas pela
    tradução. Restaure para continuar.`;
  - há um **trecho de tag aberto** novo (`newUnclosedFragment`): mostra
    `Trecho de tag aberto` e `O trecho "<fragmento>" não foi fechado com }.
    Remova-o ou complete a tag para continuar.`.
- Ações do gate: **Restaurar** (reinsere as protegidas ausentes com
  `restoreProtectedTags`: alinhamento LCS tokenizado com teto de
  `MAX_LCS_CELLS = 2_500_000`; acima disso ancora no trecho vizinho de 24
  caracteres; reavalia a ação pendente), **Remover trecho**
  (`removeUnclosedFragment` corta o sufixo aberto, preservando espaço/tab
  final se a base terminava assim) e **Voltar** (fecha o gate sem aplicar).
- Tags digitadas que não sobrevivem ao round-trip viram chip **inválido**
  (`invalid: !validator(inner)`, `data-invalid`, classe `.invalid`). A
  validação (`tag-catalog.ts`) é dupla: gramática (espelho do codec) e
  catálogo de valores do `(part, lang)` (`loadTagCatalog`, cacheado;
  `getChipValidator`). O mesmo validador é usado no parse, na colagem e nas
  tags digitadas.

## Toolbar do editor

`ui/editor-toolbar.tsx` (mais `color-popover.tsx`, `sprite-template-dropdown.tsx`,
`template-dropdown.tsx`):

- **Itálico** — tooltip `Itálico ({TEXT_ITALIC})`; alterna o itálico
  (`game-text-style` + `{TEXT_NORMAL}` ao encerrar);
- **Normal** — tooltip `Texto normal ({TEXT_NORMAL})`, botão com ícone de
  borracha (`unsetItalic`), encerra o itálico sem remover cor;
- **Botões ({BUTTON:…})**, **Direcionais ({BUTTON:…})**, **Ícones ({ICON:…})**
  — os dropdowns de templates fixos do shared (`BUTTON_ITEMS`, `DPAD_ITEMS`,
  `ICON_TEMPLATES`, arte do pad do FFX). No FF13 o formato de tag válido é o
  par de bytes do catálogo (`{ICON:F0:40:Clock}`, `{BTN:F1:40:A}`): os
  templates do shared que não validam no catálogo entram marcados como
  inválidos; o caminho canônico para inserir `ICON`/`BTN`/`VAR`/`CTR`/`KEY`/
  `PAGE`/`NL`/`SPACE` no FF13 é o **autocomplete**;
- **Cores (`{CLR:...}`)** — `ColorPopover` com a paleta do catálogo do
  idioma (`paletteFromCatalog`; no FF13 são os bytes do arquivo). `White` é
  o botão **Resetar cor** (não aparece no grid), as `Ex*` ficam no grupo
  recolhido `Ex - semitransparentes (N)`; sem catálogo (erro de paleta) o
  popover mostra o erro e não usa paleta de outro idioma;
- **Desfazer** / **Refazer** — habilitados conforme `canUndo`/`canRedo`.

O aviso de **padding** (abaixo da toolbar) mostra `padding de tela:` com o
resumo (quebras ×N, etc.) e tooltip; o hover/focus revela a **lixeira**, que
remove o prefixo de padding só do rascunho (até Salvar).

## Padding de tela e quebras

`splitLeadingPadding` separa do texto o prefixo contínuo de espaços, tabs,
quebras reais e tags de quebra (`{TEXT_NEWLINE}` e `{NL:B1:B2}`): esse prefixo
é o **padding de tela** — o jogo usa para alinhar o texto. O editor mostra só
o corpo, o aviso resume o padding e a serialização recoloca o prefixo
(`padding + serializeJSONToGameText(...)`). No FF13 o resumo conta `{NL:...}`
como quebra e a serialização de novas quebras usa `{NL:40:72}`.

- `Enter` no início do primeiro bloco ou colagem que cria bloco vazio à
  frente transforma o espaço/quebra em padding (`leading-empty-block`);
- apagar o conteúdo do primeiro bloco **descarta a quebra** que sobra em vez
  de transformá-la em padding;
- o duplo clique seleciona a palavra **sem** o espaço final (e sem
  espaços/tabs finais), para aplicar cor/itálico sem alterar o espaço
  seguinte.

## Autocomplete de tags

Digitar `{` abre o popup de sugestão (`tag-autocomplete.extension.ts`):

1. **Estágio 1** — nomes de classe: no FF13 são os do catálogo da part
   (`CLR`, `ICON`, `BTN`, `VAR`, `CTR`, `KEY`, `PAGE`, `NL`, `SPACE`), cada um
   com o prefixo e o hint vindos do backend (`{CLR:`, `Cor do texto`).
   Texto corrido após `{` que não parece tentativa de tag não abre popup nem
   decoração;
2. **Estágio 2** — após `TAG:`, os valores do catálogo filtrados por chave
   (`B1:B2`) ou rótulo (`Gold`, `Sword`, `NBSP`), limitados a
   `MAX_VALUES = 200`. Em `CLR` o autocomplete **não** sugere `Ex*` nem
   `White` (reset fica no popover de cor). Em `NL` o item aparece como
   `Nova linha` e vira uma quebra de linha (`hardBreak`), não um chip.

Concluir com `Enter`/`Tab`/clique insere um valor atômico (chip `gameTag`
validado, ou hard break no `NL`). `↑`/`↓` movem a seleção no popup. `Esc`
fecha o popup e remove o trecho parcial `{query` (só se ainda for idêntico ao
exibido); fechar por clique fora **não** apaga o que foi digitado — o `{.`
aberto fica no texto e o gate "Trecho de tag aberto" segura antes de
salvar/navegar. O popup é montado no container do diálogo para cliques e
`Esc` nele não fecharem o modal.

## Colar de fora

`paste-handler.extension.ts` lê `text/plain` do clipboard, intercepta o
comportamento padrão do TipTap e converte pelo mesmo parser
(`parseGameTextToHTML(pastedText, validate)`), com o mesmo validador. O texto
colado é higienizado: tags canônicas viram chips/cores/itálico; tags que não
sobrevivem ao round-trip ficam marcadas como inválidas. O gate de tags
protegidas no salvamento é a rede final.

- `\n`/`\r\n` nas pontas do texto colado são descartados;
- **um parágrafo** colado entra **inline** no parágrafo do cursor
  (`unwrapSingleParagraphHtml`), sem criar quebra antes/depois;
- mais de um parágrafo vira blocos, e cada quebra sai como a tag de quebra da
  versão (`{NL:40:72}` no FF13).

`clipboard.ts` (`copyTextToClipboard`) usa o clipboard do navegador com
fallback; o diálogo usa esse caminho para copiar as referências como texto
puro.

## Foco: o editor nunca é recriado

O editor é criado **uma vez** quando o catálogo de tags da part termina de
carregar (`use-game-text-editor.ts`: `catalog === undefined` segura a
criação). O `value` fica **fora** das dependências do efeito de criação: o
diálogo grava o rascunho a cada tecla, então recriar o editor a cada mudança
tiraria o `contenteditable` do DOM e o foco iria para o `body`.

- mudanças externas de `value` (troca de linha, revisão) são aplicadas com
  `setContent(html, { emitUpdate: false })`, preservando cursor e seleção;
- a sincronia só reconstrói o documento quando `value` não é o último texto
  emitido pelo editor (`lastEmittedValue`), comparando a string e não o HTML;
- `onUpdate` serializa o documento e reenvia `padding + gameText`;
- o editor só é recriado se o catálogo/paleta/part mudar (outra versão ou
  retry de catálogo); `lazy-game-text-editor.tsx` faz o lazy load do
  componente pesado.

## Busca no texto

`find-in-text.ts` é o motor puro da busca e substituição local da tabela:
casa apenas o **texto visível** (tags `{...}` e quebras não participam da
comparação; `{NL:..}` conta como quebra) e a substituição reescreve só
trechos visíveis — por construção nenhuma tag é alterada. Os offsets são em
**code points** do texto bruto, compatíveis com o parser. `game-text-format.ts`
usa o mesmo parser para exibir (`GameTextView`) e gerar snippets de busca,
destacando intervalos em `<mark>`. A tabela liga o chip `LF` no fim de cada
quebra real (`newlineChip`) para distinguir a quebra do jogo do wrap de CSS.

## Diálogo de tradução

O componente é o `TranslationCellDialog` compartilhado
(`frontend/shared/src/components/dialogs/translation/`), ligado pelo wrapper
do FF13 (`apps/ff13/frontend/src/components/dialogs/translation-cell-dialog.tsx`)
e pelo `TranslationDialog`. O wrapper do FF13 força:

- `sourceLang = SOURCE_LANG` (idioma fonte da config, default `us`);
- `editorLang = SOURCE_LANG`;
- `filterReferenceLangs` e `showReferencesLabel`;
- `sourceEditable = false` (sem callback de promoção).

Fluxo:

- título `Linha #{índice}` + `· {nome}` (o nome é o ID bruto do ZTR) e badge
  `TextKeyBadge` da chave `gtk1` da row; botões **Anterior** / **Próxima**
  (desabilitados nas pontas; a navegação percorre o arquivo aberto) e setas
  `←`/`→` (`attempt`: edição pendente passa pelo gate e vira rascunho antes de
  navegar);
- descrição `Este editor salva apenas o rascunho; o botão Salvar do app grava
  no binário.`;
- **Referências** — só os idiomas que a **unidade realmente tem** (o backend
  devolve os outros idiomas em `row.original`, alinhados pelo ID do ZTR), com
  nome + código (ex.: `Japonês (jp)`) e o texto via `GameTextView` (`-` quando
  ausente). Hover/foco revela o botão de copiar:
  `Copiar referências como texto (sem tags nem formatação)` (cabeçalho
  `Nome (código)`, linhas em branco entre idiomas; toasts `Referências
  copiadas como texto.`/`Não foi possível copiar as referências.`);
- rótulo `Tradução (us) - rascunho até salvar em binário` (o idioma é o
  source ativo). **Promover tradução** fica desabilitado com tooltip `A fonte
  não é editável neste contexto` (a promoção target→source não se aplica ao
  FF13); **Copiar source → target** preenche a célula editável com o texto
  fonte (não salva);
- `LazyGameTextEditor` com `value`, `onValueChange`, `version`, `lang`;
- bloco do gate (protegidas ou trecho aberto) com `Restaurar` / `Remover
  trecho` / `Voltar`;
- rodapé com a dica `←` `→` `entre linhas`, **Cancelar** (descarta o
  rascunho) e **Salvar** (habilitado só se `text !== baseText`; aplica o
  rascunho; o botão Salvar do app grava no binário). `Esc` fecha; ao fechar,
  só há mudança se o texto for diferente de `baseText`.

No FF13 não há refs dedupadas nem divergência na tabela (`row.refs` não é
preenchido pelo backend White), então o checkbox "Salvar como divergência
nesta cópia" (`allowDivergence`) não aparece.

## Como o texto chega ao binário

1. Editar no diálogo (ou usar a busca e substituição da tabela) → **rascunho**
   (`editDraft`); nada é gravado no binário ainda. O rascunho é por part,
   kind, entrada e idioma fonte.
2. **Salvar** (`Ctrl+S` ou botão da aba) → `saveAllDrafts` (`save-all.ts`):
   - **Poda**: no FF13 a unidade é montada só com os IDs do arquivo primário
     (`GetTextEntry` não faz união com outro lado), então não há linhas
     órfãs/prune como no FFX; `previewSavePrune` do FF13 devolve `[]`;
   - **Gate de tags protegidas**: `editDraft.restoreProtectedTags()` restaura
     as protegidas ausentes e avisa (`Tags protegidas restauradas em N
     célula(s).`); se ainda houver `unresolved` ou `unclosed`, o salvamento é
     bloqueado com toast `Salvamento bloqueado: ... Abra a linha e use
     Restaurar/Corrigir.`;
   - agrupa os rascunhos por part/kind e chama `ApplyTextCollection` para
     cada um; o backend acha a unidade, o codec do idioma primário e o
     contêiner (`ztr` ou `wpd`), aplica os textos por ID bruto
     (`ApplyTexts`) e reescreve o `.ztr` (`WriteZtrText`) ou o registro `.ztr`
     do WPD (`PackWpdText`), gravando em
     `mods/<plataforma>/partN_<sigla>/<caminho de data/>` — `data/` nunca é
     alterado;
   - ao concluir mostra `Alterações salvas no jogo.` e recarrega/valida a
     entrada e invalida a busca.
3. O import de artefato segue o mesmo aplicador, mas só com o `target` do
   arquivo (ver [exportacao-json-strings.md](../formatos/exportacao-json-strings.md)).

## Testes e guards

- `frontend/shared/src/editor/*.test.ts` — `protected-tags.test.ts`,
  `find-in-text.test.ts`, `game-text-format.test.ts`;
- `apps/ff13/frontend/src/lib/ffx/game-text-parser.test.ts` — chips, escaping,
  marcas, marks e quebras;
- `game-text-editor.test.tsx` — cor do FF13 como mark com
  `data-game-color`, popover com a paleta do catálogo, `White` como Reset,
  `Ex` no grupo recolhido;
- `game-text-tags.test.ts`, `tag-catalog.test.ts` — label/lock/validade,
  autocomplete, catálogo por part/idioma e `SPACE`/`TEXT_U3000`;
- `apps/ff13/frontend/src/lib/ffx/leading-padding.test.ts`,
  `plain-text.test.ts`, `translated-text.test.ts` e
  `game-version`/`save-all` do shared.
