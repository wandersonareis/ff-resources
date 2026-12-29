# Documentação do Pulse (FF13)

Este diretório documenta os formatos de arquivo, os artefatos de texto, a
interface e os subsistemas do app FF13 (Pulse) — o editor de recursos da
trilogia FINAL FANTASY XIII (FFXIII, FFXIII-2 e LRFFXIII). Cada página de
formato descreve o **layout binário** e as **funções principais** do pacote Go
correspondente.

Os documentos descrevem apenas o app FF13. O changelog do app fica em
[changelog.md](changelog.md), e as regras do monorepo (build, release e
testes) estão nos documentos da raiz.

## Índice

### Formatos de arquivo

| Formato | Arquivo | Conteúdo |
|---|---|---|
| Texto ZTR (`.ztr`) | [ztr.md](formatos/ztr.md) | Dicionário de linhas (IDs + bytes no charset do jogo), BE comprimido e LE de tradução |
| Container WPD (`.wpd`/`.bin`) | [wpd.md](formatos/wpd.md) | Header BE, tabela de registros de 32 bytes e dados; usado por texto e imagens |
| Filelist | [filelist.md](formatos/filelist.md) | Índice caminho → setor/tamanho, criptografia V2, entradas V1/V2 e inserção |
| White bin | [whitebin.md](formatos/whitebin.md) | Container de arquivos referenciado pelo filelist: extração e append a 2048 bytes |
| Imagens IMGB/GTEX (`.imgb`, `.xgr`, `.xfv`, `.trb`, …) | [imgb.md](formatos/imgb.md) | Texturas GTEX/DDS, containers WPD/TRB, PS3 swizzle, X360 tiling e quads `vanm` |
| Tela de UI YKD (`.ykd`) | [ykd.md](formatos/ykd.md) | Grafo 2D de blocos, animações, sprites e edição in-place segura |

### Artefatos de texto

| Formato | Arquivo | Conteúdo |
|---|---|---|
| Exportação JSON / Strings (`.json` / `.strings`) | [exportacao-json-strings.md](formatos/exportacao-json-strings.md) | Artefatos v4 com chave `gtk1`, dedup `$hash`, round-trip |
| Exportação CSV / XLSX (`.csv` / `.xlsx`) | [exportacao-csv-xlsx.md](formatos/exportacao-csv-xlsx.md) | Tabela de tradução externa: colunas, dedup `$hash`, proteção de metadata |
| Exportação / importação PO (`.po`) | [exportacao-po.md](formatos/exportacao-po.md) | Intercâmbio com CAT: msgid/msgstr do slot fonte, metadados em `#. import:`, referências dos outros idiomas |

Os artefatos de texto atuais usam `format_version=4` e a chave `gtk1` como
identidade da linha; a leitura aceita as versões v1, v2, v3 e v4.

### Plataformas, encoding e interface

| Assunto | Arquivo |
|---|---|
| Plataformas, partes, áudio, layout de dados/mods e populate | [plataformas.md](plataformas.md) |
| Encoding do texto, tags e catálogo do editor | [encoding.md](encoding.md) |
| Interface, árvore, tabela, exportação, importação, menu e atalhos | [frontend/interface.md](frontend/interface.md) |
| Editor de texto, tags, proteção e busca | [frontend/editor-de-texto.md](frontend/editor-de-texto.md) |
| Auto-update, releases e versão do app | [updater.md](updater.md) |
| Janela de logs, operações e arquivo de log | [janela-de-logs.md](janela-de-logs.md) |
| Changelog do Pulse | [changelog.md](changelog.md) |

## Pacotes atuais

| Pacote | Papel |
|---|---|
| `internal/families/white/codecs/ztr` | Container `.ztr`: header BE, chunks de dicionário, line info, LE e compressão |
| `internal/families/white/codecs/ztr/encoding` (e `tags`) | Codec de texto por jogo/codepage, tags de par, glifos e paleta |
| `internal/families/white/codecs/wpd` | Container WPD (header BE, registros de 32 bytes, leitura parcial) |
| `internal/families/white/codecs/filelist` | Parser/escritor do filelist, criptografia V2, JSON/texto e operações de inserção |
| `internal/families/white/codecs/whitebin` | Extração/append de arquivos no white bin e `ReaderCache` |
| `internal/families/white/codecs/imgb/core` e `imgb/fs` | GTEX/DDS, containers WPD/TRB, PS3/X360 e repack de IMGB |
| `internal/families/white/codecs/ykd` | Parser do `.ykd` (header, blocos, animações, recursos e escrita in-place) |
| `internal/families/white/imagery` | Decodificação DDS→PNG e leitura de header DDS |
| `internal/families/white/contentvalidation` | Comparação de conteúdo de texto (multiset de chaves) e imagens (formato/dimensões/mips) |
| `internal/families/white/insertledger` | Ledger gob das inserções no filelist/white bin (magic, versão, checksum) |
| `internal/families/white/languages` | Catálogo de idiomas da trilogia (`us`, `jp`, ..., `ck`, `uk`, `ru`) |
| `internal/families/white/profile/appconfig` | Config local `ff13.config.json` (raízes por part/plataforma, plataforma, idiomas, layout) |
| `internal/families/white/profile/common` | Plataforma, `Env` explícito, DTOs do filelist/YKD/busca/import e `ArtifactPlatform` |
| `internal/families/white/profile/config` | Resolução de raízes `data`/`mods`, parts, discos, sessão de config e `ExportsRoot` |
| `internal/families/white/profile/parts` | Particularidades de `part1`/`part2`/`part3` (diretórios, pares, siglas, kinds, `TextAsset`) |
| `internal/families/white/service/core` | Unidades de texto, `TextUnit`, codecs por idioma, `ImageRef`, índices e invalidação |
| `internal/families/white/service/filelist` | Descoberta de índices (disco + embutidos), árvore, baseline, inserção/restore, extração, populate |
| `internal/families/white/service/text` | Unidades de texto, coleção de `data/`, import/export de artefatos, import em lote, lint e busca |
| `internal/families/white/service/images` | Imagens/containers, import/export de DDS, apontados, quads XFV e YKD |
| `internal/families/white/service/export` | Export por kind/unidade, export multi-escopo e disponibilidade de plataforma |
| `internal/families/white/service/catalog` | Catálogo de tags do editor por part/idioma |
| `internal/families/white/service/artifact` | Dedupe/dupe de artefato avulso e prefixos de saída |
| `internal/families/white/service/servicetest` | Apoio aos testes (raízes de fixture, timeout de temp dir no Windows) |
| `internal/families/white/textsearch` | Dobra de caixa/acento e snippets da busca de texto |
| `internal/families/white/titles/ff13` | Perfis de título (part1/part2/part3) da família White |
| `internal/shared/artifact` (e subpacotes `json`/`strings`/`csv`/`xlsx`/`po`/`tabular`) | Formatters v4, naming canônico, conversão, split/join e dedupe |
| `internal/shared/textkey` | Gramática `gtk1`, pool de conteúdo v2 e dedupe de plataforma v1 |
| `internal/shared/dto`, `hash`, `logging`, `progress`, `populate`, `textlint`, `modslayout` | DTO, hash, logs, progresso, populate, lint e layout de export |
| `internal/platform/{appupdater,appwindows,uilog,steam,explorer,nativedialog,...}` | Plataforma: updater, janelas, logs de UI, Steam, diálogos |
| `apps/ff13/backend/{service,menu,dialog}` | Bindings Wails, serviços expostos e menu nativo |

## Convenções gerais

- Endianness varia por formato: o `.ztr` do jogo é **big-endian** (a variante
  little-endian de tradução é leitura/alternativa); o header do **WPD** é
  big-endian e o payload `.ykd` que ele carrega é little-endian; no
  **filelist**, as tabelas/entradas do corpo são little-endian, o tamanho do
  corpo criptografado é big-endian e a tag de criptografia é little-endian.
  Os codecs isolam essas regras; o serviço trata tudo como DTO.
- Textos do jogo usam o **charset do idioma** em `ztr/encoding`
  (Shift-JIS, Big5, EUC-KR), com tags de par `{CLASSE:B1:B2[:NOME]}` em que
  os bytes são autoritativos — a conversão é feita em
  `internal/families/white/codecs/ztr/encoding` (`DecodeLine`/`EncodeLine`).
- O texto flui pela app como DTO (`internal/shared/dto`): os codecs leem e
  escrevem binário; o `service/core` resolve unidades e aplica textos; os
  formatters (`internal/shared/artifact` e subpacotes) serializam
  JSON/`.strings`/CSV/XLSX/PO.
- O app nunca grava na árvore do jogo no uso normal: edições vão para
  `<mods>/<plataforma>/...`, traduções para `<mods>/translated/...` e
  exportações para `<mods>/exports/...` (ou ao lado do binário, no fluxo
  apontado). A única operação que modifica a instalação é a ação explícita
  **Inserir** no filelist, com trilha de reversão no ledger gob.
- A **variante de áudio** (`u`/`c` no part1/part2; `a`/`v` no part3 PC) é
  parte da identidade: aparece no prefixo da `Metadata.Key`
  (`part1_u/<unidade>`), no nome do artefato e nas pastas de mods
  (`mods/<plataforma>/partN_<sigla>`). O caminho neutro `<partN>` existe
  apenas como leitura de legado e nunca é criado por fluxos novos.

## Outros guias

- [plataformas.md](plataformas.md) — Steam/PS3/Xbox 360, parts, áudio,
  multi-disco, layout de dados/mods, `ff13.config.json`, variáveis de
  ambiente e populate por lista congelada.
- [formatos/ykd.md](formatos/ykd.md) — documento completo do editor de telas
  `.ykd` (o mesmo conteúdo de `docs/ykd.md` na raiz do monorepo).
- [updater.md](updater.md) — contrato de release/build do updater para o
  Pulse (`pulse-*`, `SHA256SUMS`, versão train × app).
- [janela-de-logs.md](janela-de-logs.md) — o que a janela registra, o
  formato dos eventos e as regras de privacidade.
