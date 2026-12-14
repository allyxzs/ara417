#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 417 Molde.

Desenha a mesma oficina da interface web: bancada de fundição, molde
aberto, flange saindo dele sob o paquímetro e a ficha de inspeção com
carimbos. Só Pillow, sem rede.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
ROOT = os.path.join(os.path.dirname(__file__), "..", "assets")

WALL = (43, 33, 24)
PANEL = (67, 51, 31)
WOOD = (122, 86, 54)
WOOD_D = (61, 42, 23)
METAL = (86, 93, 102)
METAL_D = (38, 41, 46)
HOT = (224, 122, 47)
HOT_L = (237, 160, 79)
CREAM = (243, 229, 207)
PAPER = (247, 236, 212)
INK = (51, 38, 26)
GREEN = (46, 107, 52)
RED = (163, 44, 26)
BRASS = (201, 162, 39)


def font(size, bold=False, mono=False):
    names = []
    if mono:
        names = ["DejaVuSansMono-Bold.ttf" if bold else "DejaVuSansMono.ttf"]
    else:
        names = ["DejaVuSerif-Bold.ttf" if bold else "DejaVuSerif.ttf",
                 "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for name in names:
            path = base + name
            if os.path.exists(path):
                return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def flange(d, cx, cy, r, fill=HOT, inner=HOT_L, hole=(43, 33, 24)):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=fill, outline=(138, 68, 22), width=3)
    r2 = int(r * 0.72)
    d.ellipse([cx - r2, cy - r2, cx + r2, cy + r2], fill=inner)
    rh = max(4, int(r * 0.3))
    d.ellipse([cx - rh, cy - rh, cx + rh, cy + rh], fill=hole)
    rb = max(3, int(r * 0.13))
    for ang in (0, 90, 180, 270):
        bx = cx + int(r * 0.6 * math.cos(math.radians(ang)))
        by = cy + int(r * 0.6 * math.sin(math.radians(ang)))
        d.ellipse([bx - rb, by - rb, bx + rb, by + rb], fill=(124, 61, 18))


def stamp(d, x, y, text, color, angle=-8):
    f = font(17, bold=True, mono=True)
    tw = d.textlength(text, font=f)
    layer = Image.new("RGBA", (int(tw) + 26, 40), (0, 0, 0, 0))
    ld = ImageDraw.Draw(layer)
    ld.rounded_rectangle([2, 2, layer.width - 3, 37], radius=5, outline=color + (235,), width=3)
    ld.rounded_rectangle([6, 6, layer.width - 7, 33], radius=4, outline=color + (200,), width=1)
    ld.text((13, 9), text, font=f, fill=color + (235,))
    layer = layer.rotate(angle, expand=True, resample=Image.BICUBIC)
    return layer, x, y


def scene(piece_dy=0, sparks=(), show_stamps=2, cursor_pct=91.7):
    img = Image.new("RGB", (W, H), WALL)
    d = ImageDraw.Draw(img, "RGBA")
    # parede de tábuas / tijolos
    for y in range(0, H, 46):
        d.line([(0, y), (W, y)], fill=(0, 0, 0, 60), width=2)
    # placa de madeira
    d.rounded_rectangle([28, 20, 420, 96], radius=6, fill=WOOD, outline=WOOD_D, width=3)
    d.text((48, 32), "ARA 417 — Molde", font=font(30, bold=True), fill=(255, 233, 196))
    d.text((48, 68), "A peça só sai se couber no molde.", font=font(15), fill=(232, 207, 163))
    # painel de ferramentas
    d.rounded_rectangle([28, 116, 452, 392], radius=8, fill=PANEL, outline=(43, 29, 15), width=4)
    # cadinho
    d.polygon([(70, 372), (84, 300), (140, 300), (154, 372)], fill=(58, 63, 70), outline=(29, 19, 8))
    d.ellipse([84, 292, 140, 308], fill=(255, 154, 46))
    d.ellipse([97, 295, 127, 305], fill=(255, 196, 107))
    for (sx, sy, sr) in sparks:
        d.ellipse([sx - sr, sy - sr, sx + sr, sy + sr], fill=(255, 184, 77))
    # molde: metade madeira + metade metal
    d.rounded_rectangle([196, 268, 292, 372], radius=6, fill=WOOD, outline=WOOD_D, width=4)
    d.pieslice([240, 282, 344, 358], 90, 270, fill=(43, 29, 15))
    d.rounded_rectangle([348, 268, 444, 372], radius=6, fill=METAL, outline=METAL_D, width=4)
    d.pieslice([296, 282, 400, 358], 270, 90, fill=(28, 31, 36))
    for (bx, by) in [(366, 286), (426, 286), (366, 354), (426, 354)]:
        d.ellipse([bx - 6, by - 6, bx + 6, by + 6], fill=(51, 56, 63))
    # peça saindo do molde
    flange(d, 320, 320 + piece_dy, 44)
    # paquímetro sobre a peça
    d.rounded_rectangle([216, 222, 448, 240], radius=3, fill=(201, 206, 214), outline=(91, 96, 104), width=2)
    for tx in range(232, 444, 22):
        d.line([(tx, 240), (tx, 231)], fill=(91, 96, 104), width=2)
    d.line([(232, 240), (232, 272), (246, 272)], fill=(154, 161, 171), width=8)
    d.rounded_rectangle([360, 216, 400, 246], radius=3, fill=(169, 174, 182), outline=(91, 96, 104), width=2)
    d.line([(374, 246), (374, 272), (360, 272)], fill=(154, 161, 171), width=8)
    # bancada
    for i, c in enumerate([(107, 76, 46), (95, 66, 38), (84, 59, 34)]):
        d.rectangle([0, 392 + i * 23, W, 392 + (i + 1) * 23], fill=c)
    # ficha de inspeção
    d.rounded_rectangle([476, 20, 792, 440], radius=4, fill=PAPER, outline=(138, 107, 69), width=2)
    for y in range(70, 436, 28):
        d.line([(492, y), (780, y)], fill=(90, 110, 140, 45), width=1)
    for hy in range(56, 430, 110):
        d.ellipse([486, hy, 500, hy + 14], fill=WALL)
    d.rectangle([530, 10, 604, 30], fill=(150, 155, 162), outline=(110, 116, 124), width=2)
    d.text((516, 38), "FICHA DE INSPEÇÃO", font=font(19, bold=True), fill=INK)
    d.line([(516, 66), (776, 66)], fill=(138, 107, 69), width=2)
    lines = [
        ("Peça 1", GREEN, "APROVADO", []),
        ("Peça 2", RED, "REPROVADO",
         ["$.cliente.email · format", "$.itens[0].qtd · type", "$.status · enum", "$.desconto · extra"]),
        ("Peça 3", RED, "REPROVADO", ["$.cliente.email · required", "$.total · required"]),
        ("Peça 4", GREEN, "APROVADO", []),
    ]
    y = 80
    for i, (title, color, st, viols) in enumerate(lines):
        d.text((516, y), title, font=font(16, bold=True), fill=INK)
        if i < show_stamps:
            layer, sx, sy = stamp(d, 648, y - 6, st, color)
            img.paste(layer, (sx, sy), layer)
            d = ImageDraw.Draw(img, "RGBA")
        y += 24
        for v in viols:
            d.text((532, y), "• " + v, font=font(12, mono=True), fill=(90, 66, 42))
            y += 18
        y += 8
    # paquímetro da cobertura na ficha
    d.text((516, 384), "COBERTURA DE CAMPOS", font=font(11, bold=True, mono=True), fill=(107, 84, 58))
    d.rounded_rectangle([516, 402, 776, 420], radius=3, fill=(215, 219, 224), outline=(110, 116, 124), width=1)
    fill_w = int(260 * cursor_pct / 100)
    if fill_w > 0:
        d.rounded_rectangle([516, 402, 516 + fill_w, 420], radius=3, fill=(232, 163, 61))
    d.text((516, 424), "11 de 12 campos (91,7%) · 7 violações", font=font(12, mono=True), fill=INK)
    return img


def main():
    os.makedirs(ROOT, exist_ok=True)
    print_img = scene(piece_dy=-4, sparks=[(104, 278, 3), (122, 262, 2), (134, 284, 2)],
                      show_stamps=4)
    print_img.save(os.path.join(ROOT, "print.png"))

    frames = []
    spark_sets = [
        [(104, 286, 3)], [(98, 272, 3), (124, 282, 2)],
        [(108, 258, 3), (130, 270, 2), (118, 288, 2)],
        [(100, 246, 2), (126, 256, 3)], [(112, 268, 3), (136, 280, 2)],
        [(104, 282, 3)], [(120, 264, 2), (98, 278, 3)], [(110, 252, 3)],
    ]
    for i in range(16):
        dy = int(14 - 18 * (i / 15))          # peça sobe saindo do molde
        stamps = min(4, i // 3)               # carimbos caem um a um
        pct = 91.7 * min(1.0, i / 12)         # cursor do paquímetro avança
        frames.append(scene(piece_dy=dy, sparks=spark_sets[i % len(spark_sets)],
                            show_stamps=stamps, cursor_pct=pct))
    frames[0].save(os.path.join(ROOT, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=220, loop=0)
    print("print.png e demo.gif gerados em", ROOT)


if __name__ == "__main__":
    main()
