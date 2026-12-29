# Spira — FINAL FANTASY X and X-2 HD Remaster Resources Editor

Editor de recursos do FINAL FANTASY X / X-2 HD Remaster: extração, tradução,
edição e reimportação dos textos do jogo (eventos, menus, batalha, ajuda,
macros e objetos de sistema), além de imagens PhyreEngine, containers `.vbf`
e PSARC com repack.

Construído em Go + [Wails v3](https://wails.io/) com frontend React 19 +
Vite + Tailwind 4 em WebView nativo — binário único, sem navegador embutido.

Versão atual do app: **1.3.0**.

## Como funciona

Os arquivos do jogo são lidos da árvore original (ou do dump/container
configurado) e nunca são alterados no lugar. Toda gravação — edições de
texto, imagens importadas, artefatos de exportação, repack de PSARC — vai
para a pasta de mods configurada (`ModsLocation`), com layout por
plataforma:

- Steam, PS3 e PS4: `<mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data}`;
- Nintendo Switch: `<mods>/nsw/<TITLE_ID>/romfs/{ffx_ps2,ffx_data,ffx-2_data}`
  (prefixo obrigatório para o jogo/emulador aplicar o arquivo solto);
- traduções compartilhadas em `<mods>/translated`, imagens em
  `<mods>/images`, exportações em `<mods>/exports` e repack de PSARC em
  `<mods>/repack/<plataforma>`.

Cada formato tem seu codec em `internal/families/ffx/codecs/`, com um motor
compartilhado de string table (`internal/families/ffx/codecs/strings`) que
recalcula os ponteiros quando um texto muda de tamanho.

## Recursos

- **Plataformas**: Steam (PC), PS3, PS4 (dump multi-parte `FFX_Data_P1..P13`
  / `FFX-2_Data_P1..P8`) e Nintendo Switch (`romfs` + `.vbf`).
- **Quatro abas de versão**: FFX, FFX Eternal Calm, FFX-2 e FFX-2 Last
  Mission, com árvore, tipos de entrada e imagens próprios de cada versão.
- **Textos**: eventos, objetos de sistema, tabelas de evento, painel de
  ajuda (`.sps2`), dicionário de macros (`macrodic.dcp`) e Loc Kit.
- **Encoding do jogo**: charset customizado por idioma (incluindo CJK
  multi-byte), comandos de controle e round-trip estável extrair → importar
  → exportar.
- **Artefatos de texto v4** com identidade `gtk1` (leitura de v1 a v4):
  JSON, `.strings` (iOS/macOS), CSV, XLSX e PO (gettext).
- **Exportação multi-escopo**: várias versões, plataformas e idiomas em uma
  chamada, com dedupe de conteúdo opcional.
- **Exportação de texto apontado**: exporta apenas os binários alcançados
  pelas edições, e importação apontada gravando em `imported/`.
- **Separar e unir artefatos**: divide um `_all` em um artefato por arquivo
  interno e remonta vários artefatos em um `_all`.
- **Dedupe e resolução**: substitui textos repetidos por `$hash`, resolve
  referências e remove órfãos.
- **Conversor de artefatos**: converte versões antigas para o formato atual
  v4/`gtk1` e entre formatos suportados.
- **Popular dados**: extrai os dados da plataforma ativa e completa a árvore
  de dados local.
- **Imagens**: extração e importação de texturas DDS em containers Phyre
  DX11 (Steam), GCM (PS3), GNM (PS4) e NVN (Switch), com agrupamento de
  cópias idênticas.
- **Containers**: leitura de `.vbf` Steam e NSW; leitura, build e repack de
  PSARC multi-parte.
- **Editor de texto** baseado em TipTap com tags do jogo, autocomplete,
  proteção de tags, busca no arquivo e pré-visualização de alterações.
- **Interface desktop**: menu nativo (Arquivo, Imagens, Texto, Ajuda),
  janelas filhas, atalhos, janela de logs em tempo real, tema claro/escuro e
  banner de atualização.
- **Linux**: builds `.deb`, `.rpm`, AppImage e portátil.
- **Auto-update**: verifica releases no GitHub, valida `SHA256SUMS` e
  atualiza o executável (AppImage/portátil no Linux, portátil no Windows).
- **Janela de logs**: histórico da sessão com ações, arquivos gravados e
  falhas por operação.

## Documentação

A documentação de formatos, fluxos e interface está em
[docs/README.md](docs/README.md). Índice rápido:

- [Índice da documentação](docs/README.md)
- [Motor de string table](docs/motor-strings.md)
- [Encoding do texto](docs/encoding.md)
- [Eventos](docs/formatos/eventos.md)
- [Textos de sistema](docs/formatos/textos-objetos.md)
- [Tabelas de evento FFX-2](docs/formatos/tabelas-evento.md)
- [Painel de ajuda](docs/formatos/ajuda-sps2.md)
- [Dicionário de macros](docs/formatos/dicionario-macros.md)
- [Loc kit](docs/formatos/lockit.md)
- [Container `.vbf`](docs/formatos/vbf.md)
- [Texturas `.dds.phyre`](docs/formatos/texturas-phyre.md)
- [Exportação JSON / Strings](docs/formatos/exportacao-json-strings.md)
- [Exportação CSV / XLSX](docs/formatos/exportacao-csv-xlsx.md)
- [Exportação PO](docs/formatos/exportacao-po.md)
- [Interface](docs/frontend/interface.md)
- [Editor de texto](docs/frontend/editor-de-texto.md)
- [Auto-update](docs/updater.md)
- [Janela de logs](docs/janela-de-logs.md)
- [Changelog do Spira](docs/changelog.md)

## Requisitos

- Go 1.27+
- [Wails CLI v3](https://v3alpha.wails.io/guides/cli/) (`wails3`)
- [Bun](https://bun.sh) ≥ 1.4 — único gerenciador do frontend
- [go-task](https://taskfile.dev/) (`task`)

Rode os comandos a partir da raiz do repositório (`ff-resources`).

## Desenvolvimento

```powershell
task install        # instala dependências dos frontends com Bun
task dev:ffx        # app completo em modo dev (backend Go + frontend com HMR)
task run:server:ffx # sobe o modo servidor em http://localhost:9246
```

O Vite usa a porta `9245` em modo dev. No modo servidor os bindings são
servidos por HTTP em `http://localhost:9246`, sem janela nativa; recursos que
dependem da GUI (como o auto-update) ficam indisponíveis nesse modo.

## Build e verificações

```powershell
task build:ffx      # gera apps/ffx/bin/spira.exe (usar depois da última alteração)
task compile        # confere erros de compilação Go (não gera binário de uso)
task test           # go test ./... (testes Go)
task test:ffx       # testes Vitest do frontend FFX
task check:ffx      # Biome + Oxlint + tsrs do frontend FFX
task build:linux:ffx   # build Linux via Docker -> apps/ffx/bin/spira
task package:linux:ffx # pacotes Linux (.deb, .rpm, AppImage, portátil)
```

Os testes Go cobrem o round-trip byte a byte dos formatos (exportar →
importar sem edição reproduz o binário original), o deslocamento de
ponteiros ao editar textos e a guarda contra ponteiros quebrados (MID/OOB)
no save. Testes que dependem de dados do jogo pulam quando não há fixture
disponível; nenhum binário do jogo é versionado.

## Releases

Os releases ficam em
<https://github.com/wandersonareis/ff-resources/releases>. Os assets do Spira
seguem o padrão:

- `spira-<train>-portable-windows-amd64.zip` — contém `spira.exe`
- `spira-<train>-linux-amd64.deb`
- `spira-<train>-linux-amd64.rpm`
- `spira-<train>-linux-amd64.AppImage`
- `spira-<train>-portable-linux-amd64.zip`
- `SHA256SUMS` — digests SHA-256 dos assets

O build injeta a versão do release train (`VERSION` na raiz) e a versão do
app (`apps/ffx/VERSION`) via `-ldflags`; a publicação do Spira é feita pela
task `task release:ffx`.

## Licença

GPL-3.0-only — ver o arquivo `LICENSE` na raiz do repositório.

## Aviso legal

FINAL FANTASY X e FINAL FANTASY X-2 são marcas da Square Enix. Este
projeto é uma ferramenta não oficial de edição e não distribui arquivos do
jogo nem é afiliado à Square Enix.
