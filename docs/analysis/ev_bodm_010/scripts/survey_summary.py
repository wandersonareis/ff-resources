#!/usr/bin/env python3
"""Resumo compacto do survey.json (evita o dump gigante de anomalias)."""
import json
from collections import Counter
from pathlib import Path

p = Path(__file__).resolve().parents[1] / "survey.json"
d = json.loads(p.read_text(encoding="utf-8"))

vanm_files = [e for e in d if e["vanm"]]
vanm_recs = sum(e["vanm"] for e in d)
quads = sum(len(e["quads"]) for e in d)
div_q = sum(1 for e in d for q in e["quads"] if q["dup_bad"])
clean_q = quads - div_q
no_quad = sum(1 for e in d for a in e["anomalies"] if "nenhum quad" in a)
unpaired = [e["file"] for e in d if (e["vanm"] > 0) != (e["veff"] > 0)]

print(f"arquivos .xfv .............. {len(d)}")
print(f"com vanm+veff .............. {sum(1 for e in d if e['vanm'] and e['veff'])}")
print(f"so com veff (sem vanm) ..... {sum(1 for e in d if not e['vanm'] and e['veff'])}")
print(f"registros vanm ............. {vanm_recs}")
print(f"quads detectados ........... {quads}")
print(f"  duplicatas OK ............ {clean_q}")
print(f"  duplicatas divergem ...... {div_q}")
print(f"vanm sem quad detectado .... {no_quad}")
print(f"vanm/veff despareados ...... {len(unpaired)}")
print("\nQUADS POR ARQUIVO (topo):")
for k, v in Counter(len(e["quads"]) for e in vanm_files).most_common(12):
    print(f"  {k:3d} quad(s): {v:3d} arquivos")
print("\nARQUIVOS COM VANM SEM QUAD:")
for e in d:
    for a in e["anomalies"]:
        if "nenhum quad" in a:
            print(f"  {e['file']}  {a}")
            break
print("\nEXEMPLOS DE QUAD COM DUPLICATAS DIVERGENTES:")
n = 0
for e in d:
    for q in e["quads"]:
        if q["dup_bad"] and n < 5:
            print(f"  {e['file']}  {q['vanm']} @0x{q['abs']:X} u={[round(x,4) for x in q['u']]} v={[round(x,4) for x in q['v']]}")
            n += 1
