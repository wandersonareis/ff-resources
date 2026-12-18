# Plano: tela "Exportar texto" do appmenu (+ visualizador read-only)

**Estado:** planejado e acordado; **plataforma EXCLUSIVA** no FFX e no FF13
(a fusão de plataformas fica documented em `docs/ff13-ztr-chaves.md`, sessão
própria). Implementação em fases, com build verde a cada fatia.
**Origem:** o menu nativo nasceu para **arquivos avulsos** (sem a hierarquia do
app). O export de texto do appmenu ganhou *kinds* lendo do data do app (FF13),
duplicando o export da árvore. A tela **centraliza** o export e **elimina** os
submenus de versão/kind/formato.

## 1. Decisões acordadas

| Tema | Decisão |
|---|---|
| Menu | Entrada única `Texto ▸ Exportar texto…` → janela `/w/#text-export`. Acaba com os submenus de part/kind/formato. |
| Abas | **Avulso** (padrão — honra a origem do menu) + **Data** (secundária). |
| Avulso — entrada | Seleção **multi one-shot** de arquivos (sem "adicionar mais"; re-selecionar substitui) **ou** busca em **pasta** (recursiva, todos os níveis). |
| Avulso — kinds | **Não há** kinds na aba Avulso (exporta tudo que foi selecionado/encontrado). |
| Avulso — versão | **Sem** seletor de versão ("aqui não há diferença entre versões"); o FFX auto-detecta a versão *por arquivo* só para decodificar. |
| Data — versão | **Botões liga/desliga** por versão (FFX: `FFX`/`FFX-2`; FF13: `FFXIII`/`FFXIII-2`/`LRFFXIII`). |
| Data — kinds | **Checkbox** por família de texto. |
| Data — plataforma | **Seletor exclusivo** (seleção única): FF13 `steam`/`ps3`/`x360`; FFX as suas. |
| Dedupe | **Checkbox nas duas abas.** Padrão **LIGADO** na aba Data; **DESLIGADO** na aba Avulso. |
| Saída avulso | **Um artefato por arquivo-fonte**, nome canônico **ao lado de cada arquivo**. |
| Viewer | Duplo clique → visualizador **somente leitura** (FFX = texto; FF13 = `chave ║ valor`), sem dedupe/hash. |
| Colisão de chaves | Validação de unicidade quando há **fusão** (Data com ≥2 versões; Avulso com dedupe ligado). |

## 2. Estrutura da tela

### Aba AVULSO (padrão)
- **Selecionar arquivos** (multi, one-shot): FF13 `.ztr`/`.wpd`/`.bin`; FFX
  `.bin`/`.dcp`/`.sps2`/`.msb`.
- **Selecionar pasta** → busca **recursiva** pelos formatos compatíveis → alimenta a **mesma lista**.
- Lista: nome, caminho, kind detectado (informativo), tamanho. **Duplo clique → viewer.**
- **Dedupe** (checkbox, padrão OFF) + ícone de help (tooltip: *"Dedupe ligado
  cria um único artefato com todos os textos, na pasta `export/` dentro da
  pasta apontada"*).
  - **OFF** → um artefato por binário: `<nome do binário>.<ext>` ao lado de cada um.
  - **ON** → um artefato único `<jogos>_games_text_<plat>.<ext>` em `<pasta>/export/`.

### Aba DATA (secundária)
- **Versões** (botões liga/desliga) + **kinds** (checkbox) + **plataforma**
  (seletor exclusivo) + origem `data`|`filelist` + formato.
- **Dedupe** (checkbox, padrão ON).
  - **ON** → artefato **único** com todos os jogos + todos os kinds (nome máximo).
  - **OFF** → **um artefato por kind** `<jogos>_<kind>_<plat>.<ext>` (versões fundidas dentro do kind).
- Exporta via `exportArtifactBatch` (já existe nos dois apps).

## 3. Nomes (maiúsculas — *case* para destaque)

Tokens de **jogo**: `FFX` · `FFX2` · `FF13` · `FF132` (FFXIII-2) · `LRFF13`.
Tokens de **kind** (FF13): `AC` · `RESIDENT` · `ZONE` · `EVENT` · `SCENARIO`;
(FFX): `EVENTS` · `OBJECTS` · `MACRO` · `LOCKIT` · `HELP` · `BATTLETXT` ·
`CLOUD` · `TUTORIAL` · `MENU`.

| Contexto | Formato | Exemplo |
|---|---|---|
| Data, por kind (dedupe OFF) | `<JOGOS>_<KIND>_<PLAT>.<ext>` | `FF13_FF132_AC_STEAM.strings` |
| Data, único (dedupe ON) | `<TODOS_JOGOS>_<TODOS_KINDS>_<PLAT>.<ext>` | `FF13_FF132_LRFF13_AC_RESIDENT_ZONE_EVENT_SCENARIO_STEAM.json` |
| Avulso, dedupe ON | `<JOGOS>_games_text_<PLAT>.<ext>` | `FF13_games_text_PS3.strings` |
| Avulso, dedupe OFF | `<nome do binário>.<ext>` | `txtres_us.strings` |

> `_<PLAT>` entra por segurança: a plataforma é exclusiva e a aba Data grava na
> pasta `exports/` canônica — sem o token, exportar steam e depois x360 geraria
> o mesmo nome com conteúdo diferente (colisão em disco). O FFX avulso
> (dedupe OFF) usa o nome do próprio binário (já semântico); no FF13 tudo é
> `txtres_XX`, então o nome coletivo usa o jogo.

## 4. Visualizador de texto (read-only)

- Duplo clique num arquivo da lista → viewer somente-leitura.
- **FF13:** `chave ║ valor` (ID ║ texto; o `.ztr` já é par ID→texto),
  monoespaçado/duas colunas.
- **FFX:** texto das rows decodificadas — render **puro** (não usa o
  `GameTextView`, que formata tags em HTML; "texto puro" pede render simples).
- **Sem dedupe, sem hash, sem resolver `$hash`.**
- Backend `previewPointedText(path)`; frontend casca nova `PointedTextViewer`
  (compartilhada). Reusado pela futura tela de import.

## 5. Backend (superfície nova — `GameApi` opcional, padrão image-extract)

- `selectPointedTextFiles(): string[]` — multi one-shot.
- `searchPointedTextFolder(dir): PointedTextFile[]` — walk recursivo + filtro
  de extensão (precedente `ListTextArtifactsRecursive`/`WalkTranslatedDDS`).
- `previewPointedText(path): PointedTextPreview` — conteúdo do viewer.
- `exportPointedText(paths, format, outDir?, options): PointedTextResult` —
  FFX embrulha `appcore.ExportText` (já avulso, `Kind:""` = aceita detecção);
  **FF13 ganha o caminho de export apontado** (bytes → `ztr.Read`/`wpd.Read` →
  `Collection` → `writeArtifact`), hoje inexistente.
- Aba Data: reusa `exportArtifact`/`exportArtifactBatch` (sem API nova).
- **Validação de colisão de chaves** (utilitário compartilhado) na montagem da
  `Collection` quando há fusão; desfecho no modal `OperationResult`.

## 6. Frontend (wiring — réplica do par image-extract/import)

1. Spec `"text-export"` em `internal/platform/appwindows/appwindows.go`.
2. Item `Texto ▸ Exportar texto…` → `appwindows.Open("text-export")` (nos dois `backend/menu`).
3. Entrada `WINDOWS` nos dois `window-host.tsx` + alias em `vite-aliases.mjs` e nos `tsconfig.json`.
4. Conteúdo compartilhado `frontend/shared/src/components/appmenu/text-export-window.tsx` + hook `use-text-export.ts` (+ `PointedTextViewer`).
5. Métodos bound em `apps/*/backend/service` + wire em `apps/*/frontend/src/api.ts`.

## 7. Reuso previsto para a futura tela "Importar texto"

Extrai **agora**, já reusável: *picker one-shot + busca em pasta + lista de
arquivos + casca de abas + visualizador*. A import acrescenta só o específico:
`ImportFormatSelector`(+`soleFormatToSelect`), `ImportDestinationOptions`,
`IssueListDialog`, `previewImport`/`importFile`, `ImportLoadingDialog`.

## 8. Fases

1. **Casca + aba Avulso no FFX** (reusa `ExportText`) + **visualizador**.
2. **FF13**: caminho de export apontado (ztr/wpd) + **busca em pasta** (nos dois apps).
3. **Aba Data** (FF13 preserva o export por kind; FFX paridade) + plataforma exclusiva.
4. **Simplificação do menu** (entrada única) + polish + validação de colisão de chaves.

## 9. Fora de escopo (esta sessão)

- **Fusão de plataformas** (FF13/FFX): ver `docs/ff13-ztr-chaves.md` — exige
  plataforma por entrada no schema, resolução mesmo-chave/conteúdo-diferente,
  import ciente de plataforma e marcação de disponibilidade. **Não** usar a
  chave `.ztr` crua como chave de fusão.
- Tela "Importar texto" (reusa as peças da seção 7).