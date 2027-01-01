# Container Virtuos Big File (`.vbf`)

Pacote: `internal/families/ffx/codecs/vbf`

Arquivos: `FFX_Data.vbf`, `FFX2_Data.vbf` (e os demais `.vbf` do `romfs`
no Nintendo Switch) — o container master dos remasters (Virtuos).
**SOMENTE LEITURA**: o pacote nunca abre nada em escrita e nunca materializa
a árvore inteira — só o cabeçalho (índice) e os blocos do arquivo pedido,
sob demanda.

## Layout do arquivo

```
u32 magic "SRYK" (0x4B595253)
u32 headerLen                    -- bytes do cabeçalho, do offset 0 ao fim
                                   da lista de blocos (coberto pelo MD5)
u64 numFiles
numFiles × [16] MD5(path)        -- hash do caminho (conferência/lookup)
numFiles × 32:  startBlock u32, 0 u32, bytes u64, offset u64,
                nameOffset u64
u32 nameTableLen (inclui os próprios 4 bytes) + nameTable
blocks × u16                     -- tamanho comprimido de cada bloco
                                   (0 = 64 KiB crú)
⟨payload dos arquivos⟩
[16] MD5(header[0:headerLen])    -- últimos 16 bytes do arquivo
```

O payload de um arquivo é uma sequência de blocos de 65536 bytes de
saída. Cada bloco é **CRU** quando o `u16` vale 0 (mapeado para 65536) e
**deflate RAW** caso contrário (os 2 bytes de cabeçalho zlib são pulados —
é assim que o leitor de referência descompacta).

### Variante NSW (Nintendo Switch)

O dump do Switch usa a MESMA estrutura com uma **tabela extra de
`numFiles × 16` bytes** entre os hashes de caminho e as entradas
(`numFiles × 32`), com header `16 + nf*64 + nomes + blocos`. A tabela extra
é ignorada na leitura. A detecção é pelo **fechamento do layout**: só uma
das duas variantes bate com `headerLen` (demonstração em `vbf_nsw_test.go`,
incluindo `TestOpenVariantNSWLayout`/`TestOpenRealVBFNSW` com
`FFX_NSW_ROOT`). Depois de aberto, a leitura é idêntica nas duas variantes.

> O layout foi reconstruído empiricamente: formato de autoria
> desconhecida, conferido contra os `.vbf` reais (assinatura, índice,
> blocos e MD5 do cabeçalho).

## Funções principais

- `Open(filePath)` — valida magic e MD5 do header, detecta a variante e
  carrega o índice; devolve `*Archive`. Cabeçalho quebrado devolve
  `ErrCorrupt` em vez de estourar.
- `ProbeFile(filePath)` — inspeção leve do cabeçalho sem montar o índice;
  devolve `Probe` com `Size`, `HeaderLen` e `NumFiles`.
- `a.Entry(name)` / `a.Has(name)` / `a.IsDir(dir)` — lookup por nome
  normalizado.
- `a.List(dir)` / `a.Paths()` / `a.FilesUnder(dir)` — navegação da árvore
  virtual.
- `a.Read(name)` / `a.ReadEntry(e)` — lê um arquivo inteiro (descomprime
  os blocos sob demanda).
- `a.ExtractEntry(e, destPath)` — extrai para disco (com limite de
  tamanho; sem deixar `.tmp`).
- `a.Close()`, `a.Path()`, `a.Len()`, `a.Size()` — metadados.
- Tipos `Archive`, `Entry`, `Node`; constante `Magic`.

Erros esperados: `ErrNotVBF`, `ErrCorrupt`, `ErrNotFound`, `ErrTooLarge`.
A leitura de um arquivo inteiro em memória respeita `MaxDecodeBytes`
(64 MiB); acima disso devolve `ErrTooLarge`.

## Uso na app

O `.vbf` é a fonte ORIGINAL dos binários do jogo: os pacotes de formato
resolvem os arquivos dentro do container via `common.FileAccessor`/
`FileSource` quando o usuário aponta para o jogo instalado (Steam) ou para o
dump do Switch (`romfs`), e as edições são salvas em `mods/` fora do
container (no NSW sob `mods/nsw/<TITLE_ID>/romfs/...`). Só o **container** é
somente leitura: entradas de texto abertas pelo navegador de container
(`events`, `battletext`, `cloud`, `tutorial`, `menumain`, `help`, `macro`,
`objects`, `lockit`) são editáveis e o **Salvar grava em `mods/`** — mesmo
tratamento do PSARC, sem escrita nem inserção direta no `.vbf`; o PSARC é
reempacotado à parte pelo **Empacotar PSARC**.

O alerta de arquivos de `mods/` sem contraparte compara o caminho canônico com
a união dos índices de todos os containers — aceitando o prefixo próprio do
container (`common_data/` no `Common_Data.vbf` do Switch, `metamenu/` etc.,
pela mesma régua do matcher) — e com a árvore `data/` da plataforma ativa (mais
`data/common`). Só é órfão quando não existe em nenhum deles.
