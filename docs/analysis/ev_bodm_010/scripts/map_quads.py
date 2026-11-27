#!/usr/bin/env python3
"""
Mapeia os retangulos (quads) de um .xfv (WPD -> vanm/vmdl) sobre a textura vtex.

Uso:
    python map_quads.py

Saidas (em ../crops e ../map.json):
    - recorte pixel-exato de cada quad
    - overlay de todos os quads sobre a textura
    - folha de contato com rotulos
    - map.json com offsets absolutos no .xfv

O mapeamento e lido do binario, nao hardcoded. O detector procura quads de
4 vertices x 28 bytes com pos.xy e uv.xy em float16 little-endian (campos
duplicados em +20/+24).
"""
from __future__ import annotations

import json
import os
import struct
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
XFV = Path(r"F:\ff-resources\apps\ff13\bin\data\mods\part1\vfx\event\ev_bodm_010\veffs.us.win32.xfv")
PNG = Path(r"F:\ff-resources\apps\ff13\bin\data\mods\edits\images\part1\vfx\event\ev_bodm_010\veffs.uk.win32.xfv\v8528d8b3cc5230.vtex.png")
OUT = ROOT / "crops"
STRIDE = 28
COLORS = [(255, 80, 80), (80, 200, 255), (255, 210, 70), (130, 255, 130), (220, 130, 255)]


def half(h: int) -> float:
    s = -1 if h & 0x8000 else 1
    e = (h >> 10) & 0x1F
    m = h & 0x3FF
    if e == 0:
        return s * (m / 1024.0) * 2**-14
    if e == 31:
        return float("nan")
    return s * (1 + m / 1024.0) * 2 ** (e - 15)


def h2(data: bytes, off: int) -> tuple[float, float]:
    a, b = struct.unpack_from("<HH", data, off)
    return half(a), half(b)


def wpd_records(data: bytes) -> list[dict]:
    magic, total = struct.unpack_from(">II", data, 0)
    if magic != 0x57504400:
        raise ValueError(f"magic WPD invalido: {magic:#x}")
    out = []
    for i in range(total):
        o = 16 + i * 32
        name = data[o:o + 16].split(b"\0")[0].decode("latin1")
        off, size = struct.unpack_from(">II", data, o + 16)
        ext = data[o + 24:o + 32].split(b"\0")[0].decode("latin1")
        out.append({"index": i, "name": name, "ext": ext, "offset": off, "size": size})
    return out


def find_quads(data: bytes, base: int, size: int) -> list[dict]:
    """Procura todos os quads validos dentro de um registro vanm."""
    d = data[base:base + size]
    found = []
    for rel in range(0, len(d) - 4 * STRIDE, 4):
        verts = []
        ok = True
        for k in range(4):
            o = rel + k * STRIDE
            p = h2(d, o)
            u = h2(d, o + 12)
            pd = h2(d, o + 20)
            ud = h2(d, o + 24)
            if p != pd or u != ud:
                ok = False
                break
            if not all(abs(x) < 1000 and x == x for x in p):
                ok = False
                break
            if max(abs(x) for x in p) < 0.05:
                ok = False
                break
            if not all(0 <= x <= 1.0001 and x == x for x in u):
                ok = False
                break
            verts.append({"pos": p, "uv": u,
                          "pos_off": base + o, "uv_off": base + o + 12,
                          "dup_pos_off": base + o + 20, "dup_uv_off": base + o + 24})
        if not ok:
            continue
        us = [v["uv"][0] for v in verts]
        vs = [v["uv"][1] for v in verts]
        px = [v["pos"][0] for v in verts]
        py = [v["pos"][1] for v in verts]
        if max(us) - min(us) < 0.0005 or max(vs) - min(vs) < 0.0005:
            continue
        if max(px) - min(px) < 0.05 and max(py) - min(py) < 0.05:
            continue
        found.append({
            "quad_rel": rel, "quad_abs": base + rel, "stride": STRIDE,
            "verts": verts,
            "uv_rect": {"u0": min(us), "u1": max(us), "v0": min(vs), "v1": max(vs)},
            "pos_rect": {"x0": min(px), "x1": max(px), "y0": min(py), "y1": max(py)},
        })
    # remove sobreposicoes (mesmo quad detectado em offsets deslocados)
    unique = []
    for q in found:
        if not unique or q["quad_abs"] - unique[-1]["quad_abs"] >= STRIDE:
            unique.append(q)
    return unique


def main() -> None:
    data = XFV.read_bytes()
    img = Image.open(PNG).convert("RGBA")
    W, H = img.size
    OUT.mkdir(parents=True, exist_ok=True)

    labels = {
        "v53948a4fc57264": "line01_us (objeto do topo)",
        "vc65ceb1de49d9b": "day01_us (Day)",
        "ve1de7ee8da7e65": "locname_us (nome do local, 2 quads)",
        "v1cbc0b0bd6371c": "day02_us (11)",
    }
    quads = []
    for rec in wpd_records(data):
        if rec["ext"] != "vanm":
            continue
        for qi, q in enumerate(find_quads(data, rec["offset"], rec["size"])):
            uv = q["uv_rect"]
            box = (round(uv["u0"] * W), round(uv["v0"] * H),
                   round(uv["u1"] * W), round(uv["v1"] * H))
            q["id"] = f"{rec['name']}#{qi}"
            q["label"] = labels.get(rec["name"], rec["name"])
            q["record"] = rec["name"]
            q["quad_index"] = qi
            q["pixel_box"] = {"x0": box[0], "y0": box[1], "x1": box[2], "y1": box[3]}
            quads.append((q, box, rec))

    # ordem de leitura: a ordem dos registros no WPD
    ordered = sorted(quads, key=lambda t: (t[2]["index"], t[0]["quad_rel"]))

    manifest = {
        "xfv": str(XFV), "png": str(PNG), "texture": {"w": W, "h": H},
        "v_axis": "V=0 no topo da imagem PNG exportada",
        "quads": [],
    }
    for i, (q, box, rec) in enumerate(ordered):
        name = f"{i + 1:02d}_{q['record']}_q{q['quad_index']}_x{box[0]:03d}-{box[2]:03d}_y{box[1]:03d}-{box[3]:03d}.png"
        img.crop(box).save(OUT / name)
        q["crop_file"] = name
        manifest["quads"].append(q)
        print(f"{i+1:02d} {name}  {q['label']}")

    (ROOT / "map.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False), encoding="utf-8")

    # overlay na textura inteira
    ov = img.convert("RGB")
    dr = ImageDraw.Draw(ov)
    for i, (q, box, rec) in enumerate(ordered):
        c = COLORS[i % len(COLORS)]
        dr.rectangle(box, outline=c, width=2)
        dr.text((box[0] + 3, box[1] + 2), f"Q{i+1}", fill=c)
    ov.save(OUT / "00_overlay_todos_os_quads.png")

    # folha de contato
    thumbs = []
    for i, (q, box, rec) in enumerate(ordered):
        c = Image.open(OUT / q["crop_file"]).convert("RGBA")
        bg = Image.new("RGBA", c.size, (18, 18, 26, 255))
        bg.alpha_composite(c)
        thumbs.append((i, q, bg.convert("RGB")))
    tw = max(t[2].width for t in thumbs)
    th = sum(t[2].height + 30 for t in thumbs)
    sheet = Image.new("RGB", (tw, th), (0, 0, 0))
    y = 0
    for i, q, im in thumbs:
        sheet.paste(im, (0, y + 28))
        d = ImageDraw.Draw(sheet)
        d.text((3, y + 3), f"Q{i+1} {q['record']}#{q['quad_index']}  x{q['pixel_box']['x0']}-{q['pixel_box']['x1']} y{q['pixel_box']['y0']}-{q['pixel_box']['y1']}",
               fill=COLORS[i % len(COLORS)])
        y += im.height + 30
    sheet.save(OUT / "00_folha_de_contato.png")
    print("\nmap.json + crops gravados em", ROOT)


if __name__ == "__main__":
    main()
