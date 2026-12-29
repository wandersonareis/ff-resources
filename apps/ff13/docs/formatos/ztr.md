# Container ZTR (`.ztr`)

Pacotes: `internal/families/white/codecs/ztr` e
`internal/families/white/codecs/ztr/encoding`

O `.ztr` (Zone Text Resource) é o único formato de texto da trilogia: um
dicionário de pares **ID ASCII → linha de texto** nos bytes da codepage do
arquivo (terminada em `00 00`). Todas as linhas de texto — `event`, `resident`,
`zone`, `ac` e, no LR, o registro `.ztr` dentro de um WPD do `scenario` — usam
esse container e o codec de texto de `ztr/encoding`.

## Layout do arquivo (formato do jogo — BE comprimido)

Tudo no formato original é **big-endian**:

```
header (20 bytes)
  u64 magic = 1
  u32 lineCount
  u32 dcmpIDsSize              -- tamanho do bloco de IDs descomprimido
  u32 chunkCount               -- nº de offsets na tabela
  u32 chunkOffsets[chunkCount] -- offsets relativos ao início da região de chunks
  LineInfo[lineCount]          -- 4 bytes cada:
       u8  chunkID
       u8  charaStart
       u16 pos                 -- big-endian
bloco de IDs (dcmpIDsSize bytes descomprimidos)
  strings ASCII separadas por \0 (os IDs das linhas, na ordem)
chunks de linhas
  ...
```

Cada chunk tem o formato de dicionário:

```
u32 dictSize             -- múltiplo de 3 (3 * nº de páginas)
triplos[dictSize/3]      -- (pageIdx, a, b) — 3 bytes cada
bytes das strings
```

- `pageIdx` é um byte (0–255; a implementação de referência nunca usa `8`).
  Quando um byte do bloco de strings tem entrada na tabela, ele é um
  **ponteiro** que expande para `expand(a) + expand(b)`, onde `a`/`b` podem
  ser outro byte literal ou ponteiro para página já definida. Como os
  ponteiros só apontam para páginas anteriores, a expansão é recursiva e
  termina.
- `ModeCompressed` (`-c2`) divide os dados em grupos de até 4096 bytes e
  comprime cada grupo por substituição dos pares de bytes mais frequentes
  (até restar contagem < 4 ou não haver índice de página livre). O desempate
  entre pares com mesma contagem é configurável:
  - `TieMinLast` — maior contagem; empate pelo menor offset da última
    ocorrência. É o gerador original e o padrão de escrita do app
    (`ztr.Write` / `WriteTie`).
  - `TieFirst` — primeira ocorrência vence (modo de referência `-c2`). Alguns
    arquivos, como `auto_yus_us`, usam essa regra.
- `ModeUncompressed` (`-c`) grava `[u32 0] + dados crus` por grupo (dict
  vazio); o `LineInfo` fica com `charaStart = 0` e posição crua.
- O último byte de cada linha faz parte do texto; o terminador `00 00` fica
  incluído em `Lines[i]`. O decode de texto consome o terminador.

### LineInfo e a última linha

`LineInfo` localiza o início de cada linha dentro da expansão dos chunks:
`chunkID` escolhe o chunk, `pos` a posição dentro do chunk comprimido e
`charaStart` o deslocamento na expansão do byte daquela posição. As linhas
anteriores são delimitadas pelo início da linha seguinte. A **última linha**
usa o **último** `00 00` do bloco de linhas (o par pode aparecer no conteúdo:
`{END}` é `00`, e há arquivos com `00 00` antes do `{ESC}`); depois do
terminador só zeros são aceitos como padding.

### Flags de formato na leitura

`ztr.Read` detecta o empacotamento pelo primeiro `u32` lido em little-endian:

| Primeiro u32 LE | Formato |
|---|---|
| `0` | big-endian comprimido (formato do jogo, magic BE = 1) |
| `1` | little-endian par não comprimido (par de tradução do Pulse): `[u32 1][u32 keyOff][u32 valueOff][key\0][valor 00 00]` |
| `> 1` | little-endian dicionário não comprimido: `[u32 count][count×2 offsets u32][chave\0 valor ...]` |

Arquivos `.ztr` existem em duas representações little-endian (par e
dicionário), usadas pelos arquivos de tradução; `WriteLE` grava esse formato.
Um arquivo **vazio** (header com `lineCount = 0` e `dcmpIDsSize = 0`, ou
somente zeros) não é erro: `Read` devolve `File` sem IDs e sem linhas.

## API principal

```go
type File struct {
    IDs   []string
    Lines [][]byte // bytes crus por linha, com terminador 00 00
}

func Read(data []byte) (*File, error)
func Write(f *File, mode Mode) ([]byte, error)          // TieMinLast
func WriteTie(f *File, mode Mode, tie TieRule) ([]byte, error)
func WriteFormat(f *File, format Format, mode Mode, tie TieRule) ([]byte, error)
func WriteLE(f *File) ([]byte, error)
```

- `FormatBigEndianCompressed` (padrão) e `FormatLittleEndian`;
- `ModeCompressed`, `ModeUncompressed`;
- `TieFirst`, `TieMinLast`.

Erros esperados incluem magic inválido, chunk/line info fora do arquivo,
dict size inválido, linha sem terminador `00 00` e bytes não-zero depois da
última linha. `WriteLE` exige IDs e linhas em quantidade igual, pelo menos
uma linha; valores terminam em `00 00`.

## Uso no app

- `service/core.ReadUnitContent` lê o `.ztr` primário com
  `ztr.Read` e decodifica as linhas com o `TextCodec` do idioma primário;
  cada idioma da unidade usa o codec do seu próprio sufixo (`_ch` Big5,
  `_kr` EUC-KR, demais Shift-JIS).
- `core.WriteZtrText` reescreve o `.ztr` a partir do pristine + textos
  editados por ID (`ApplyTexts`), gravando no formato do jogo
  (`FormatBigEndianCompressed`, `ModeCompressed`, `TieMinLast`). O `File`
  lido do pristine mantém IDs e ordem; o `.ztr` em `mods/` é um arquivo
  inteiro reconstruído.
- Um `.ztr` pode ser primário de uma unidade `ztr` (arquivo solto) ou
  registro de um container WPD (unidade `scenario`); no segundo caso
  `core.PackWpdText` reescreve o registro `.ztr` e mantém os demais registros
  do WPD byte a byte.
- O export apontado (`/w/#text-export`) lê `.ztr` solto ou o registro `.ztr`
  de um `.bin`/`.wpd` sem depender de part/plataforma/aba ativa; o idioma
  vem do sufixo `_<lang>` do nome do arquivo/registro (ou do idioma fonte
  configurado).

## Chaves e identidade

As chaves cruas dos `.ztr` (`$ecomn000_010nl`, `$a_26_1_ps`, ...) são
**locais ao contexto**: podem colidir entre arquivos, entre partes e entre
plataformas (ver `docs/ff13-ztr-chaves.md` na raiz do monorepo para a
medição). Por isso o app não usa a chave crua como identidade global:

- a identidade da linha é a chave `gtk1` do artefato v4, formada por
  `part`, `platform`, `path` da unidade, `variant` de áudio, `order` (índice
  no ZTR), `xxh64` do conteúdo e `raw` = ID bruto do ZTR;
- ao aplicar uma edição/importação, o backend grava sempre pelo **ID bruto**
  (`raw`/`Name` da row), nunca pela chave `gtk1` inteira.

Detalhes do algoritmo de compressão, dos desempates e dos testes estão no
código (`chunk.go`, `ztr.go`, `format.go`, `header.go`) e validados contra
oráculos byte a byte (`ztr_test.go`), incluindo os arquivos comprimidos e não
comprimidos.
