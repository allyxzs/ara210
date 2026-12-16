#!/usr/bin/env python3
"""Gera logo.svg, print.png e demo.gif do ARA 210 (PIL, offline).

Reflete a UI real: azul escuro vidro, calendário editorial em grade,
anéis de consistência/alinhamento/equilíbrio.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

FUNDO = (6, 18, 31)
VIDRO = (13, 36, 56)
BORDA = (30, 90, 130)
AZUL = (56, 189, 248)
VIOLETA = (129, 140, 248)
TEAL = (45, 212, 191)
TEXTO = (230, 242, 255)
SUAVE = (143, 182, 217)

# (dia do mês, pilar) — novembro/dezembro da demo fictícia
POSTS = {16: ("bastidores", AZUL), 18: ("ensino", VIOLETA), 20: ("peças", TEAL),
         23: ("bastidores", AZUL), 25: ("ensino", VIOLETA), 30: ("ensino", VIOLETA),
         2: ("peças", TEAL), 7: ("bastidores", AZUL), 9: ("ensino", VIOLETA),
         11: ("peças", TEAL), 14: ("bastidores", AZUL), 16: ("ensino", VIOLETA)}
DIAS = [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29,
        30, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20]


def f(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def cartao(d, caixa, raio=24):
    d.rounded_rectangle(caixa, radius=raio, fill=VIDRO, outline=BORDA, width=2)


def anel(d, cx, cy, valor, rotulo, cor, progresso):
    r = 46
    d.arc([cx - r, cy - r, cx + r, cy + r], 0, 360, fill=(18, 49, 77), width=13)
    d.arc([cx - r, cy - r, cx + r, cy + r], -90, -90 + 360 * valor / 100 * progresso, fill=cor, width=13)
    texto = f"{int(valor * progresso)}%"
    d.text((cx - d.textlength(texto, font=f(FONTE_B, 24)) / 2, cy - 15), texto, font=f(FONTE_B, 24), fill=TEXTO)
    d.text((cx - d.textlength(rotulo, font=f(FONTE, 15)) / 2, cy + r + 10), rotulo, font=f(FONTE, 15), fill=SUAVE)


def quadro(progresso=1.0, destaque=0):
    img = Image.new("RGB", (1200, 750), FUNDO)
    d = ImageDraw.Draw(img)
    d.ellipse([-220, -280, 420, 240], fill=(12, 58, 94))
    d.ellipse([920, -200, 1380, 220], fill=(30, 27, 75))
    d.text((56, 38), "ARA 210 · LOCAL E PRIVADO · 127.0.0.1:2100", font=f(FONTE_B, 17), fill=SUAVE)
    d.text((56, 66), "Redes Sociais com Propósito", font=f(FONTE_B, 46), fill=TEXTO)
    d.text((56, 126), "Presença digital consciente e consistente", font=f(FONTE, 22), fill=SUAVE)
    x = 56
    for i, (pilar, n, cor) in enumerate([("bastidores", 4, AZUL), ("ensino", 5, VIOLETA), ("peças", 3, TEAL)]):
        rotulo = f"{pilar} · {n} posts"
        largura = int(d.textlength(rotulo, font=f(FONTE_B, 18))) + 40
        d.rounded_rectangle([x, 170, x + largura, 214], radius=22,
                            fill=cor if i == destaque else VIDRO, outline=BORDA, width=2)
        d.text((x + 20, 181), rotulo, font=f(FONTE_B, 18), fill=(4, 18, 31) if i == destaque else TEXTO)
        x += largura + 14
    cartao(d, [56, 240, 420, 694])
    d.text((88, 268), "NOTA DA PRESENÇA", font=f(FONTE_B, 17), fill=SUAVE)
    d.text((84, 296), str(int(95 * progresso)), font=f(FONTE_B, 104), fill=AZUL)
    d.text((88, 420), "12 posts · 2,4/semana", font=f(FONTE, 20), fill=TEXTO)
    anel(d, 140, 540, 100, "consistência", AZUL, progresso)
    anel(d, 252, 540, 100, "alinhamento", VIOLETA, progresso)
    anel(d, 364, 540, 84, "equilíbrio", TEAL, progresso)
    cartao(d, [448, 240, 1144, 694])
    d.text((484, 268), "CALENDÁRIO EDITORIAL", font=f(FONTE_B, 17), fill=SUAVE)
    for i, dia in enumerate(["seg", "ter", "qua", "qui", "sex", "sáb", "dom"]):
        d.text((500 + i * 88, 300), dia, font=f(FONTE_B, 15), fill=SUAVE)
    for i, dia in enumerate(DIAS):
        col, lin = i % 7, i // 7
        x0, y0 = 484 + col * 92, 330 + lin * 68
        d.rounded_rectangle([x0, y0, x0 + 82, y0 + 58], radius=12, fill=(10, 28, 46), outline=(24, 66, 96), width=1)
        d.text((x0 + 8, y0 + 6), str(dia), font=f(FONTE_B, 15), fill=SUAVE)
        # posts só na faixa nov 16–dez 16: índices 0..30 da grade
        if dia in POSTS and i <= 30 and (i, dia) not in {(15, 1), (29, 15), (31, 17), (32, 18), (33, 19), (34, 20)}:
            pilar, cor = POSTS[dia]
            if progresso * 35 >= i:
                d.rounded_rectangle([x0 + 6, y0 + 28, x0 + 76, y0 + 50], radius=7, fill=cor)
                d.text((x0 + 11, y0 + 31), pilar[:9], font=f(FONTE_B, 13), fill=(4, 18, 31))
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as fh:
        fh.write(
            '<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">'
            '<rect width="240" height="240" rx="52" fill="#06121f"/>'
            '<circle cx="120" cy="120" r="78" fill="none" stroke="#12314d" stroke-width="26"/>'
            '<circle cx="120" cy="120" r="78" fill="none" stroke="#38bdf8" stroke-width="26" '
            'stroke-linecap="round" stroke-dasharray="390 490" transform="rotate(-90 120 120)"/>'
            '<circle cx="120" cy="120" r="34" fill="none" stroke="#818cf8" stroke-width="16" '
            'stroke-dasharray="150 214" transform="rotate(-90 120 120)"/></svg>\n'
        )
    quadro(1.0, 0).save(os.path.join(ASSETS, "print.png"))
    quadros = [quadro(p / 10, min(2, p // 4)) for p in range(3, 11)]
    quadros += [quadro(1.0, 2)] * 4
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
