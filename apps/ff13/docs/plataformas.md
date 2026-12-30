# Plataformas, partes e layout de dados

O Pulse trabalha com a trilogia em três **partes** e três **plataformas**:

| Plataforma | Token interno | Subpasta de dados | Nome na UI |
|---|---|---|---|
| Steam/PC | `win32` | `steam` | Steam |
| PlayStation 3 | `ps3` | `ps3` | PS3 |
| Xbox 360 | `x360` | `x360` | Xbox 360 |

Não há versão PS4 da trilogia no escopo. O token interno do Steam é `win32`,
mas a pasta de dados e a identidade do artefato usam `steam` (`DataSubdir` /
`ArtifactPlatform`).

| Aba | Part | Pasta de dados do jogo | Tipos de texto (kinds) |
|---|---|---|---|
| FFXIII | `part1` | `white_data` | `ac`, `resident`, `zone`, `event` |
| FFXIII-2 | `part2` | `alba_data` | `ac`, `resident`, `zone`, `event` |
| LRFFXIII | `part3` | `weiss_data` | `resident`, `zone`, `event`, `scenario` |

`ac` é `txtres/ac`, `resident` é `txtres/resident`, `zone` é `txtres/zone` e
`event` é `txtres/event`. No LR, `scenario` é `db/ai/npc/pack` — o único kind
cujo texto mora dentro de um container WPD `.bin` (com um registro `.ztr`),
em vez de um `.ztr` solto.

## Pares de texto por part e plataforma

A validação da instalação (`ValidateGameRoot`) exige que o par de texto da
part/plataforma exista em `<DataDir>/sys` (ou em `sys2/sys` em instalações
antigas):

| Part | Steam/PC | PS3 | Xbox 360 |
|---|---|---|---|
| FFXIII | `filelistu.win32.bin` + `white_imgu.win32.bin` | `filelistu.ps3.bin` + `white_imgu.ps3.bin` | `filelistu.x360.bin` + `white_imgu.x360.bin` |
| FFXIII-2 | `filelist_scru.win32.bin` + `white_scru.win32.bin` | `filelistu.ps3.bin` + `white_imgu.ps3.bin` | `filelist_scre.x360.bin` + `white_scre.x360.bin` |
| LRFFXIII | `filelista.win32.bin` + `white_imga.win32.bin` | `filelist2u.ps3.bin` + `white_img2u.ps3.bin` | `filelist2u.x360.bin` + `white_img2u.x360.bin` |

O par é o marcador estático de instalação válida (`parts.TextAssetFor`); a
validação ainda confere que as entradas do filelist cabem no white bin.
Instalações multi-disco são resolvidas por disco e validadas disco a disco.

Os diretórios de descoberta de filelists (além do par principal) são:

- `part1`: `sys`;
- `part2`: `sys` e `udp` (patches);
- `part3`: `sys` e `dlc`.

## Multi-disco (Xbox 360)

A instalação de `part1` no Xbox 360 tem três discos complementares (`Disc 1`,
`Disc 2`, `Disc 3`), cada um com o marcador `white_data/sys/filelistu.x360.bin`.
A raiz configurada pode ser:

1. o próprio disco (o marcador existe direto na raiz); ou
2. a pasta que contém os discos (filhos com o marcador).

`config.ResolveDiscosFor` lista os discos em ordem numérica determinística
(`Disc 2` antes de `Disc 10`) e a descoberta/leitura combina os índices dos
discos na árvore lógica da part (`Fontes`, `ScanPartFiles`, populate e
validação). O escopo `Zone` do FFXIII mostra o conjunto das zonas dos três
discos.

## Variantes de áudio

Os índices de áudio são namespaces separados (`filelistu` x `filelistc` no
`part1`/`part2`; no `part3`, `filelista` x `filelistv` no Steam e o índice único
`u` no PS3 e no Xbox 360). Uma sigla de áudio tem dois papéis:

- **áudio do índice** (`u`/`c` no part1/part2; `a`/`v` no part3 Steam; `u` no
  part3 PS3/Xbox 360; a descoberta real pode encontrar siglas extras, como
  `e`/`j`, e o app resolve pela descoberta em `filelist.AudioVariants`,
  mantendo as canônicas primeiro);
- **idioma do arquivo de texto** (`txtres_us.ztr`, `txtres_jp.ztr`, ...),
  codificado pelo sufixo do nome e pelo charset do idioma.

O app mantém as duas dimensões separadas. A variante de áudio de um arquivo
vem do índice que o indexa (`AudioMembershipFor`); quando um arquivo é
indexado por mais de um áudio, a árvore `/data` mostra um nó por áudio
(com o nome humano Inglês/Japonês). Um arquivo fora de qualquer índice fica
como nó neutro (legado). O export/import multi-escopo usa a mesma convenção de
sigla da part/plataforma (`part1/2` `u/c`; `part3` Steam `a/v`, PS3 e Xbox 360
`u`), igual a `parts.Part.Siglas`.

Regras de gravação e leitura:

- a raiz neutra `mods/<plataforma>/partN` (sem `_<sigla>`) e
  `mods/translated/{text,images}/<partN>` são **somente leitura de legado**:
  nenhum fluxo novo grava nelas (`ErrNeutralReadOnly`);
- o texto editado/imagem importado vão para a raiz da variante:
  `mods/<plataforma>/partN_<sigla>`;
- as traduções externas vão para
  `mods/translated/text/<part>_<sigla>` e
  `mods/translated/images/<part>_<sigla>`;
- os artefatos de texto carregam a variante no prefixo da `Metadata.Key`
  (`part1_u/<unidade>`) e no nome do arquivo (`..._part1_u_steam.json`);
- o import de artefato carimbado só aplica nas execuções daquela variante
  (o lote ignora variantes divergentes com aviso; o avulso avisa e aplica);
  artefatos neutros (legado) valem para os dois alvos;
- as ferramentas avulsas (conversor, separar/unir, dedupe/resolver) nunca
  emitem neutro quando há variante alvo resolvível: carimbam pela variante
  declarada, pela do nome do arquivo ou pela variante alvo da part
  (`Options.VariantFor`);
- os exports de texto do header permitem escolher a variante explicitamente
  (`Automática (da fonte)`, `u/c` ou `a/v`); o export de contexto usa a
  variante do filelist alvo.

## Layout em disco

A raiz de dados é o `data/` ao lado do executável (ou do usuário no Linux).
A raiz de mods é `<data>/mods` (configurável apenas por variável de
ambiente em `FF_RESOURCES_MODS`; no app a config de pastas do FFX não se
aplica — os caminhos do FF13 são derivados).

```text
<app>/data/
  steam/part1/ ...              pristine local do Steam
  ps3/part1/ ...                pristine/workspace do PS3
  x360/part1/ ...               pristine/workspace do Xbox 360
  common/partN/ ...             complemento comum (calculado pelo populate)
  mods/
    exports/                    artefatos de texto (pasta única; plataforma no nome)
      images/<part>[_<sigla>]/  DDS/PNG exportados (rel do container preservado)
    translated/
      text/<part>[_<sigla>]/    artefatos de tradução de entrada
      images/<part>[_<sigla>]/  DDS de tradução de entrada
    steam/part1[...]/           binários de texto/imagem compilados no Steam
    ps3/part1[...]/             binários do PS3
    x360/part1[...]/            binários do Xbox 360
      .filelist-backup/         backups dos filelists antes da primeira inserção
      filelist-inserts.dat      ledger gob das inserções (na raiz da variante)
```

Observações:

- `data/<plataforma>/partN` é a árvore extraída/workspace da plataforma; a
  leitura de dados usa primeiro a raiz da plataforma ativa e depois
  `data/common/partN` como complemento (`DataReadRoots`).
- `mods/<plataforma>/partN_<sigla>` é escrito pelos fluxos de edição/import
  (texto e imagens); `mods/<plataforma>/partN` fica só para legado.
- `exports/` é uma pasta **única** (sem subpasta de plataforma): a
  plataforma entra no nome dos artefatos de texto
  (`resident_all_localizations_US_BR_part1_u_steam.json`) e as imagens vão
  para `exports/images/<part>[_<sigla>]/<rel-do-container>/<registro>.<ext>`.
- Não há migração automática de arquivos já gravados fora da variante; o
  neutro é lido como legado.
- `mods/translated/text` na raiz de `mods/` (neutra de plataforma) é a pasta do
  **import multi-escopo** pelo appmenu (`MultiTranslatedTextRoot`), criada ao
  abrir a tela; o import normal continua usando a pasta de plataforma
  (`mods/<plataforma>/translated/text/<part>[_<sigla>]`).

### Variáveis de ambiente

| Variável | Efeito |
|---|---|
| `FF_RESOURCES_DATA` | Sobrescreve a raiz base de dados (antes de `<plataforma>`) |
| `FF_RESOURCES_MODS` | Sobrescreve a raiz base de mods |
| `FF_RESOURCES_GAME_ROOT` | Sobrescreve a raiz da instalação para qualquer part/plataforma (testes/uso pontual) |
| `FF_RESOURCES_CONFIG` | Caminho do `ff13.config.json` em vez da busca padrão |

## Configuração local (`ff13.config.json`)

O arquivo é local (gitignored), criado com placeholders na primeira execução
e procurado subindo até 8 níveis a partir do CWD/executável; no Linux fica
em `~/.config/ff-resources/ff13` (respeitando `XDG_CONFIG_HOME`).

```json
{
  "roots": {
    "part1|steam": "D:\\Steam\\steamapps\\common\\FINAL FANTASY XIII",
    "part1|ps3": "D:\\Dumps\\FFXIII\\PS3_GAME\\USRDIR",
    "part1|x360": "D:\\Dumps\\FFXIII-X360",
    "part2|steam": "D:\\Steam\\steamapps\\common\\FINAL FANTASY XIII-2",
    "part3|steam": "D:\\Steam\\steamapps\\common\\LIGHTNING RETURNS FINAL FANTASY XIII"
  },
  "platform": "win32",
  "binaries": {},
  "enableMods": true,
  "defaultLanguage": "us",
  "targetLanguage": "br",
  "layoutVersion": 2
}
```

- `roots` usa sempre a chave `"<part>|<plataforma>"` (Steam = `"partN|steam"`,
  PS3 = `"partN|ps3"`, Xbox 360 = `"partN|x360"`). A chave antiga `"partN"` é
  migrada uma vez para `"partN|steam"`.
- `platform` é `win32` (default), `ps3` ou `x360`.
- `enableMods`: `true` (default) mostra a tradução de `mods/`; `false` mostra
  o pristine de `data/`. O export sempre usa o pristine como fonte e a
  tradução como target.
- `defaultLanguage` é o idioma fonte (slot editável; default `us`);
  `targetLanguage` é o código de 2 letras do slot de tradução nos artefatos
  (default `br`).
- `LayoutVersion` atual é `2`: a migração 0→1 move `data/partN` e
  `mods/partN` para `data/steam` e `mods/steam` e renomeia as chaves de raiz;
  a 1→2 move `mods/<plataforma>/edits/**` para `mods/exports/**`,
  renomeando textos com `_<plataforma>` e preservando `images/`. Os caminhos
  antigos deixam de ser lidos (o bulk ainda aceita `edits/` legado como
  fallback de leitura).

## Detecção e validação da instalação

- **Steam**: `GameInstallService` usa `internal/platform/steam` com os App IDs
  `292120` (FFXIII), `292140` (FFXIII-2) e `345350` (LRFFXIII). A detecção
  automática só vale para Steam; em PS3/Xbox 360 a raiz é escolhida à mão.
- **Detecção de plataforma pela raiz** (`common.DetectPlatform`): procura
  marcadores `filelist*`/`white*` com `.ps3.`, `.x360.` ou `.win32.` num raio
  curto; sem marcador, cai em pistas do caminho (`xbox`/`x360`/`ps3`) e, por
  fim, `win32`.
- **Validação** (`ValidateGameRoot`): raiz vazia é válida (não configurada);
  raiz configurada é conferida contra:
  1. existência e tipo de diretório;
  2. plataforma detectada igual à ativa (senão erro pedindo para trocar a
     plataforma em Configurações);
  3. resolução de discos (multi-disco);
  4. em cada disco: par de texto principal existe, não vazio, filelist
     parseável, com entradas e com todos os endereços cabendo no white bin.
- A aba ativa chama `EnsureGameRootResolved` primeiro; as outras parts são
  resolvidas em background antes de carregar filelists. O aviso
  `GameRootMissing` só aparece após a resolução e quando não há caminho
  válido nem detecção válida.
- O seletor nativo de instalação pede o **executável** no Steam
  (`FFXIII.exe`/`FFXIII-2.exe`/`LRFFX13.exe` conforme a part) e grava a pasta
  dele como raiz; em consoles pede a **pasta** do jogo (normalizando
  `PS3_GAME/USRDIR`/`USRDIR` quando existir).

## Idiomas

O catálogo canônico da trilogia (`languages.FF13`) é:

```
us, jp, fr, gr, it, sp, ch, kr, ck, uk, ru
```

- `us` é o idioma fonte padrão; `ck`, `uk` e `ru` são traduções
  comunitárias reconhecidas como referência, mas **não** são oferecidas como
  idioma fonte (`ListSourceLanguages` exclui esses três).
- O alemão nos arquivos do jogo é `gr`; `de` é apenas alias legado de
  chamadas antigas.
- Os arquivos carregam a tabela do seu idioma/codepage: Shift-JIS para
  `us/jp/fr/gr/it/sp/ck/uk/ru`, Big5 para `ch` e EUC-KR para `kr`.
- A paleta de cores do editor também depende do idioma: os bytes de `White`
  são `F9:40` em Shift-JIS, `FE:40` em Big5 e `AC:A1` em EUC-KR (ver
  [encoding.md](encoding.md)).

## Popular dados (listas congeladas)

`Popular dados` (`/w/#populate`) materializa a árvore pristine da plataforma
e part escolhidas em `data/<plataforma>/partN`, por complemento:

- há **9 listas embutidas** (3 plataformas × 3 parts) em
  `internal/families/white/service/filelist/populate/lists/<plataforma>-<part>.bin.gz`,
  no codec compartilhado `internal/shared/populate` (go:embed,
  fail-closed). Cada lista guarda caminhos nativos da própria plataforma
  (token real `.win32`/`.ps3`/`.x360`), tamanho e xxh64 pristine.
- o índice da part é montado pela descoberta de filelists da instalação
  (com fundição por disco no multi-disco do x360/part1); o casamento de
  caminho tira o token de plataforma (`title0.win32.imgb` =
  `title0.ps3.imgb`).
- a divisão `data/common/partN` é calculada em runtime: entra em common o
  caminho lógico presente nas **três** plataformas da part com mesmo Size e
  Hash; o restante fica em `data/<plataforma>/partN`.
- **hash nas duas pontas**: destino existente só é pulado se tamanho **e**
  xxh64 baterem; corrompido/outra plataforma é reparado; fonte com hash
  divergente (instalação com tradução inserida) é recusada arquivo a arquivo
  e não é escrita; arquivos fora da lista nunca são removidos; toda escrita é
  atômica e conferida por releitura.
- a tela mostra análise antecipada (contadores, amostras), confirmação e
  resumo (gravados/reparados/já pristine/faltantes/divergentes/falhas). A
  plataforma e a part iniciais são as ativas, mas a troca na tela não muda a
  plataforma/part ativa do app.

Auditoria das listas (dez/2026):

| Combinação | Entradas | Bytes |
|---|---:|---:|
| steam part1 | 4.434 | 40.517.327 |
| steam part2 | 3.274 | 50.502.785 |
| steam part3 | 4.242 | 70.988.251 |
| ps3 part1 | 2.349 | 37.761.085 |
| ps3 part2 | 2.865 | 29.531.218 |
| ps3 part3 | 1.557 | 46.960.585 |
| x360 part1 | 2.349 | 40.447.485 |
| x360 part2 | 2.857 | 33.571.591 |
| x360 part3 | 1.554 | 48.449.248 |

Total: 25.481 entradas / 398.729.575 bytes. Listas novas só entram com
textos úteis validados no codec; novas imagens dos containers não ampliam a
lista automaticamente (a seleção de imagens é a de `data/steam`, as que
precisam de tradução por edição). A `x360 part1` tem uma ressalva conhecida:
o dump de referência não tem `white_z000u_img.x360.bin`, então a zona `z000`
ficou sem validação e seus candidatos não entraram na lista.

## Leitura de dados e cache

- `service/core` define `Env` imutável por operação (`Platform`, `Part`,
  raízes, `EnableMods`, idiomas) com caches ligados ao `Env` (não há estado
  global mutável de jogo). Trocar plataforma/part/idioma/config reconstrói a
  sessão e invalida os caches (`ReloadSession`, `ResetStores`).
- A coleção de `data/partN` é construída uma vez por part (inventário de
  unidades de texto + arquivos fora do escopo + imagens/containers) e
  complementada com `data/common/partN`; o conteúdo de cada unidade é
  decodificado sob demanda.
- A árvore de filelist é preguiçosa: só lista um nível/ação quando o nó é
  expandido; a descoberta/validação da part é cached por raiz/plataforma e
  invalidada em cada escrita (texto, imagem, filelist, populate).
