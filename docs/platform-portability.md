# Portabilidade de texto entre plataformas (`gtk1`)

**Estado:** teste único de portabilidade entre plataformas das chaves `gtk1` e das camadas de dedupe do pacote `internal/shared/textkey`, gated por `TEXTKEY_PORTABILITY=1`.
Nada de dado de jogo entra no worktree/git: as árvores materializadas e os caches de linhas ficam em `%TEMP%\opencode\platform-portability` (ou `TEXTKEY_PORTABILITY_TMP`) e este documento só leva contagens e percentuais.

**Isolamento:** o teste roda no worktree `F:\ff-resources-wt\generic-text-key` (branch `feat/generic-text-key`) porque o pacote internal/shared/textkey ainda não está commitado.

**Versões:** dedupe de plataforma v1 (`PlatformDedupeVersion`), dedupe de conteúdo v2 (`DedupeVersion`), prefixo `gtk1`.

## 1. Plataformas por jogo

| jogo | plataformas | origem | complementos | linhas |
|---|---|---|---|---|
| FFX | steam, ps3, ps4, nsw | steam | ps3, ps4, nsw | 2.149.512 |
| FF13 | steam, ps3, x360 | steam | ps3, x360 | 2.309.242 |

No FF13 o PC é a plataforma `win32` (rótulo `steam` nas tabelas) e as demais são `ps3` e `x360`; o FF13 é lido por part (`part1`..`part3`), cada uma com as três plataformas. No FFX as plataformas são `steam`, `ps3`, `ps4` e `nsw`, lidas por versão (`ffx`, `ffx2`, `lastmiss`, `eternalcalm`).

### 1.1 Fontes lidas

| jogo | unidade | plataforma | linhas | arquivos | puladas sem idioma | erros de leitura | .bin não-texto | WPD sem ZTR | erros de parse | decode fallback |
|---|---|---|---|---|---|---|---|---|---|---|
| FFX | — | steam | 657.709 | - | - | - | - | - | - | - |
| FFX | — | ps3 | 498.736 | - | - | - | - | - | - | - |
| FFX | — | ps4 | 477.663 | - | - | - | - | - | - | - |
| FFX | — | nsw | 515.404 | - | - | - | - | - | - | - |
| FF13 | part1 | steam | 297.646 | 8.936 | 569 | - | - | 524 | - | - |
| FF13 | part1 | ps3 | 74.267 | 2.361 | 25 | - | - | 524 | - | - |
| FF13 | part1 | x360 | 144.287 | 2.441 | 32 | 15 | - | 536 | - | - |
| FF13 | part2 | steam | 573.438 | 6.260 | 1.474 | - | - | 74 | - | - |
| FF13 | part2 | ps3 | 237.849 | 2.761 | 643 | - | - | 59 | - | - |
| FF13 | part2 | x360 | 237.745 | 2.753 | 643 | - | - | 59 | - | - |
| FF13 | part3 | steam | 542.692 | 9.148 | 234 | - | - | - | - | - |
| FF13 | part3 | ps3 | 100.695 | 1.664 | 117 | - | - | - | - | - |
| FF13 | part3 | x360 | 100.623 | 1.661 | 117 | - | - | - | - | - |

Contadores por fonte, sem mascarar: `erros de leitura` conta `ReadSource` que falhou, `.bin não-texto` conta `.bin` que não é WPD, `WPD sem ZTR` conta `.bin` WPD sem registro ZTR e `decode fallback` conta linhas decodificadas como bytes crus. O levantamento de referência registrava **110 arquivos ilegíveis no FF13 part1/x360** e **9 `.bin` não-texto no PS3**; os contadores acima são desta execução (arquivos com o mesmo problema podem cair em categorias diferentes conforme o leitor).

## 2. Portabilidade por par

### FFX

#### ffx

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 141.467 | 97,8% | 99,5% | 3.259 | 681 | 12.343 |
| steam→ps4 | 104.746 | 72,4% | 99,9% | 39.980 | 73 | 237 |
| steam→nsw | 141.196 | 97,6% | 98,9% | 3.530 | 1.619 | 3.973 |

#### ffx2

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 125.264 | 60,2% | 96,5% | 82.828 | 4.570 | 13.270 |
| steam→ps4 | 153.041 | 73,5% | 99,8% | 55.051 | 356 | 513 |
| steam→nsw | 198.510 | 95,4% | 98,6% | 9.582 | 2.795 | 13.812 |

#### lastmiss

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 4.549 | 25,9% | 99,1% | 13.041 | 43 | 235 |
| steam→ps4 | 5.515 | 31,4% | 99,9% | 12.075 | 6 | 6 |
| steam→nsw | 5.728 | 32,6% | 99,4% | 11.862 | 32 | 36 |

#### eternalcalm

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 1.172 | 98,8% | 98,8% | 14 | 14 | 21 |
| steam→ps4 | 883 | 74,5% | 100,0% | 303 | 0 | 0 |
| steam→nsw | 1.181 | 99,6% | 99,6% | 5 | 5 | 5 |

**Agregado do jogo:**

| par | grupos portáteis | % origem | % complemento | só origem | só complemento |
|---|---|---|---|---|---|
| steam→ps3 | 272.452 | 73,3% | 98,1% | 99.142 | 5.308 |
| steam→ps4 | 264.185 | 71,1% | 99,8% | 107.409 | 435 |
| steam→nsw | 346.615 | 93,3% | 98,7% | 24.979 | 4.451 |

### FF13

#### part1

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 53.025 | 49,3% | 100,0% | 54.579 | 20 | 0 |
| steam→x360 | 53.025 | 49,3% | 100,0% | 54.579 | 20 | 0 |

#### part2

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 196.064 | 83,2% | 98,8% | 39.672 | 2.421 | 80 |
| steam→x360 | 196.064 | 83,2% | 98,8% | 39.672 | 2.421 | 342 |

#### part3

| par | grupos portáteis | % origem | % complemento | só origem | só complemento | identidades divergentes |
|---|---|---|---|---|---|---|
| steam→ps3 | 84.729 | 36,8% | 100,0% | 145.384 | 24 | 0 |
| steam→x360 | 84.726 | 36,8% | 100,0% | 145.387 | 24 | 0 |

**Agregado do jogo:**

| par | grupos portáteis | % origem | % complemento | só origem | só complemento |
|---|---|---|---|---|---|
| steam→ps3 | 333.818 | 58,2% | 99,3% | 239.635 | 2.465 |
| steam→x360 | 333.815 | 58,2% | 99,3% | 239.638 | 2.465 |

## 3. Cruzamento com o levantamento (união de hashes)

Método do levantamento de referência: união de hashes por plataforma e interseção global, sem separar locale. Serve para cruzar os números; a tabela da seção 2 é a medida por grupo de conteúdo (locale-aware).

### FFX

| unidade | par | hashes compartilhados | % origem | % complemento | hashes origem | hashes complemento |
|---|---|---|---|---|---|---|
| — | ps3→nsw | 249.206 | 96,7% | 75,7% | 257.842 | 329.244 |
| — | ps3→ps4 | 215.595 | 83,6% | 87,8% | 257.842 | 245.536 |
| — | ps4→nsw | 242.242 | 98,7% | 73,6% | 245.536 | 329.244 |
| — | steam→nsw | 325.285 | 95,9% | 98,8% | 339.290 | 329.244 |
| — | steam→ps3 | 252.819 | 74,5% | 98,0% | 339.290 | 257.842 |
| — | steam→ps4 | 245.123 | 72,2% | 99,8% | 339.290 | 245.536 |

### FF13

| unidade | par | hashes compartilhados | % origem | % complemento | hashes origem | hashes complemento |
|---|---|---|---|---|---|---|
| part1 | ps3→x360 | 51.997 | 100,0% | 100,0% | 51.997 | 51.997 |
| part1 | steam→ps3 | 51.985 | 60,6% | 100,0% | 85.741 | 51.997 |
| part1 | steam→x360 | 51.985 | 60,6% | 100,0% | 85.741 | 51.997 |
| part2 | ps3→x360 | 185.402 | 100,0% | 100,0% | 185.402 | 185.402 |
| part2 | steam→ps3 | 184.246 | 82,5% | 99,4% | 223.357 | 185.402 |
| part2 | steam→x360 | 184.246 | 82,5% | 99,4% | 223.357 | 185.402 |
| part3 | ps3→x360 | 83.675 | 100,0% | 100,0% | 83.676 | 83.675 |
| part3 | steam→ps3 | 83.652 | 37,0% | 100,0% | 226.005 | 83.676 |
| part3 | steam→x360 | 83.651 | 37,0% | 100,0% | 226.005 | 83.675 |

## 4. Textos específicos de plataforma

Entradas que não são portáveis com a origem: só existem na origem, ou só em complementos (sem a origem). Nunca são colapsadas.

### FFX

| unidade | plataforma | entradas específicas |
|---|---|---|
| ffx | steam | 100 |
| ffx | ps3 | 1.494 |
| ffx | ps4 | 112 |
| ffx | nsw | 1.765 |
| ffx2 | steam | 3.361 |
| ffx2 | ps3 | 7.750 |
| ffx2 | ps4 | 518 |
| ffx2 | nsw | 3.364 |
| lastmiss | steam | 12.847 |
| lastmiss | ps3 | 55 |
| lastmiss | ps4 | 6 |
| lastmiss | nsw | 33 |
| eternalcalm | ps3 | 21 |
| eternalcalm | nsw | 5 |

### FF13

| unidade | plataforma | entradas específicas |
|---|---|---|
| part1 | steam | 145.172 |
| part1 | ps3 | 20 |
| part1 | x360 | 20 |
| part2 | steam | 84.584 |
| part2 | ps3 | 2.468 |
| part2 | x360 | 2.468 |
| part3 | steam | 341.262 |
| part3 | ps3 | 24 |
| part3 | x360 | 24 |

## 5. Caso FF13: mesma identidade, hash diferente

A identidade fina do FF13 é a chave sem `platform` e sem `xxh64` (title, version, part, locale, path, variant, order, raw). Quando a mesma identidade aparece em plataformas diferentes com hashes diferentes, o texto NÃO é 100% portável: o `PlatformDedupe` registra a divergência e mantém as entradas nos específicos, nunca as colapsa em canônica/alias.

| part | divergências | dentro da mesma plataforma | por par (variante bruta) | por par (variante→idioma) |
|---|---|---|---|---|
| part1 | 0 | 0 | 0 | 0 |
| part2 | 342 | 0 | steam→ps3=80, steam→x360=342 | 0 |
| part3 | 0 | 0 | 0 | steam→ps3=6, steam→x360=6 |

O part3 usa siglas de áudio diferentes no Steam (`a`/`v`) e no console (`u`): com a variante bruta as identidades nem casam, então a coluna normalizada repete o agrupamento com a sigla convertida para o idioma. O part2 é o caso conhecido que aparece com a variante bruta.

## 6. Dedupe de plataforma + conteúdo

### 6.1 Plataforma v1 (`PlatformResult`)

| jogo | canônicas | aliases | específicos | divergências |
|---|---|---|---|---|
| FFX | 357.967 | 1.759.895 | 31.431 | 52.101 |
| FF13 | 333.818 | 1.329.362 | 576.042 | 342 |

### 6.2 Conteúdo v2 (`ContentPool`/`Builder`)

Aplicado sobre o conjunto deduplicado por plataforma (canônicas + aliases + específicas, via `ByPlatform`), com uma pool por `title+version+part` (o locale entra na tupla do pool): jogos, versões e parts nunca compartilham pool.

| jogo | entradas | literais | refs | entradas de pool | redução |
|---|---|---|---|---|---|
| FFX | 2.149.293 | 381.037 | 1.768.256 | 381.037 | 0,820 |
| FF13 | 2.239.222 | 575.918 | 1.663.304 | 575.918 | 0,740 |

#### FFX por escopo

| escopo (title/version/part) | entradas | literais | refs | pool |
|---|---|---|---|---|
| FFX/ffx/— | 947.647 | 147.019 | 800.628 | 147.019 |
| FFX/ffx2/— | 1.153.198 | 215.147 | 938.051 | 215.147 |
| FFX/lastmiss/— | 43.424 | 17.666 | 25.758 | 17.666 |
| FFX/eternalcalm/— | 5.024 | 1.205 | 3.819 | 1.205 |

#### FF13 por escopo

| escopo (title/version/part) | entradas | literais | refs | pool |
|---|---|---|---|---|
| FF13/hd/part1 | 446.180 | 107.624 | 338.556 | 107.624 |
| FF13/hd/part2 | 1.049.032 | 238.157 | 810.875 | 238.157 |
| FF13/hd/part3 | 744.010 | 230.137 | 513.873 | 230.137 |

## 7. Resumo consolidado

| jogo | linhas | hashes únicos (soma das plataformas) | % origem por par | % complemento por par | pool de conteúdo | redução |
|---|---|---|---|---|---|---|
| FFX | 2.149.512 | 1.171.912 | 73,3% 71,1% 93,3% | 98,1% 99,8% 98,7% | 381.037 | 0,820 |
| FF13 | 2.309.242 | 1.058.803 | 58,2% 58,2% | 99,3% 99,3% | 575.918 | 0,740 |

**Total de linhas lidas:** 4.458.754.

## 8. Observações

- As chaves `gtk1` existem no pacote `internal/shared/textkey`, mas **não há ligação com o app**: nenhum serviço, tela ou formato de exportação as consome. Este teste valida o pacote contra o corpus e **não muda isso**.
- **Colisão de hash** aqui é a mesma tupla `(locale, xxh64)` com texto diferente (o contrato do `ContentPool`); o mesmo hash em locales diferentes é o compartilhamento source/target previsto pelo desenho. Nenhuma colisão foi aceita: o teste falha se `PlatformDedupe.Add`, `ContentPool.Intern` ou `Dictionary.Add` acusarem.
- **Textos vazios**: no FFX linhas de texto vazias são puladas; no FF13 toda linha do `.ztr` entra (inclusive vazia), como no levantamento de referência. Linhas com o mesmo ID lógico repetido são idempotentes no dicionário.
- O `order` é ordinal dentro do escopo: `TextRow.Index` no FFX, o índice da linha no `.ztr` no FF13. O `variant` é vazio no FFX e a sigla de áudio no FF13; o `raw` é o `Name` da row no FFX e o ID do ZTR no FF13.
- A leitura de cada plataforma do FFX roda em processo próprio (`TestFFXReadHelper`): o estado global dos readers do FFX não é resetável entre plataformas na mesma execução (ler duas plataformas juntas muda a contagem de linhas). O FF13 é lido no mesmo processo, como no levantamento de referência.
- Os números da seção 3 são o método do levantamento de referência (união de hashes por plataforma, interseção global): devem casar com ele. Os da seção 2 agrupam por `(title, version, part, locale, xxh64)` e contam cada grupo uma vez — um hash que aparece em vários locales conta em cada um, por isso os percentuais diferem dos da seção 3.

## 9. Reprodução

Da raiz do worktree, com as fontes reais disponíveis:

```powershell
$env:TEXTKEY_PORTABILITY=1
go test ./internal/shared/textkey/portability -run TestPlatformPortability -v -timeout 120m
```

Saídas opcionais por ambiente:

| env | default | função |
|---|---|---|
| TEXTKEY_FFX_CONFIG | `F:\ff-resources\apps\ffx\bin\config\config.json` | config do FFX (steam/ps3/ps4) |
| TEXTKEY_FFX_NSW_DUMP | `C:\Users\wande\AppData\Roaming\yuzu\dump\0100FE500D0CA000` | dump do NSW (title ID na pasta) |
| TEXTKEY_FF13_CONFIG | `F:\ff-resources\apps\ff13\ff13.config.json` | config do FF13 (part1..3 × steam/ps3/x360) |
| TEXTKEY_FF13_PART3_X360 | `D:\Mestre\Compressed\Lightning Returns - Final Fantasy XIII (USA) (Xbox 360)` | raiz explícita do part3 x360 |
| TEXTKEY_PORTABILITY_TMP | `%TEMP%\opencode\platform-portability` | árvores materializadas, cache e log bruto (fora do worktree) |
| TEXTKEY_PORTABILITY_DOCS | `<worktree>\docs` | destino dos artefatos |
| TEXTKEY_PORTABILITY_GAMES | `ffx,ff13` | subconjunto de jogos |

