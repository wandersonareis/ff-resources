# Plano: pipeline de preparação dos containers no export multi (FFX)

**Estado:** em execução na worktree `feat/ffx-multi-export-pipeline`.
**Escopo:** `internal/families/ffx/service/multi_export.go` (backend do FFX) +
log de benchmark no log de ação `export-multi`. Sem mudança de UI (o painel
de progresso já mostra cada step pelo próprio estado, inclusive dois steps
`running` ao mesmo tempo).

## 1. Problema

No export multi do FFX (`ExportMultiText`) cada plataforma é preparada e
lida em sequência no mesmo loop:

```
steam: prepara -> lê versões
ps3:   prepara -> lê versões
ps4:   prepara -> lê versões
nsw:   prepara -> lê versões
```

A preparação de container (`.vbf`/PSARC -> índice + árvore temporária de
texto) é I/O-bound e demora; enquanto ela roda, a leitura/export dos
arquivos já preparados poderia estar adiantada. Hoje a leitura só começa
depois que a preparação daquela plataforma termina, e a preparação da
próxima só começa depois que a leitura da anterior termina.

## 2. Comportamento desejado (pipeline)

- **Preparação:** um único produtor, **estritamente sequencial** (uma
  plataforma/container por vez, na ordem selecionada). Terminou a carga do
  primeiro container, começa a carga do próximo; o produtor **não espera o
  export** — pode enfileirar todos os containers selecionados.
- **Export/leitura:** um único consumidor, **estritamente sequencial** (na
  ordem da fila, plataforma-major). O export de uma plataforma **espera** a
  carga daquela plataforma terminar; se ela já estiver preparada, começa na
  hora. Enquanto o consumidor exporta a plataforma `i`, o produtor prepara a
  `i+1`.
- **Sem paralelismo de export:** nunca duas leituras/exportações ao mesmo
  tempo. Além do I/O, a leitura mexe em estado global (gtk1/keys, caches,
  árvore ativa, PSARC ativo) que não é seguro compartilhar entre exports;
  paralelizar o export poderia embaralhar keys ou conflitar no gtk1.
- **Sem paralelismo de carga:** a carga dos containers também continua uma
  por vez para não brigar por I/O (disco/temp).
- **Limpeza:** cada árvore temporária preparada é removida quando o export
  daquela plataforma termina (como hoje). Em erro/saída antecipada, limpar o
  que ficou pendente.
- **Isolamento de estado:** a goroutine de preparação não pode tocar os
  globals que o export altera (`GameFilesRoot`, `CurrentPlatform`,
  `CurrentGameVersion`, `DisableMods`, `activePsarc`, caches de view). A
  preparação hoje (`multiPlatformRoot`/`materializeTextTree`/`BuildIndex`/
  `IsServableRel`/`ref.Read`) trabalha com a plataforma/raiz passadas por
  parâmetro e handles próprios (VBF/PSARC abertos pelo próprio índice), então
  é mantida pura em relação a esses globals.

## 3. Desenho técnico

1. Resolver as raízes configuradas (`multiPlatformConfiguredRoot`) no thread
   do export, antes de disparar o produtor (leitura leve do config/snapshot,
   sem mutar estado global); o job de cada plataforma guarda
   `configuredRoot`/`configuredReason`.
2. Produtor (goroutine única) percorre `platformReads` na ordem:
   `prepStep.Begin` -> `prepareMultiPlatformRoot` (`isGameTreeDir` ou
   `materializeTextTree`) -> `prepStep.End` -> envia resultado
   `{root, cleanup, reason, files, bytes, prepare}` num canal **bufferizado
   com `len(platformReads)`** (assim o produtor nunca bloqueia esperando o
   consumidor e pode carregar todos os containers).
3. Consumidor (thread do `ExportMultiText`) percorre `platformReads` na mesma
   ordem: recebe o resultado do canal (espera a carga se ainda não terminou;
   mede `wait`), se `root != ""` entra na plataforma (`enterMultiPlatform`) e
   lê as versões com `readMultiScopes` exatamente como hoje; restoration e
   `cleanup` (remoção da árvore temporária) no fim do bloco, inclusive em
   erro/panic. Se a carga falhou/sem fonte, registra os escopos pulados como
   hoje.
4. Só depois de consumir todos os resultados (canal fechado) seguem os passos
   de dedupe de plataforma, dedupe de conteúdo e gravação — inalterados.
5. O coordenador ficou em `runMultiPlatformPipeline` (testável com
   `multi_export_pipeline_test.go`):
   - preparações nunca se sobrepõem e seguem a ordem;
   - o produtor consegue preparar todas as plataformas mesmo com o
     consumidor bloqueado na primeira (não espera o export);
   - o consumidor espera a preparação e exporta em ordem, sem sobreposição.
6. UI/progresso: os steps continuam os mesmos (preparo por plataforma +
   leitura por versão×plataforma). Com o pipeline, dois steps podem estar
   `running` ao mesmo tempo (ex.: `Lendo FFX · Steam` e `Preparando PS3`); o
   `MultiExportProgressPanel` renderiza cada linha pelo seu estado, então não
   exige mudança visual. `Batch` já é protegido por mutex.

## 4. Log de benchmark

Adicionar tempos ao log de ação `export-multi` (sempre no resumo, não só em
`VERBOSE_MODE=1`) e linhas `LogVerbose` por plataforma:

```json
"timings": {
  "total_ms": 0,
  "prepare_total_ms": 0,
  "prepare_wall_ms": 0,
  "read_ms": 0,
  "read_wait_ms": 0,
  "dedupe_ms": 0,
  "write_ms": 0,
  "platforms": [
    {
      "platform": "steam",
      "prepare_ms": 0,
      "wait_ms": 0,
      "enter_ms": 0,
      "read_ms": 0,
      "restore_ms": 0,
      "cleanup_ms": 0,
      "consume_ms": 0,
      "files": 0,
      "bytes": 0,
      "versions": [{"version": "ffx", "read_ms": 0}]
    }
  ]
}
```

- `prepare_total_ms`: soma do tempo ativo de preparação (cargas sequenciais).
- `prepare_wall_ms`: relógio do produtor do início da primeira carga ao fim
  da última.
- `read_ms`: relógio do consumidor no bloco de leitura (inclui esperas e
  limpeza).
- `read_wait_ms` / `wait_ms`: tempo que o export ficou bloqueado esperando a
  preparação daquela plataforma (deve ser ~0 exceto a primeira, no pipeline).
- `enter_ms`/`restore_ms`: troca e restauração dos globals da plataforma.
- `read_ms` por plataforma e `versions[].read_ms`: leitura/export de cada
  versão dentro da plataforma.
- `cleanup_ms`: remoção da árvore temporária (`os.RemoveAll`).
- `consume_ms`: `wait + enter + leitura + restore + cleanup` da plataforma.

Harness opt-in `TestMultiExportBenchmarkReal` (`multi_export_bench_test.go`,
skip sem `FFX_MULTI_BENCH_CONFIG`): carrega os caminhos reais do `config.json`
apontado, usa mods/exports/logs temporários, roda
`versions=[ffx, eternalcalm, ffx2, lastmiss]` ×
`platforms=[steam, ps3, ps4, nsw]` com o default do app (JSON, todos os
idiomas, dedupe de conteúdo ligado) e imprime o bloco `timings` do log de
ação.

## 5. Medição (baseline — código atual, sequencial)

Ambiente: Windows, dados reais do `config.json` do app:
- `steam`: árvore extraída local (`F:\ff-resources\apps\ffx\bin\data\steam`),
  sem materialização (`prepare_ms=0`);
- `ps3`: dump `PS3_GAME\USRDIR` com `ffx_ps2/` solto + PSARC (também cai como
  árvore extraída; `prepare_ms=0`, a leitura ainda usa o overlay PSARC);
- `ps4`: dump MULTI com partes `FFX_Data_P*.psarc`/`FFX-2_Data_P*.psarc`
  (materializado: 7918 arquivos, 33.5 MB);
- `nsw`: **sem `NSWGameFilesLocation` no config** — resolve pelo
  `GameExeLocation` (pasta do Steam), achando os `.vbf` do Steam
  (materializado: 10560 arquivos, 42.7 MB). Mesma resolução que o app usa
  nessa configuração.

| Rodada | total | prepare_total | prepare_wall | read | read_wait | dedupe | write |
|---|---:|---:|---:|---:|---:|---:|---:|
| baseline 1 (1ª, fria) | 214115 ms | 24978 | 24978 | 206131 | 0 | 6657 | 1326 |
| baseline 2 (2ª, com breakdown) | 145184 ms | 24556 | 24556 | 136660 | 0 | 7085 | 1438 |

Por plataforma (baseline 2):

| plataforma | prepare | wait | enter | read | restore | cleanup | consume | versões (read ms) |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| steam | 0 | 0 | 0 | 8276 | 0 | 0 | 8276 | ffx 2805 / eternalcalm 34 / ffx2 5084 / lastmiss 351 |
| ps3 | 0 | 0 | 74 | 10059 | 0 | 0 | 10134 | ffx 3798 / eternalcalm 213 / ffx2 5419 / lastmiss 629 |
| ps4 | 9785 | 0 | 1 | 9542 | 0 | 69603 | 79146 | ffx 2750 / eternalcalm 39 / ffx2 6522 / lastmiss 230 |
| nsw | 14770 | 0 | 0 | 8974 | 0 | 5572 | 14547 | ffx 3273 / eternalcalm 54 / ffx2 5461 / lastmiss 184 |

Observações importantes:
- A preparação medida é **24,6 s** (ps4 9,8 s + nsw 14,8 s), serializada antes
  da leitura de cada plataforma.
- O `cleanup_ms` da árvore temporária do PS4 (7918 arquivos) foi **69,6 s**
  nessa rodada (e ~65 s nas seguintes) — muito acima da própria preparação,
  provavelmente Defender/antivírus escaneando os arquivos temporários no
  Windows. Na 1ª rodada (fria) o total foi 214 s por essa variabilidade de
  remoção; é um custo **fora** da preparação e não é alterado por este plano.
- Tempo "ativo" (total − cleanup) no baseline 2: **70,0 s**.

## 6. Medição (depois do pipeline)

| Rodada | total | prepare_total | prepare_wall | read | read_wait | dedupe | write |
|---|---:|---:|---:|---:|---:|---:|---:|
| pipeline 1 | 134905 ms | 23583 | 23584 | 126644 | 0 | 6760 | 1499 |
| pipeline 2 | 134929 ms | 23774 | 23775 | 126782 | 0 | 6670 | 1475 |

Por plataforma (pipeline 1 / pipeline 2):

| plataforma | prepare (1/2) | wait | read (1/2) | cleanup (1/2) | consume (1/2) |
|---|---:|---:|---:|---:|---:|
| steam | 0 / 0 | 0 / 0 | 9991 / 9917 | 0 / 0 | 9991 / 9917 |
| ps3 | 0 / 0 | 0 / 0 | 12519 / 12549 | 0 / 0 | 12655 / 12623 |
| ps4 | 10628 / 10626 | 0 / 0 | 8718 / 8808 | 64849 / 64632 | 73570 / 73441 |
| nsw | 12955 / 13148 | 0 / 0 | 8886 / 8659 | 21539 / 22139 | 30426 / 30799 |

Versões (pipeline 1, read ms):
- steam: ffx 3069 / eternalcalm 55 / ffx2 6412 / lastmiss 454
- ps3: ffx 4546 / eternalcalm 296 / ffx2 6903 / lastmiss 772
- ps4: ffx 3084 / eternalcalm 52 / ffx2 5401 / lastmiss 179
- nsw: ffx 3036 / eternalcalm 37 / ffx2 5636 / lastmiss 174

Resultado:
- **`read_wait_ms = 0` e `wait_ms = 0` em todas as plataformas**: a carga
  (~23,7 s) ficou inteiramente escondida atrás da leitura; o produtor
  preparou ps4 e nsw enquanto o consumidor exportava steam/ps3 (e a árvore
  temporária de cada uma já estava pronta quando o consumidor chegou nela).
- Tempo ativo (total − cleanup): pipeline 1 **48,5 s** / pipeline 2
  **48,2 s** contra **70,0 s** do baseline 2 → **~21,7 s a menos (~31%)** no
  trabalho útil de preparação + leitura.
- Total com cleanup: **~134,9 s** contra **145,2 s** do baseline 2 (~10 s a
  menos); a diferença é menor que os ~24 s de preparação porque o cleanup
  aleatório do PS4/NSW variou entre as rodadas (86 s no pipeline contra 75 s
  no baseline 2). Descontando o cleanup, a melhora é consistente (~31%).
- Resultado idêntico em conteúdo: 9 arquivos, 108882 rows, 80298 common,
  28584 specific, 16 escopos.

## 7. Critérios de aceite / verificação

- Testes unitários atuais do export multi continuam passando
  (`go test ./internal/families/ffx/service -run 'Multi|Dedupe'`).
- Testes novos do pipeline (ordem, sobreposição carga×export, carga
  sequencial, export sequencial, espera pela carga, cleanup em erro).
- Sem data race relevante (`go test -race` no pacote, se o ambiente permitir).
- `task check:ffx`/`task test:ffx` quando aplicável (mudança só backend Go;
  sem mudança de UI).
- `task build:ffx` (binário de uso) depois da última alteração — gate
  obrigatório do AGENTS.md.
- Números baseline × pipeline no log de ação e neste documento.
