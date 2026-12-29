# Container WPD (`.wpd` / `.bin`)

Pacote: `internal/families/white/codecs/wpd`

O WPD (White Package Data) é o container de registros nomeados usado pela
trilogia para agrupar arquivos. Na prática ele aparece em dois papéis:

1. **texto**: um `.bin` do cenário (`db/ai/npc/pack/...` do LRFFXIII) que
   carrega um registro `.ztr`;
2. **imagem**: tabelas de textura (`xgr`, `xfv`, `wpd`, `xwb`, `xwp`, `.bin`
   etc.) cujos registros são seções `txb`/`txbh`/`vtex`/`vanm` e cujo payload
   de pixels está no `.imgb` pareado.

O container em si não sabe o que carrega: ele só associa nome + extensão a
um bloco de bytes.

## Layout do arquivo

O header e a tabela são **big-endian**:

```
u32 magic            == "WPD\0" (0x57504400)
u32 totalRecords
u64 reservado        (8 bytes, zero)
Record[totalRecords] -- 32 bytes cada
  Name[16]           -- ASCII, terminado em \0
  Offset u32         -- offset ABSOLUTO do dado no arquivo (do byte 0)
  Size   u32         -- tamanho do dado em bytes
  Extension[8]       -- ASCII, terminado em \0 (ex.: "ztr", "txbh", "vtex")
dados dos registros  -- bytes crus, na ordem que o Offset indicar
```

- O `Name` suporta até 15 caracteres + `\0`; a `Extension` até 7 + `\0`.
- Os offsets são absolutos (não relativos ao fim da tabela), então um
  arquivo pode ter padding entre registros.
- `WriteFromParts(parts)` monta o arquivo a partir de uma lista de
  `{Name, Extension, Data}`, calculando offsets absolutos e alinhando cada
  dado a 4 bytes.

## API principal

- `Read(data)` — valida magic e limites de todos os registros; devolve
  `File{Header, Data, RawData}` (o `Data` é a concatenação dos dados e o
  `RawData` o arquivo original, para acesso por offset absoluto).
- `ReadTable(data)` — lê **apenas** o header + tabela de registros (sem
  incluir payload). É o usado pela varredura do texto: o app abre o arquivo,
  lê 16 bytes de header + `32 × totalRecords` bytes da tabela e só considera
  o `.bin` texto se houver um registro de extensão `ztr` (sem carregar o
  arquivo inteiro).
- `ExtractRecord(name, ext)` — devolve os bytes de um registro pelo nome e
  extensão (case-sensitive).
- `WriteFromParts(parts)` — serializa um WPD novo.
- Erros esperados: magic inválido, tabela excedendo o arquivo, arquivo menor
  que o header mínimo e registro fora do arquivo.

## Container TRB (imagens)

O irmão de imagem é o TRB (`SEDBRES`), implementado em
`internal/families/white/codecs/imgb/core` (`ParseTRB`, `TRBHeader`,
`SectionData`). O papel é o mesmo do WPD para imagens: uma tabela de seções
com tipos/variantes que apontam para registros; a leitura de imagens
detecta o container pelo magic (`WPD\0`, `SEDBRES `, `SEDB`) e usa a
extensão como dica (`ContainerKind`). Ver
[imgb.md](imgb.md) para o conteúdo das seções e para o pareamento com o
`.imgb`.

## Uso no app

- **Texto**: `core.DetectWpdZtr` lê o WPD e devolve o primeiro registro de
  extensão `ztr`; `core.DetectContainer` classifica um arquivo como `ztr`
  (extensão `.ztr`) ou `wpd` (`.bin` com registro `ztr`). O primário da
  unidade é o `.bin` WPD; a leitura/gravação usa
  `core.UnitTextBytes`/`core.PackWpdText`, que substitui apenas o registro
  `.ztr` e preserva os demais registros byte a byte.
- **Imagens**: `core.ListContainerNodes` transforma os registros de um
  WPD/TRB em nós da árvore (`kind=image` para seções com GTEX; arquivo comum
  para os demais). A tabela não é alterada ao importar imagem: o `.imgb`
  pareado é remendado in-place nos mips do registro e o par (tabela + `.imgb`)
  é copiado para `mods/`.
- **Varredura leve**: descobrir se um `.bin` é texto não abre os dados —
  só header + tabela; a extração/leitura do registro acontece sob demanda.
