#!/usr/bin/env python3
"""Levanta o formato de quads em TODOS os .xfv do projeto.

Para cada arquivo:
  - registros WPD (vtex / vanm / veff / outros)
  - quads detectados em cada vanm (stride 28, float16, campos duplicados)
  - anomalias (sem quad, UV fora de [0,1], stride diferente, duplicatas divergentes)

Saida: survey.json + resumo no stdout.
"""
from __future__ import annotations

import json
import struct
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = Path(r"F:\ff-resources\apps\ff13\bin\data")


def half(h: int) -> float:
    s = -1 if h & 0x8000 else 1
    e = (h >> 10) & 0x1F
    m = h & 0x3FF
    if e == 0:
        return s * (m / 1024.0) * 2**-14
    if e == 31:
        return float("nan")
    return s * (1 + m / 1024.0) * 2 ** (e - 15)


def h2(d: bytes, o: int) -> tuple[float, float]:
    a, b = struct.unpack_from("<HH", d, o)
    return half(a), half(b)


def records(data: bytes) -> list[dict]:
    magic, total = struct.unpack_from(">II", data, 0)
    if magic != 0x57504400:
        return []
    out = []
    for i in range(total):
        o = 16 + i * 32
        out.append({
            "index": i,
            "name": data[o:o + 16].split(b"\0")[0].decode("latin1"),
            "offset": struct.unpack_from(">I", data, o + 16)[0],
            "size": struct.unpack_from(">I", data, o + 20)[0],
            "ext": data[o + 24:o + 32].split(b"\0")[0].decode("latin1").lower(),
        })
    return out


def find_quads(data: bytes, base: int, size: int) -> list[dict]:
    d = data[base:base + size]
    found = []
    for rel in range(0, max(0, len(d) - 112), 4):
        verts = []
        ok = True
        dup_bad = False
        for k in range(4):
            o = rel + k * 28
            p = h2(d, o); u = h2(d, o + 12)
            pd = h2(d, o + 20); ud = h2(d, o + 24)
            if p != pd or u != ud:
                ok = False; break
            if not all(abs(x) < 1000 and x == x for x in p):
                ok = False; break
            if max(abs(x) for x in p) < 0.05:
                ok = False; break
            if not all(0 <= x <= 1.0001 and x == x for x in u):
                ok = False; break
            verts.append((p, u))
        if not ok:
            continue
        us = [v[1][0] for v in verts]; vs = [v[1][1] for v in verts]
        px = [v[0][0] for v in verts]; py = [v[0][1] for v in verts]
        if max(us) - min(us) < 0.0005 or max(vs) - min(vs) < 0.0005:
            continue
        if max(px) - min(px) < 0.05 and max(py) - min(py) < 0.05:
            continue
        found.append({"rel": rel, "abs": base + rel, "dup_bad": dup_bad,
                      "u": [min(us), max(us)], "v": [min(vs), max(vs)],
                      "x": [min(px), max(px)], "y": [min(py), max(py)]})
    unique = []
    for q in found:
        if not unique or q["abs"] - unique[-1]["abs"] >= 28:
            unique.append(q)
    return unique


def main() -> None:
    files = sorted(p for p in DATA.rglob("*.xfv") if p.is_file())
    out = []
    stats = Counter()
    for p in files:
        data = p.read_bytes()
        recs = records(data)
        exts = Counter(r["ext"] for r in recs)
        entry = {
            "file": str(p.relative_to(DATA)).replace("\\", "/"),
            "size": len(data),
            "magic_ok": bool(recs),
            "records": len(recs),
            "vtex": exts.get("vtex", 0),
            "vanm": exts.get("vanm", 0),
            "veff": exts.get("veff", 0),
            "other": sorted(set(exts) - {"vtex", "vanm", "veff"}),
            "quads": [],
            "anomalies": [],
        }
        if not recs:
            entry["anomalies"].append("magic WPD invalido")
        for r in recs:
            if r["ext"] != "vanm":
                continue
            qs = find_quads(data, r["offset"], r["size"])
            for q in qs:
                q["vanm"] = r["name"]
                if q["dup_bad"]:
                    entry["anomalies"].append(f"{r['name']}: duplicatas divergem")
            entry["quads"].extend(qs)
            if not qs:
                entry["anomalies"].append(f"{r['name']}: nenhum quad detectado")

        has_vanm = entry["vanm"] > 0
        has_veff = entry["veff"] > 0
        if has_vanm != has_veff:
            entry["anomalies"].append("vanm/veff despareados")
        stats["total"] += 1
        if has_vanm and has_veff: stats["vanm+veff"] += 1
        if has_vanm: stats["com vanm"] += 1
        if has_veff: stats["com veff"] += 1
        if entry["anomalies"]: stats["com anomalia"] += 1
        stats["quads"] += len(entry["quads"])
        out.append(entry)

    (ROOT / "survey.json").write_text(json.dumps(out, indent=2, ensure_ascii=False), encoding="utf-8")
    print("TOTAIS:", dict(stats))
    print("\nPADROES DE REGISTRO (vtex/vanm/veff):")
    for k, v in Counter((e["vtex"], e["vanm"], e["veff"]) for e in out).most_common():
        print(f"  vtex={k[0]} vanm={k[1]} veff={k[2]}  -> {v} arquivos")
    print("\nQUADS POR ARQUIVO:")
    for k, v in Counter(len(e["quads"]) for e in out).most_common():
        print(f"  {k} quad(s) -> {v} arquivos")
    print("\nANOMALIAS:")
    for e in out:
        if e["anomalies"]:
            print(f"  {e['file']}: {e['anomalies']}")


if __name__ == "__main__":
    main()
