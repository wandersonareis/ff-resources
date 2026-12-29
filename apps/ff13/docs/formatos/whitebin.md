# White bin

Pacote: `internal/families/white/codecs/whitebin`

O **white bin** é o container grande que guarda o conteúdo real dos arquivos
da trilogia (por exemplo `white_imgu.win32.bin`, `white_imgc.win32.bin`,
`white_z000u_img.win32.bin`, `white_scru.*.bin`). O **filelist** é quem diz
em qual offset (em setores de 2048 bytes) e com qual tamanho cada arquivo
está; o white bin não tem índice próprio.

O formato e as operações são os mesmos nas três plataformas (`win32`, `ps3`,
`x360`): o parser de extração foi validado byte a byte contra o WhiteBinTools.

## Leitura e extração

- O filelist guarda `posSectors`, `uncmpSize` e `cmpSize`:
  - offset real = `posSectors × 2048`;
  - se `uncmpSize != cmpSize` o dado está comprimido com **zlib** e ocupa
    `cmpSize` bytes no container; a extração descomprime para `uncmpSize`;
  - se `uncmpSize == cmpSize`, o dado é cru e ocupa `uncmpSize` bytes.
- `ExtractFile(whiteBinPath, outDir, virtualPath, coll)`:
  - encontra todas as ocorrências do caminho no filelist (`FindByPath`);
    caminhos duplicados são extraídos na ordem da coleção e a **última**
    ocorrência vence no arquivo de saída;
  - lê o container por posição (`ReadAt`), sem carregar o bin inteiro em
    memória;
  - recusa regiões fora do tamanho do white bin
    (`região fora do white bin: ...`).
- `ExtractBytes(whiteBinPath, virtualPath, coll)` faz o mesmo sem gravar em
  disco e devolve os bytes (usado por texto/imagens/export).
- `ExtractAt(whiteBinPath, posSectors, uncmpSize, cmpSize)` lê diretamente
  por posição/tamanhos, sem precisar da `Collection` (usado na verificação
  pós-inserção).
- `ReaderCache` mantém white bins abertos durante uma operação (ex.: export
  multi-escopo) e lê por `ReadAt`; é seguro para uso concorrente e fecha
  todos os arquivos em `Close()`.

## Escrita (append)

O white bin nunca é reescrito no lugar: arquivos inseridos vão para o
**fim** do container, alinhados a 2048 bytes (um setor).

- `PrepareBlob(data, compress)`:
  - `compress=false`: payload = bytes crus; `uncmpSize = cmpSize = len(data)`;
  - `compress=true`: payload = zlib de `data`; `uncmpSize = len(data)`,
    `cmpSize = len(payload)`;
  - recusa dados acima de 4 GiB (`int`/`uint32` do filelist).
- `PlanAppend(containerLen)` (no pacote `filelist`): `alignedOffset` =
  próximo múltiplo de 2048; `posSectors = alignedOffset / 2048`.
- `AppendPayload(whiteBinPath, offset, payload)`:
  - abre o bin em `O_RDWR`;
  - se o arquivo **cresceu** além do offset planejado, recusa para não
    sobrescrever setor já usado;
  - preenche com zeros até o offset alinhado, grava o payload e faz `Sync`.
- `AppendBlob` é o atalho para um arquivo só (calcula alinhamento, prepara e
  anexa).
- A compressão escolhida para o novo blob acompanha o caminho no filelist:
  `Collection.PathCompressionFold` consulta as ocorrências originais; se
  qualquer uma indicava compressão, o blob novo é gravado comprimido.

Um crash entre o append no white bin e a gravação do filelist deixa dados
órfãos no fim do bin; os ponteiros antigos continuam válidos, e o ledger de
inserções reconcilia o estado na próxima execução.

## Relação com o filelist e o ledger

- O filelist **não cria nem remove entradas**: a inserção só reaponta o
  endereço de um caminho já existente (`SetAddressByPathFold`), e todas as
  ocorrências do mesmo caminho passam a apontar para o mesmo novo offset
  (ver [filelist.md](filelist.md)).
- Os backups dos filelists (`mods/<plataforma>/partN_<sigla>/.filelist-backup/...`)
  permitem o **Reverter inserções**: com todos os filelists no último estado
  gravado pelo app, o restore devolve os filelists do backup e trunca os
  white bins ao tamanho original (`OriginalSize` do ledger). Com mods
  externos, o restore é por linha e não trunca.
- O ledger guarda do bin apenas tamanhos/hashes e posições/tempos dos blobs
  (`insertledger.BlobRecord`), nunca uma cópia do white bin.

## Uso no app

- Leitura normal de texto/imagem de uma fonte `filelist`: o `ImageFile` /
  `Source` carrega `Bin` (caminho do white bin), `Coll` (filelist parseado) e
  `VPath` (caminho virtual); `Read()` chama `whitebin.ExtractBytes`.
- Importações com destino **Inserir** passam por `FilelistService.InsertBlobs`:
  planeja todos os appends no white bin, grava os bins verificando o
  payload, e só então grava os filelists de disco por último.
- `ReaderCache` é usado no export multi-escopo para evitar abrir/fechar o
  mesmo white bin a cada arquivo de texto.
