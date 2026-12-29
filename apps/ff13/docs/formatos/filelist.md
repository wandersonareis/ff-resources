# Filelist

Pacotes: `internal/families/white/codecs/filelist`,
`internal/families/white/service/filelist` e `internal/families/white/insertledger`

O filelist é o índice da trilogia: mapeia cada caminho interno do jogo para uma
posição (em setores de 2048 bytes) e um tamanho dentro de um white bin. O
**mesmo formato binário** aparece nas três plataformas (`win32`, `ps3`,
`x360`); o que muda é apenas o conteúdo (os caminhos carregam o token
`.win32`/`.ps3`/`.x360` e os dados referenciados são outros).

Há dois layouts de entrada e dois níveis de criptografia:

| `GameCode` | Jogo | Entrada | Cabeçalho de criptografia |
|---|---|---|---|
| `GameFF131` | FFXIII (`part1`) | V1 (8 bytes) | sem |
| `GameFF132` | FFXIII-2 (`part2`) e LRFFXIII (`part3`) | V2 (8 bytes) | com (nos filelists do jogo) |
| `GameDirge` | KEL.DAT do Dirge of Cerberus (fora da trilogia) | V1 | sem |

## Layout binário

### Cabeçalho de criptografia (32 bytes, opcional)

Detectado quando `u32 LE` em `[20:24]` é `0x1DE03478`
(`EncryptionTagConstant`). Depois dele o corpo lógico começa no offset 32.

```
[0:16]   seed (16 bytes; SeedA = u64 LE em [0:8], SeedB = u64 LE em [8:16])
[16:20]  u32 BIG-endian — tamanho do corpo lógico (filelistDataSize)
[20:24]  u32 little-endian — EncryptionTag (0x1DE03478)
[24:32]  8 bytes reservados (zeros)
```

- A cifra é um **stream XOR por blocos de 8 bytes**: uma tabela de 264 bytes
  (33 blocos de 8) é derivada da seed (com rotação/permutação de bytes,
  `integers = (i + 120) % 256` e uma chave que muda a cada bloco), e cada
  bloco é XOR-ado com a tabela correspondendo à sua posição.
- O corpo é preenchido até um múltiplo de 8 bytes e recebe 16 bytes de
  trailer; o checksum (`u32 LE`) fica em `32 + filelistDataSize + 4` e é
  conferido após a decifração (`filelist não foi decifrado corretamente
  (checksum inválido)`).
- Arquivos já decifrados (com o tamanho/último bloco marcado) passam direto.
- `GameFF132` é necessário para ler/escrever filelists criptografados; um
  header criptografado com `GameFF131` gera erro pedindo `ff132`.

### Corpo lógico (little-endian)

O offset `base` é 0 (sem criptografia) ou 32 (após o header de criptografia).

```
header (12 bytes)
  u32 chunkInfoTableOffset   -- relativo a base
  u32 chunkDataStartOffset   -- relativo a base
  u32 fileCount
entries[fileCount]           -- 8 bytes cada (V1 ou V2)
chunkInfo[chunkCount]        -- 12 bytes cada
chunkData[]                  -- chunks zlib concatenados
```

**Entradas V1 (`GameFF131` / `Dirge`)** — 8 bytes:

```
u32 fileCode
u16 chunkID
u16 fileInfoPos
```

**Entradas V2 (`GameFF132`)** — 8 bytes:

```
u32 fileCode
u16 fileInfoPosRaw   -- bit 15 = paridade do chunkID; bits 0..14 = posição no chunk
u8  chunkByte        -- chunkID >> 1
u8  fileTypeID
```

- `chunkID = (chunkByte << 1) | (fileInfoPosRaw >> 15)`
- `fileInfoPos = fileInfoPosRaw & 0x7FFF` (limite de 15 bits na escrita V2)
- `fileTypeID` só existe no layout V2.

**Tabela de chunks** — `chunkCount` registros de 12 bytes:

```
u32 uncompressedSize
u32 compressedSize
u32 chunkPos             -- offset dentro da região de chunkData
```

O número de chunks é derivado da última entrada (`último chunkID + 1`). O
conteúdo de cada chunk é zlib de strings `FileInfo` terminadas em `\0`,
concatenadas; o último chunk recebe o sentinela `"end\0"` depois das strings
reais.

**`FileInfo`** é a string `posH:uncmpH:cmpH:caminho`:

- `posH`, `uncmpH`, `cmpH` são hexadecimais em minúsculas, sem zero à
  esquerda (`FormatFileInfo`);
- `posH` é a posição em **setores de 2048 bytes**;
- `uncmpH`/`cmpH` são os tamanhos descomprimido/comprimido — se forem
  diferentes, o dado está comprimido com zlib;
- `caminho` é o quarto campo (o restante após o terceiro `:`); outros
  arquivos do filelist podem ser filelists embutidos (o mesmo mecanismo da
  cadeia de índices).

A mesma representação neutra (`Collection{GameCode, Crypt, Chunks[]}`) é
usada por todas as operações; `Collection.Build()` reconstitui o arquivo
(cifrando de novo se `Crypt.Encrypted` for verdadeiro). O pacote também
exporta/importa o JSON e o formato texto do WhiteBinTools (`#info.txt` +
`Chunk_i.txt`).

## Operações de código (`codecs/filelist`)

- `Parse(data, gameCode)` — detecta/decifra o header, lê entradas, chunks e
  resolve cada `FileInfo` para `Entry{FileCode, FileTypeID, FileInfo}`.
- `Build()` — serializa a `Collection` (V1/V2, criptografia preservada).
- `EntryPath`, `FindByPath`, `SetAddressByPath` — casamento exato.
- `FindByPathFold` / `SetAddressByPathFold` — casamento sem diferenciar
  caixa nem `\`/`/`, preservando a grafia original do caminho no arquivo
  (o app grava sempre no caminho original do índice, sem reescrever casing).
- `SetFileInfoByPathFold(path, occurrence, fileInfo)` — troca a string
  `FileInfo` completa de uma ocorrência; é usado no restore por linha para
  devolver os bytes exatos (não reformata o hex).
- `PathCompressionFold(path)` — informa se o caminho existe e se usa zlib;
  se houver ocorrências em estados diferentes, “comprimido” vence.
- `DuplicatedPaths` / `Paths` — diagnóstico e listagem.
- `AlignUp2048(offset)` / `PlanAppend(containerLen)` — cálculo do próximo
  setor livre para um append no white bin.
- `AppendFile(path, containerLen, uncmpSize, cmpSize)` — planeja e reaponta
  todas as ocorrências de um caminho para o fim do container.

### Regra de inserção

O filelist **não permite adicionar nem remover entradas**; a inserção só pode
**reapontar** um caminho já indexado. Além disso, o mesmo caminho pode
aparecer em várias entradas com endereços diferentes: todas as ocorrências
precisam ser atualizadas para o mesmo novo endereço. O app nunca reescreve
o caminho/casing original.

## Serviço de filelist (`service/filelist`)

### Descoberta (disco + embutidos + multi-disco)

`DiscoverPart` combina:

1. **Índices em disco** da instalação configurada (`FilelistDirs` de cada
   part: `sys`/`udp`/`dlc`) mais a cópia extraída em `data/<plataforma>/partN`
   e `data/common/partN`; quando a raiz é multi-disco, os discos resolvidos
   são varridos;
2. **Índices embutidos**: para cada índice em disco, o parser percorre seus
   caminhos e, quando um deles é um `filelist*.bin` (ou `.sdat`), extrai o
   conteúdo do white bin pareado e lê esse novo índice; a cadeia desce até o
   limite de 4 níveis (global → zona → DLC). O índice embutido herda o áudio
   da raiz (`IndexVariant`).

`BetterRoot` desempata cópias do mesmo índice: pasta de dados do jogo vence
cópia em `data/`, índice com white bin par vence sem par, caminho mais curto e
depois ordem alfabética. `PruneKeyOnlyRoots` esconde do navegador índices que
só carregam chave (DLC key-only), e `CheckFilelistPairs` registra em log todo
white bin sem par e todo índice sem white bin.

As regras de pareamento são por part (`parts.Part.PairKey`):
- `part1`: `white_imgu`/`white_imgc` ↔ `filelistu`/`filelistc`;
  `white_z000u_img` ↔ `filelist_z000u`;
- `part2`: `filelist_scru` ↔ `white_scru`, `filelist_patch_*` ↔
  `white_patch_*`, `filelistu/c` ↔ `white_imgu/c`; aceita `.sdat` no PS3
  (`white_scru.ps3.sdat` como bin NPDRM sem texto);
- `part3`: a chave do par fica sem normalizar o `_a`/`_v` (ex.:
  `filelist_p0000000img_a` ↔ `white_p0000000img_a`).

### Navegação e extração

- `ListFilelistRoots(part)` devolve as raízes (dados crus: nome/caminho,
  `Entries`, `WhiteBin`, grupo, zona, idioma, variante, se é índice embutido).
  `ListFilelistDir(part, root, dir)` lista um nível de um índice em disco ou
  embutido (`root` = caminho do índice ou `pai#virtual`); diretórios com
  filho único já vêm fundidos (`MergeChain`). `ListFilelistZone(part, zone)`
  devolve a **união** da zona: o índice de zona + entradas `zone/<z>/...` dos
  demais índices, com precedência do índice de zona e dedupe por caminho em
  minúsculas; o prefixo `zone/<z>/` é removido.
- O serviço não traduz rótulos: entrega tipo (`dir`/`file`/`index`), tamanho,
  caminho normalizado, idioma e variante. A fusão de diretórios e os rótulos
  são do frontend (`filelist-tree.ts`/`filelist-common.ts`).
- `ExtractFilelistEntries(part, root, paths, force)` grava os arquivos reais
  (descomprimindo zlib) em `data/<plataforma>/partN` no caminho interno.
  Com inserções ativas, usa a visão de baseline (`extractIndexEntriesToDataBaseline`:
  backup pristine para caminho limpo, estado atual para caminho externo) para
  não gravar a tradução inserida em `data/`. Existente = pulado, salvo
  `force`.

### Inserção (`InsertBlobs`), ledger e restore

`InsertBlobs(part, []InsertItem{RelPath, Data, Variant}, resolution...)`:

1. **Preflight de conflito por alvo** (e por variante): se um alvo mudou fora
   do app desde o backup, devolve `FilelistConflictError`; o chamador pode
   responder `rebase` (adota o estado atual como nova base) ou abortar. Um
   mod externo em outro caminho não interrompe o lote.
2. Para cada item, encontra todos os índices (e ocorrências) que declaram o
   caminho, filtrando pela variante de áudio quando informada. Caminho não
   indexado devolve `Inserted=false` com motivo (`não indexado em nenhum
   filelist` / `não indexado no filelist de áudio X`).
3. Se o caminho já aponta para bytes idênticos, não reanexa: marca
   `Unchanged=true`. Blobs já anexados em execuções anteriores são
   reaproveitados via ledger (`FindBlob` + extração/verificação de hash).
4. Planeja os appends: o blob novo vai para o fim do white bin do índice
   (alinhado a 2048 bytes) e todas as ocorrências do caminho no índice são
   reapontadas (`SetAddressByPathFold`).
5. Reconstrói os índices tocados do mais profundo para o mais raso: índice
   embutido é anexado ao white bin do pai e a entrada do pai é reapontada
   (subindo a cadeia até o índice de disco). Nada é calculado “do zero” no
   layout do filelist: o `Build` do codec preserva o formato.
6. Confere que nenhum bin mudou de tamanho durante o planejamento, grava um
   diário `Pending`, executa os appends (com verificação pós-gravação quando
   pedido) e, por último, grava os filelists de disco de forma atômica.
   Falha antes do fim dispara rollback dos bins (truncar ao snapshot) e
   restauração dos filelists já escritos.
7. Grava o ledger gob e os backups.

**Ledger** (`insertledger`, `filelist-inserts.dat` na raiz da variante
`mods/<plataforma>/partN_<sigla>/`):

- envelope binário: magic `FF13ILG\0`, byte de versão (`SchemaVersion = 1`),
  `u32 LE` tamanho, SHA-256 do payload e payload gob;
- conteúdo: `SchemaVersion`, `Product`, `PackageID`, `Part`, `Status`,
  timestamps, `Bins` (tamanho original/último e mtime), `Filelists` (backup,
  SHA-256 original/último gravado), `Blobs` (por bin/variante, posição,
  tamanhos, hashes de conteúdo/payload, compressão, datas), `Patches` (por
  ocorrência: arquivo, variante, cadeia `IndexVirtual`, nível, `RelPath`,
  `EntryPath`, ocorrência, bin, `FileInfo`/pos/tamanhos original, anterior e
  novo, hash e tempo) e `Pending` (diário de crash).
- versão antiga `filelist-inserts.json` é lida uma vez e migrada.

**Restore (`RestoreFilelistInserts`)**:

- **fast path**: se todos os filelists estão no último estado gravado pelo
  app (ou já no backup) e o backup confere, restaura os filelists do backup
  e trunca os white bins ao tamanho original (só trunca se todos os
  filelists voltarem);
- **por linha**: com mods externos (ou estado divergente), reaplica
  individualmente apenas os `Patches` cuja linha ainda está no estado novo
  gravado pelo app; linha alterada por mod depois é preservada com aviso,
  e os bins não são truncados; `FilelistService.RestoreFilelistInserts`
  reporta contagem de filelists/linhas e avisos.

### Baseline e conflito

`filelistbaseline.go` monta a visão de baseline **por caminho**:

- caminho limpo → entrada do backup pristine do app (lido dos `.bak`);
- caminho alterado fora do app → entrada do filelist atual;
- caminho ausente no filelist → fallback para `data/partN`.

Isso permite importar/validar sem exigir o “original do jogo” e permite que
mods externos em outros caminhos não interrompam o trabalho. O conflito é por
alvo: `CheckFilelistConflictVariant` aponta os alvos alterados e o diálogo
oferece **Rebasear e continuar** (adota o estado atual como nova base, grava
novo backup e mantém as inserções anteriores no ledger) ou **Abortar** (não
escreve nada). “Reverter” não é oferecido nesse estado.

## Uso no app

- A árvore **Filelist** da sidebar chama `ListFilelistRoots`/`ListFilelistDir`/
  `ListFilelistZone`; as folhas de texto abrem a unidade pelo índice/white bin
  (não pelo snapshot de `data/`) e as imagens usam `ImageRef` com
  `Source="filelist"`.
- Exportar seleção do filelist grava artefatos/imagens convertidos em
  `mods/` (ou extrai o binário real para `data/` quando “Converter” está
  desmarcado); importar (arquivo, lote ou nó) pode gravar em `mods/`
  (**Converter**) e/ou inserir no filelist (**Inserir**), com prévia e
  validação de conteúdo.
- O menu nativo e as janelas de importação/exportação usam os mesmos
  serviços; ver [../frontend/interface.md](../frontend/interface.md).
