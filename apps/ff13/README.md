# Pulse — FINAL FANTASY XIII Trilogy Resources Editor

<p align="center">
  <img src="docs/imagens/logo_us.png" alt="FINAL FANTASY XIII Trilogy">
</p>

Editor de recursos da trilogia FINAL FANTASY XIII (FINAL FANTASY XIII,
FINAL FANTASY XIII-2 e LIGHTNING RETURNS: FINAL FANTASY XIII): leitura e
edição dos textos `.ztr` (inclusive dentro de containers WPD), navegação e
inserção no filelist/white bin, edição de imagens IMGB/GTEX e telas de UI
`.ykd`, além de exportação/importação de traduções em JSON, `.strings`, CSV,
XLSX e PO.

Construído em Go + [Wails v3](https://wails.io/) com frontend React 19 +
Vite + Tailwind 4 em WebView nativo — binário único, sem navegador embutido.

Versão atual do app: **1.3.0**.

## Como funciona

Os dados do jogo são lidos da instalação original (filelists + white bins,
ou da árvore extraída em `data/`) e nunca são alterados no lugar no uso
normal. Toda gravação — texto editado, imagens importadas, artefatos de
exportação — vai para a raiz de mods configurada, com layout por plataforma:

- Steam (PC), PS3 e Xbox 360: `<app>/data/<plataforma>/partN` para os dados
  extraídos e `<mods>/<plataforma>/partN[_<sigla>]` para os mods, com
  complemento compartilhado em `data/common/partN`;
- os textos e imagens seguem a **variante de áudio** da part (`u`/`c` no
  FFXIII e FFXIII-2; `a`/`v` no LRFFXIII no Steam e `u` no PS3/Xbox 360), em
  `mods/<plataforma>/partN_<sigla>`, `mods/translated/text/<part>_<sigla>`,
  `mods/translated/images/<part>_<sigla>` e
  `mods/exports/images/<part>[_<sigla>]`;
- os artefatos de texto vão para a pasta única `<mods>/exports`, com a
  plataforma no nome do arquivo; exportações apontadas vão ao lado do
  binário de origem;
- **exceção explícita**: a ação **Inserir** no filelist (import por nó, lote
  ou imagem) anexa os binários ao white bin e reaponta os índices da
  instalação configurada. Isso é reversível por **Reverter inserções**, que
  usa o ledger `filelist-inserts.dat` e os backups em
  `mods/<plataforma>/partN_<sigla>/.filelist-backup/`.

Cada jogo da trilogia tem seus próprios nomes de filelist e regras de
pareamento (`white_data` no FFXIII, `alba_data` no FFXIII-2, `weiss_data` no
LRFFXIII; recursos multi-disco no Xbox 360). Cada jogo tem sua própria árvore,
seus tipos de texto e suas regras de estado:

- **FFXIII** (`part1`): `ac`, `resident`, `zone` e `event`; índices de zona
  são embutidos nos white bins globais e aparecem no nó **Zone**;
- **FFXIII-2** (`part2`): `ac`, `resident`, `zone` e `event`, com índices
  criptografados (V2) e patches em `udp/`;
- **LRFFXIII** (`part3`): `resident`, `zone`, `event` e `scenario`; o
  `scenario` mora em container WPD com o `.ztr` dentro.

Os codecs oficiais (portes Go) ficam em `internal/families/white/codecs/`:
`ztr` + `ztr/encoding`, `wpd`, `filelist`, `whitebin`, `imgb/core`,
`imgb/fs` e `ykd`, com o serviço de domínio em
`internal/families/white/service/`.

## Recursos

- **Plataformas**: Steam/PC (`win32`), PS3 e Xbox 360.
  Troca de plataforma sem reabrir o app; detecção automática da instalação
  Steam pelos App IDs 292120 (FFXIII), 292140 (FFXIII-2) e 345350
  (LRFFXIII).
- **Três abas de versão**: FFXIII, FFXIII-2 e LRFFXIII, cada uma com árvore,
  filelists, tipos de texto e imagens próprios.
- **Texto ZTR**: leitura e gravação byte-exata do formato do jogo (BE
  comprimido), com leitura das variantes little-endian de tradução; suporte
  a textos soltos (`*.ztr`) e registros `.ztr` dentro de containers WPD
  (kind `scenario` do LR).
- **Encoding por idioma**: codec próprio por codepage do jogo (Shift-JIS,
  Big5 e EUC-KR) — `us`, `jp`, `fr`, `gr`, `it`, `sp`, `ch`, `kr` e as
  traduções comunitárias `ck`, `uk`, `ru` como referência — com tags de
  par `{CLASSE:B1:B2:NOME}`, glifos, PUA e round-trip estável
  texto ↔ bytes.
- **Unidades de texto**: cada unidade agrupa os `.ztr` de um mesmo nome-base
  por idioma (`txtres_us.ztr`, `txtres_jp.ztr`, ...); a árvore mostra a
  unidade e os atalhos de áudio/ztr, com os outros idiomas como referências
  somente-leitura no editor.
- **Filelist/white bin**: leitura dos índices reais da instalação
  (inclusive índices de zona embutidos e cadeias de índices embutidos),
  validação de instalação, navegação por árvore, extração de binários para
  `data/` (com baseline pristine quando há inserções), importação por nó e
  inserção no filelist com append alinhado a 2048 bytes, ledger gob e
  restauração (fast path ou por linha quando há mods externos).
- **Áudio e disco**: variantes `u`/`c` (partes 1 e 2), `a`/`v` (LR no Steam e
  Xbox 360) e `u` (LR no PS3), com siglas extras `e`/`j` resolvidas pela
  descoberta da instalação e refletidas em chaves, nomes de artefatos, pastas
  de mods e fontes de importação; instalações multi-disco do Xbox 360 (FFXIII
  com Disc 1–3) resolvidas a partir da pasta que contém os discos.
- **Imagens IMGB/GTEX**: prévia PNG, exportação/importação em DDS e PNG de
  containers WPD e TRB (`xgr`, `xfv`, `trb`, `wpd`, `bin`, `wdb`, `xwb`,
  `xwp`, `grs`), faces residentes do GUI e arquivos diretos `.dds`/`.png`;
  validação de formato/dimensões/mipmaps; unswizzle PS3 e tiling/de-tiling
  Xbox 360 no regime suportado; edição de quads UV/pos de `vanm` em `.xfv`.
- **Telas YKD**: prévia 2D das telas `.ykd` (1280×720), edição segura
  in-place da largura/altura/fonte de caixas de texto, retângulo de recorte
  de sprites, vínculos de recursos na aba Animações, recortes de Atlas e
  edição dedicada do `gr_now_loading` (part1/part2).
- **Artefatos de texto v4** com identidade `gtk1` (leitura de v1 a v4):
  JSON, `.strings` (iOS/macOS), CSV, XLSX e PO (gettext). A chave carrega
  part, plataforma, caminho da unidade, variante de áudio, ordem, XXH64 do
  conteúdo e o ID bruto do ZTR.
- **Exportação multi-escopo**: várias parts, plataformas e idiomas de áudio
  em uma chamada, um artefato por kind, com dedupe de plataforma sempre
  aplicado e dedupe de conteúdo opcional. Os itens de menu Exportar/Importar
  multi-escopo e os chips da janela só ficam disponíveis com fonte de texto
  validada na plataforma (pasta do jogo validada ou `data/` com unidades de
  texto); erros de leitura de filelist/white bin/ZTR são reportados com o
  motivo real.
- **Exportação de texto apontado**: exporta cada `.ztr`/`.wpd`/`.bin`
  apontado ao lado do próprio arquivo.
- **Separar e unir artefatos**: divide um `_all` em um artefato por arquivo
  interno e remonta vários artefatos em um `_all`.
- **Dedupe e resolução**: `Substituir repetidos por hash` e `Resolver hashes`
  em artefatos com refs `$hash` (JSON/Strings/CSV/XLSX; PO não se aplica),
  com política de versão (v2/v3 preservados, v1 sobe para v4).
- **Conversor de artefatos**: converte artefatos avulsos em lote para a
  gramática atual (v4/`gtk1`) e entre formatos suportados.
- **Importação de texto**: arquivo único, lote de `mods/` (binários,
  `mods/translated/text` e `mods/translated/images`) e por nó do filelist,
  com prévia, validação de chaves e lint de tags (pares válidos no
  destino, cor com reset, itálico pareado, sem LF/CR cru), opção de pular
  linhas idênticas e destinos independentes **Converter** (`mods/`) e
  **Inserir** (filelist).
- **Importação de imagens**: lote de `mods/translated/images/<part>[_<sigla>]`
  (caminho do container + nome do registro), DDS avulso na imagem aberta e
  binário pronto (par tabela + `.imgb`) por nó; par completo copiado para
  `mods/` quando gravado.
- **Popular dados**: materializa a árvore pristine em `data/<plataforma>/partN`
  a partir das listas congeladas embutidas por (plataforma, part), com
  divisão `data/common/partN` calculada em runtime, hash conferido na fonte
  e no destino e escrita atômica.
- **Editor de texto** baseado em TipTap com tags do jogo, autocomplete do
  catálogo do idioma, proteção de tags calculadas, padding de tela e busca
  local no arquivo.
- **Interface desktop**: menu nativo (Arquivo, Imagens, Texto, Ajuda),
  janelas filhas, atalhos, janela de logs em tempo real, tema claro/escuro,
  banner de atualização, instância única e presença para o launcher.
- **Linux**: builds `.deb`, `.rpm`, AppImage e portátil; dados no home do
  usuário quando o executável é somente leitura.
- **Auto-update**: verifica releases no GitHub, valida `SHA256SUMS` e
  atualiza o executável (assets `pulse-*`; AppImage/portátil no Linux,
  portátil no Windows).
- **Janela de logs**: histórico da sessão e operações estruturadas (import,
  export, aplicar texto, imagens, filelist, YKD) em tempo real.

## Documentação

A documentação de formatos, fluxos e interface está em
[docs/README.md](docs/README.md). Índice rápido:

- [Índice da documentação](docs/README.md)
- [Plataformas, áudio e layout de dados](docs/plataformas.md)
- [Encoding do texto (ZTR)](docs/encoding.md)
- [Container `.ztr`](docs/formatos/ztr.md)
- [Container `.wpd`](docs/formatos/wpd.md)
- [Filelist](docs/formatos/filelist.md)
- [White bin](docs/formatos/whitebin.md)
- [Imagens IMGB/GTEX/DDS e quads](docs/formatos/imgb.md)
- [Telas `.ykd`](docs/formatos/ykd.md)
- [Exportação JSON / Strings](docs/formatos/exportacao-json-strings.md)
- [Exportação CSV / XLSX](docs/formatos/exportacao-csv-xlsx.md)
- [Exportação PO](docs/formatos/exportacao-po.md)
- [Interface](docs/frontend/interface.md)
- [Editor de texto](docs/frontend/editor-de-texto.md)
- [Auto-update](docs/updater.md)
- [Janela de logs](docs/janela-de-logs.md)
- [Changelog do Pulse](docs/changelog.md)

## Requisitos

- Go 1.27+
- [Wails CLI v3](https://v3alpha.wails.io/guides/cli/) (`wails3`)
- [Bun](https://bun.sh) ≥ 1.4 — único gerenciador do frontend
- [go-task](https://taskfile.dev/) (`task`)

Rode os comandos a partir da raiz do repositório (`ff-resources`).

## Desenvolvimento

```powershell
task install        # instala dependências dos frontends com Bun
task dev:ff13       # app completo em modo dev (backend Go + frontend com HMR)
task run:server:ff13 # sobe o modo servidor em http://localhost:9246
```

O Vite usa a porta `9245` em modo dev. No modo servidor os bindings são
servidos por HTTP em `http://localhost:9246`, sem janela nativa; recursos que
dependem da GUI (como o auto-update) ficam indisponíveis nesse modo.

## Build e verificações

```powershell
task build:ff13      # gera apps/ff13/bin/pulse.exe (usar depois da última alteração)
task compile         # confere erros de compilação Go (não gera binário de uso)
task test            # go test ./... (testes Go)
task test:ff13       # testes Vitest do frontend FF13
task check:ff13      # Biome + Oxlint + tsrs do frontend FF13
task --dir apps/ff13 test:e2e   # e2e do catálogo de tags
task build:linux:ff13   # build Linux via Docker -> apps/ff13/bin/pulse
task package:linux:ff13 # pacotes Linux (.deb, .rpm, AppImage, portátil)
```

Os testes Go cobrem o round-trip byte a byte dos codecs (ZTR comprimido/não
comprimido, filelist/criptografia, WPD, IMGB/GTEX, YKD), a inserção e o
restore em filelist/white bin, a importação/exportação de texto e imagens, o
populate e os fluxos de UI. Testes que dependem de dados do jogo pulam
quando não há fixture disponível; nenhum binário do jogo é versionado.

## Releases

Os releases ficam em
<https://github.com/wandersonareis/ff-resources/releases>. Os assets do Pulse
seguem o padrão:

- `pulse-<train>-portable-windows-amd64.zip` — contém `pulse.exe`
- `pulse-<train>-linux-amd64.deb`
- `pulse-<train>-linux-amd64.rpm`
- `pulse-<train>-linux-amd64.AppImage`
- `pulse-<train>-portable-linux-amd64.zip`
- `SHA256SUMS` — digests SHA-256 dos assets

O build injeta a versão do release train (`VERSION` na raiz) e a versão do
app (`apps/ff13/VERSION`) via `-ldflags`; a publicação do Pulse é feita pela
task `task release:ff13`.

## Licença

GPL-3.0-only — ver o arquivo `LICENSE` na raiz do repositório.

## Aviso legal

FINAL FANTASY XIII, FINAL FANTASY XIII-2 e LIGHTNING RETURNS: FINAL FANTASY
XIII são marcas da Square Enix. Este projeto é uma ferramenta não oficial de
edição e não distribui arquivos do jogo nem é afiliado à Square Enix.
