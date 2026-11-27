# Visualizador de quads `vanm`/`veff`

Ferramenta local, sem dependências, para inspecionar e editar os retângulos
de textura dentro de um `.xfv`. Abre direto no navegador.

## Como usar

```powershell
cd docs/analysis/ev_bodm_010/viewer
python -m http.server 8080
```

Abra `http://localhost:8080/` e clique em **Carregar exemplo** (`ev_bodm_010`).
Para qualquer outro arquivo, use **Abrir .xfv** e, opcionalmente, **Abrir
textura .png** (o `.vtex.png` extraído pelo app).

O painel mostra:

1. **Visão geral** — contagem de registros, quads e avisos de compatibilidade.
2. **Textura / retângulos UV** — cada quad desenhado sobre a textura 512×256.
3. **Cena / posições** — os campos `pos.xy`, mostrando onde cada pedaço fica
   na tela e o quanto um está distante do outro.
4. **Quads detectados** — clique para selecionar; mostra UV em pixels e `pos`.
5. **Editar quad** — altere `u0/v0/u1/v1` e `x0/y0/x1/y1`, clique em
   **Aplicar ao bytes** e depois **Baixar .xfv alterado**. Os campos
   duplicados em +20/+24 são sincronizados automaticamente.

## Levantamento de compatibilidade (168 `.xfv`)

Resultado de `scripts/survey_xfv.py` + `scripts/survey_summary.py`
(dados completos em `../survey.json`):

|_item_ | valor |
|---|---|
| arquivos `.xfv` | 168 |
| com `vanm` + `veff` | 72 |
| só com `veff` (sem `vanm`) | 96 |
| registros `vanm` | 432 |
| quads detectados | 628 |
| quads com duplicatas íntegras | 628 (100%) |
| registros `vanm` sem quad detectável | 2 (o mesmo registro em duas cópias) |

Conclusões:

- **Nenhum `.xfv` tem `vanm` sem `veff`**. Sempre que há modelo, há efeito.
- O inverso não é verdadeiro: 96 arquivos têm `veff` sem nenhum `vanm`
  (animações que só usam texturas/`vmdl`). O visualizador lida com isso
  mostrando zero quads e nenhum aviso de erro.
- O layout de 4 vértices × 28 bytes, com `pos.xy` e `uv.xy` em float16 LE e
  campos duplicados em +20/+24, **é o mesmo nos 628 quads encontrados** —
  inclusive em quads de 1 px de largura e em quads com `pos.x ≈ −25`.
- A única exceção é `v2626257cfd2783` em `vfx/menu/read/title_logo`
  (presente nas cópias `mods/part1` e `part1`): tem UV degenerado
  (`v = 0`, `u > 1`), então é sinalizado como **"fora"** e não entra na edição.

Isso significa que a detecção pode ser aplicada a qualquer `.xfv` sem risco:
quando o formato não se aplica, nada é exibido/editado em vez de gerar
corrupção. A limitação é apenas esse registro degenerado e os arquivos sem
`vanm`.

## Limitação de edição (importante)

O editor **não cria retângulos novos**: apenas move e redimensiona os quads
existentes. Adicionar um 3º quad ao local exigiria reconstruir a malha `vmdl`
(vértices, índices, contadores, tabela de seções, tamanho do registro WPD e um
nó `DrawResource` novo no `veff`), o que não pode ser validado aqui.

Reaproveitar um quad de outro elemento também não serve: cada `vanm` tem seu
próprio nó de animação no `veff`, então a nova linha herdaria a animação
errada. É o caso do 6º quad da versão japonesa — ele é o segundo kanji do nome
do dia (`v184be5d868cc95`), com animação própria, não um quad do local.

O ganho de espaço vem de **realocar os retângulos existentes e aumentar
largura/altura**, como o japonês fez ao mover o "Day" para perto do "11". Se a
tradução ainda não couber, ela precisa ser encurtada — o arquivo não pode ser
modificado além disso.
