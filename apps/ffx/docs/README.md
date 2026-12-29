# Documentação do Spira (FFX)

Este diretório documenta os formatos de arquivo, os artefatos de texto, a
interface e os subsistemas do app FFX (Spira) — o editor de recursos de
FINAL FANTASY X / X-2 HD Remaster. Cada página de formato descreve o
**layout binário** e as **funções principais** do pacote Go correspondente.

Os documentos descrevem apenas o app FFX. O changelog do app fica em
[changelog.md](changelog.md).

## Índice

### Formatos de arquivo

| Formato | Arquivo | Conteúdo |
|---|---|---|
| Eventos (`event/obj_ps3/*.bin`) | [eventos.md](formatos/eventos.md) | Bloco de ponteiros + bloco de texto no mesmo arquivo |
| Textos de sistema (`battle/kernel/*.bin`) | [textos-objetos.md](formatos/textos-objetos.md) | Header + bloco de dados + bloco de texto separados |
| Tabelas de evento (`btl`/`cloud`/`tutorial`) | [tabelas-evento.md](formatos/tabelas-evento.md) | Mesma tabela de strings dos eventos |
| Painel de ajuda (`.sps2`) | [ajuda-sps2.md](formatos/ajuda-sps2.md) | Header + tabela de ponteiros u32 + segmentos |
| Dicionário de macros (`macrodic.dcp`) | [dicionario-macros.md](formatos/dicionario-macros.md) | Tabela de 16 offsets de chunk + chunks |
| Loc kit (`ffx_loc_kit_*.bin`) | [lockit.md](formatos/lockit.md) | Registros CRLF com charset do jogo e UTF-8 no mesmo arquivo |
| Container `.vbf` | [vbf.md](formatos/vbf.md) | Container leitura-only (Steam e NSW) com índice e blocos |
| Texturas `.dds.phyre` | [texturas-phyre.md](formatos/texturas-phyre.md) | Containers Phyre DX11 (Steam), GCM (PS3), GNM (PS4) e NVN (Switch) |

### Artefatos de texto

| Formato | Arquivo | Conteúdo |
|---|---|---|
| Exportação JSON / Strings (`.json` / `.strings`) | [exportacao-json-strings.md](formatos/exportacao-json-strings.md) | Artefatos v4 com chave `gtk1`, dedup `$hash`, round-trip |
| Exportação CSV / XLSX (`.csv` / `.xlsx`) | [exportacao-csv-xlsx.md](formatos/exportacao-csv-xlsx.md) | Tabela de tradução externa: colunas, dedup `$hash`, proteção de metadata |
| Exportação / importação PO (`.po`) | [exportacao-po.md](formatos/exportacao-po.md) | Intercâmbio com CAT: msgid/msgstr do slot `us`, metadados em `#. import:`, referências dos outros idiomas |

Os artefatos de texto atuais usam `format_version=4` e a chave `gtk1` como
identidade da linha; a leitura aceita as versões v1, v2, v3 e v4.

### Interface e fluxos

| Assunto | Arquivo |
|---|---|
| Interface, abas, busca, exportação, importação, menu e atalhos | [frontend/interface.md](frontend/interface.md) |
| Editor de texto, tags, proteção e poda de órfãos | [frontend/editor-de-texto.md](frontend/editor-de-texto.md) |
| Auto-update, releases e versão do app | [updater.md](updater.md) |
| Janela de logs e narrativa de operações | [janela-de-logs.md](janela-de-logs.md) |
| Changelog do Spira | [changelog.md](changelog.md) |

## Motor compartilhado

O cálculo de ponteiros de string table é **um só motor** para todos os
formatos de objetos textuais — a lógica é a mesma: um bloco de texto e o
comprimento do texto geram o valor dos ponteiros. Documentado em
[motor-strings.md](motor-strings.md)
(`internal/families/ffx/codecs/strings`).

## Encoding do texto

A conversão texto ↔ bytes do jogo — charset por idioma, comandos de
controle e o **round-trip estável** (extrair → importar → exportar devolve
o mesmo texto, inclusive CJK) — é documentada em
[encoding.md](encoding.md)
(`internal/families/ffx/codecs/{converter,encoding,reader}`).

## Pacotes atuais

| Pacote | Papel |
|---|---|
| `internal/families/ffx/codecs/event` | Eventos (`events`, `obj_ps3`) |
| `internal/families/ffx/codecs/eventtable` | Tabelas de evento (`battletext`, `cloud`, `tutorial`) |
| `internal/families/ffx/codecs/objectsfile` | Objetos de sistema e `chunkmap` (schemas FFX, FFX-2 e Last Mission) |
| `internal/families/ffx/codecs/helpfile` | Painel de ajuda `.sps2` |
| `internal/families/ffx/codecs/macrodic` | Dicionário de macros `macrodic.dcp` |
| `internal/families/ffx/codecs/lockit` | Loc Kit |
| `internal/families/ffx/codecs/vbf` | Container `.vbf` (Steam e NSW) |
| `internal/families/ffx/codecs/ddsphyre` e `gcm` | Texturas Phyre (DX11, GCM, GNM, NVN) |
| `internal/families/ffx/codecs/strings` | Motor de string table e status de ponteiros |
| `internal/families/ffx/codecs/converter`, `encoding`, `reader` | Conversão texto ↔ bytes e leitura |
| `internal/families/ffx/builders` | Dedupe, resolução, projeção de exportação e aplicação de tabelas |
| `internal/families/ffx/service` | Serviços de domínio: exportação multi-escopo, imagens, PSARC, VBF, poda, logs de importação |
| `internal/families/ffx/appcore` | Detecção de artefatos, exportação/importação e regras do app |
| `internal/families/ffx/profile/common` | Perfil FFX, `gtk1`, plataformas, layout de mods e `RecordWrites` |
| `internal/shared/artifact` (formatters) e subpacotes | JSON, Strings, CSV, XLSX, PO e tabelas compartilhadas (v1–v4) |
| `internal/shared/dto` | DTO de coleção, metadados e rows |
| `internal/shared/textkey` | Gramática e parser da chave `gtk1` |
| `internal/platform/{appupdater,appwindows,psarc,uilog,...}` | Plataforma: updater, janelas, PSARC, logs |
| `apps/ffx/backend/{service,menu}` | Bindings Wails, serviços expostos e menu nativo |

## Convenções gerais

- Todos os inteiros são **little-endian**, exceto headers de formatos de
  console específicos (GCM é big-endian; GNM/NVN seguem seus headers LE).
- Textos do jogo usam o **charset customizado** por idioma
  (`internal/families/ffx/codecs/encoding`), não ASCII/UTF-8 direto — a
  conversão é feita em `internal/families/ffx/codecs/converter`
  (`StringToBytes` / `BytesToString`).
- O texto flui pela app como DTO (`internal/shared/dto`): os codecs leem e
  escrevem binário; os builders (`internal/families/ffx/builders`) montam e
  aplicam o DTO; os formatters (`internal/shared/artifact` e subpacotes)
  serializam JSON/`.strings`/CSV/XLSX/PO.
- Edições são sempre salvas na pasta de mods (layout por plataforma:
  `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}`, e NSW em
  `<mods>/nsw/<TITLE_ID>/romfs/...`), nunca em `data/`.
- Exportações vão para `<mods>/exports` (pasta única global; a plataforma
  entra no nome do arquivo de texto, não em subpasta) e o repack de PSARC
  para `<mods>/repack/<plataforma>`.
- Artefatos de texto gravam `format_version=4` com chave `gtk1`; a leitura
  aceita v1–v4.

## Outros guias

- [Auto-update](updater.md) — contrato de release/build do updater (assets
  `spira-*`, `SHA256SUMS`, versão train × app, janela de update).
- [Janela de logs](janela-de-logs.md) — o que a janela registra por
  operação, o contrato das linhas de arquivo e as regras para mexer no
  assunto.
