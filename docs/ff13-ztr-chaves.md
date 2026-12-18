# FF13 — chaves `.ztr` entre plataformas e estratégia de chave para portabilidade

**Estado:** analisado e medido (varredura read-only de 13.676 arquivos `.ztr`,
0 erros de parse); **fusão de plataformas adiada por decisão** — a tela de
export de texto mantém **plataforma exclusiva** nesta sessão (ver
`docs/plano-export-texto.md`). A estratégia de chave da seção 2 é o *design*
para a futura fusão, não código desta sessão.
**Origem:** validar as chaves dos `.ztr` do FF13 (steam × ps3 × x360) antes de
decidir se as plataformas podem ser fundidas num export único.

Plataformas do FF13: `win32` (Steam), `ps3`, `x360` — **não há PS4** na
trilogia (`internal/families/white/profile/common/platform.go`).

## 1. O achado (medido)

### 1.1 A chave `.ztr` crua não é um ID global

Cada `.ztr` é um dicionário de pares `(chave, linha)`. **Todas as 101.949
chaves únicas** das três plataformas começam com `$` (0 exceções). Estrutura:
`$<idUnidade>_<linha><sufixo>` — ex. `$ecomn000_010nl`, `$a_26_1_ps`; os
sufixos `_ps`/`_xb` marcam literalmente a variante PlayStation/Xbox. Os valores
trazem tags (`{END}`, `{NL:40:72}`, `{CLR:...}`, `{BTN:...}`…).

**A chave crua não é única** — nem dentro de uma plataforma, nem entre elas:

| Escopo | Colisão (mesma chave, conteúdo diferente) |
|---|---|
| steam, partes fundidas | 15.522 eventos same-language — **98,7% cross-part** (FF13 / FF13-2 / LR reusam o mesmo namespace `$`; ex. `$abeg_eff_002` = "Retry option locked!" no part2, "Lightning begins…" no part3) + **~207 within-part reais** |
| steam part1 (within-part) | ~207 (202 zona-vs-zona + 5 mesma-part/diretório): unidades diferentes redefinem a mesma chave — ex. `$avpek021_010sz` definido em `ac_vpek_021` **e** em `ac_vpek_043`, ambas de `zone/z004`, com diálogos diferentes |

### 1.2 Entre plataformas (part2 — a única parte comum nesta máquina)

Conjuntos de chaves: steam(415 unidades) ⊃ x360(366) ⊃ ps3(337). **Nenhuma
chave exclusiva de console** em relação ao steam; mas o **steam tem chaves que
os consoles não têm** (e part1/part3 são só do steam aqui).

| plataforma | chaves NOVAS (ausentes no steam) | colisões (mesma chave, conteúdo diferente) |
|---|---|---|
| **ps3** | **21** — DLC `$dlcm_*` + coliseu `$f_colo_*`, todas em `resident/system` | **~1.750** (1.274 stubs + 476 rewordings reais) |
| **x360** | **6** — tutorial do coliseu (jp) `$tk0071ac_tu_01…06`, em `zone/z0071` | **~2.355** (1.483 stubs + 872 reais) |

- **Stubs (67% das colisões):** o console grava a **própria chave** como texto
  da linha; o steam tem a string real (ex. `$acc_075_000`: steam = "Stiltzkin's
  Diary…", ps3/x360 = o literal `$acc_075_000`).
- **Diferenças reais (33%):** localização reescrita, concentrada em
  `resident/fragment` (lore/bestiário) e diálogo de zona — o chinês é o pior
  caso (ex. `$fgcm_bjaa_h001`: steam e ps3 traduzem a mesma frase com
  palavras diferentes).
- **Estrutura:** os `resident/system/*.ztr` de **ps3 e x360 são byte a byte
  idênticos entre si** (mesmo MD5) e **diferem do steam** — os dois consoles
  compartilham um build de texto; o build PC/Steam é outro. O x360 ainda tem
  arquivos de zona que faltam no ps3.

### 1.3 Por que o app não quebra com isso (e onde quebraria)

A chave do app **não é** a chave `.ztr` crua: é `partN/<dir>/<base>` (+
variante de áudio `u/c/a/v`), montada em
`internal/families/white/service/export/export.go` (`ExportEntryRows` →
`dto.WithVariantPrefix`). As ~207 colisões within-part viram chaves **distintas**
(unidades diferentes ⇒ `<dir>/<base>` diferente) — por isso o app é seguro hoje.

**O problema aparece na fusão de plataformas:** a chave do app **não inclui a
plataforma** (ela entra só no *nome do arquivo* do artefato, via
`common.DataSubdir`, e no cabeçalho JSON, informativo). O export acumula num
`map[unit.ID]` (`export.go:270`) e **sobrescreve calado** entradas de mesmo id.
Fundir steam+ps3+x360 portanto:

- coloca **conteúdo diferente sob a mesma chave** (as ~1.750/~2.355 colisões) —
  uma versão de plataforma é perdida sem aviso; e
- apresenta as chaves **exclusivas de console** (DLC/coliseu) como se fossem
  neutras — o tradutor traduziria texto que não existe em todas as plataformas.

## 2. Estratégia de chave para portabilidade (design da futura fusão)

O objetivo é **portabilizar texto entre plataformas com segurança**: um
tradutor edita uma vez e o artefato vale para steam/ps3/x360. Para isso, num
**dicionário único** — válido dentro de mesma plataforma+jogo *e* entre
plataformas — valem três ideias combinadas.

### 2.1 Chave criada (como no FFX), não a chave crua

A chave `.ztr` crua (`$…`) é **local ao contexto**: colide dentro de uma parte
(~207) e entre plataformas (mesma chave, texto diferente). Ela **não serve** de
identidade global. O que torna o texto portável é uma **chave criada**, no
modelo que o FFX já usa (`SourceKey` = hash do texto-fonte + ocorrência +
nome): uma identidade estável derivada do **conteúdo**, não do nome do arquivo
nem da plataforma. Com ela, a mesma frase ocupa o mesmo slot em qualquer
plataforma, e slots diferentes ficam diferentes.

### 2.2 Dedupe por conteúdo — independente de chave e de plataforma

O dedupe precisa ser ajustado para colapsar **conteúdo idêntico por hash**,
**independente da chave e da plataforma**: textos iguais (mesmo hash de
conteúdo) viram **uma única entrada** (as repetições voltam como refs `$hash`),
por mais chaves, unidades ou plataformas de onde venham. É o que evita
**inflar o export com milhares de chaves somadas de todas as plataformas** — a
mesma frase presente em N edições entra **uma vez** no artefato, e não N vezes.
Hoje o dedupe é por-arquivo e só do idioma fonte (e o JSON v3, formato padrão
atual, **não dedupla**); a fusão exige dedupe por conteúdo atravessando
chaves/plataformas.

### 2.3 Dicionário: chave crua primeiro, chave do app no desempate

O dicionário único combinaria as duas chaves, nesta ordem:

1. **chave `.ztr` crua primeiro** — é o slot **portável**: a mesma frase
   mapeia para o mesmo `$…` entre plataformas (é o que permite portabilizar);
2. **chave do app no desempate** — quando a chave crua **se repete com conteúdo
   diferente** (as ~207 within-part e as colisões entre plataformas), a chave do
   app (`partN/<dir>/<base>` + plataforma) **desempata**: as entradas ficam
   separadas, em vez de uma sobrescrever a outra.

Assim o dicionário preserva a portabilidade (chave crua) **sem** perder
informação nas colisões (desempate pela chave do app), e o dedupe por conteúdo
(2.2) removes as duplicatas reais.

### 2.4 O que a fusão exigiria (fora desta sessão)

- **Plataforma por entrada** no schema do artefato (hoje o campo `platform` do
  JSON é **por documento**, um único valor — `shared/artifact/json/v3.go`).
- **Resolução mesmo-chave/conteúdo-diferente** (chave criada + desempate 2.3).
- **Import ciente de plataforma** (hoje aplica na plataforma **ativa**, sem
  roteamento por plataforma — `service/text/textimport_rest.go`).
- **Marcação explícita de disponibilidade** (chaves exclusivas de console:
  DLC/coliseu não podem ser apresentadas como neutras).
- **Não** pode usar a chave `.ztr` crua como chave de fusão sozinha.

## 3. Decisão desta sessão

**Manter plataforma EXCLUSIVA no FFX e no FF13.** A tela de export de texto
exporta **uma plataforma por vez** (seletor exclusivo na aba Data). A fusão de
plataformas fica para uma sessão dedicada, sobre a estratégia da seção 2.

## 4. Evidência e logs

Varredura read-only (subagente), 13.676 arquivos `.ztr`, **0 erros** de
parse/decode. Logs preservados em
`C:\Users\wande\AppData\Local\Temp\opencode\ff13-keycheck\`: `panorama.txt`,
`steam-store-summary.txt`, `part2-compare.log` (4.105 blocos),
`ps3/x360-newkeys.log`, `ps3/x360-collisions.log`, `perlang-details.log`,
`verify-rawbytes.log` (prova em bytes dos stubs + cross-part + reuso de zona),
`sample-dump.txt`.

**Ressalvas:** a comparação entre plataformas cobre só a **part2** (única parte
comum nesta máquina) e o idioma `_us` como corte principal; part1/part3 de
console não estão presentes (e `part3|x360` nem está configurado). As 4–7
chaves divergentes do steam sobre os consoles são **piso** — o número real de
diferenças pode ser maior com part1/part3 de console.