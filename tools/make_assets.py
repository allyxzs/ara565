#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 565 com PIL.

Desenha o guichê de atendimento: painel LED de senha, dispensador vermelho
com senha de papel serrilhada, quadro da fila e janela do guichê 03.
Determinístico, sem rede.
"""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
ASSETS = RAIZ / "assets"

FUNDO = (216, 210, 189)
PAINEL = (13, 43, 31)
AMBAR = (255, 176, 0)
VERMELHO_LED = (255, 85, 51)
VERDE_CLARO = (207, 227, 214)
PAPEL = (255, 248, 230)
QUADRO = (244, 239, 226)
VERDE = (18, 53, 40)
DISPENSADOR = (140, 47, 38)
MADEIRA = (122, 90, 56)
TEXTO = (29, 43, 35)
CINZA = (92, 79, 56)
ALERTA = (176, 58, 46)
URGENTE = (185, 110, 0)
OK = (30, 122, 76)

FILA = [
    ("A-001", "2026.004512", "Alvará de reforma", "12/12 vencido", ALERTA, "2/4 docs"),
    ("A-002", "INSS-8841", "Revisão de benefício", "19/12 +4d", URGENTE, "3/3 docs"),
    ("A-003", "DET-2210", "Renovação da CNH", "10/01 +26d", OK, "1/2 docs"),
]


def fonte(tamanho, negrito=False, mono=False):
    nomes = []
    if mono:
        nomes = ["DejaVuSansMono-Bold.ttf" if negrito else "DejaVuSansMono.ttf"]
    else:
        nomes = ["DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for nome in nomes:
            try:
                return ImageFont.truetype(base + nome, tamanho)
            except OSError:
                continue
    return ImageFont.load_default()


def cena(senha_idx=0, papel_y=0):
    img = Image.new("RGB", (1200, 760), FUNDO)
    d = ImageDraw.Draw(img)
    senha, numero, servico = FILA[senha_idx][0], FILA[senha_idx][1], FILA[senha_idx][2]
    # Painel LED
    d.rounded_rectangle([36, 30, 1164, 196], 14, fill=PAINEL, outline=(7, 26, 18), width=8)
    d.text((66, 52), "SENHA · PROTOCOLOS E BENEFÍCIOS", font=fonte(19, mono=True), fill=(127, 184, 148))
    d.text((66, 76), senha, font=fonte(80, True, mono=True), fill=AMBAR)
    d.text((66, 162), f"{numero} · {servico}", font=fonte(20, mono=True), fill=VERDE_CLARO)
    d.text((830, 52), "DIRIJA-SE AO", font=fonte(19, mono=True), fill=(127, 184, 148))
    d.text((800, 86), "GUICHÊ 03", font=fonte(54, True, mono=True), fill=VERMELHO_LED)
    d.text((830, 156), "ARA 565 · local", font=fonte(19, mono=True), fill=VERDE_CLARO)
    # Dispensador + senha de papel
    d.rounded_rectangle([36, 226, 330, 668], 14, fill=DISPENSADOR)
    d.text((74, 244), "RETIRE SUA SENHA", font=fonte(20, True), fill=(247, 234, 217))
    d.rounded_rectangle([58, 282, 308, 560], 8, fill=(74, 23, 18))
    topo = 300 + papel_y
    d.rectangle([78, topo, 288, topo + 210], fill=PAPEL)
    for x in range(78, 289, 21):  # serrilha
        d.polygon([(x, topo + 210), (x + 10, topo + 226), (x + 21, topo + 210)], fill=PAPEL)
    d.text((183, topo + 22), "ARA 565", font=fonte(19, mono=True), fill=CINZA, anchor="ma")
    d.text((183, topo + 56), senha, font=fonte(58, True, mono=True), fill=TEXTO, anchor="ma")
    d.text((183, topo + 132), numero, font=fonte(19, mono=True), fill=CINZA, anchor="ma")
    d.text((183, topo + 164), "guarde este papel", font=fonte(16), fill=CINZA, anchor="ma")
    d.rounded_rectangle([76, 592, 290, 644], 10, fill=AMBAR, outline=(7, 26, 18), width=3)
    d.text((183, 606), "Chamar próxima", font=fonte(20, True), fill=TEXTO, anchor="ma")
    # Quadro da fila
    d.rounded_rectangle([356, 226, 836, 668], 8, fill=QUADRO, outline=VERDE, width=4)
    d.text((382, 246), "Quadro da fila — 15/12/2026", font=fonte(24, True), fill=VERDE)
    d.text((382, 284), "3 abertos · 1 vencido · 3 docs pendentes", font=fonte(18), fill=CINZA)
    y = 336
    for s, num, serv, prazo, cor, docs in FILA:
        if s == senha:
            d.rounded_rectangle([374, y - 8, 818, y + 62], 8, fill=(255, 238, 190))
        d.text((386, y), s, font=fonte(24, True, mono=True), fill=VERDE)
        d.text((486, y), num, font=fonte(20, mono=True), fill=TEXTO)
        d.text((486, y + 30), serv, font=fonte(18), fill=CINZA)
        d.text((812, y), prazo, font=fonte(20, True, mono=True), fill=cor, anchor="ra")
        d.text((812, y + 30), docs, font=fonte(18, mono=True), fill=CINZA, anchor="ra")
        y += 86
    d.line([382, y + 2, 810, y + 2], fill=(169, 158, 125), width=2)
    d.text((382, y + 16), "Benefícios: 2 ativos · R$ 685,50/mês", font=fonte(19, True), fill=VERDE)
    d.text((382, y + 48), "Tarifa social: revisão em 13 dias (28/12)", font=fonte(18), fill=URGENTE)
    # Janela do guichê
    d.rounded_rectangle([862, 250, 1164, 668], 8, fill=(143, 179, 162), outline=(93, 70, 48), width=10)
    d.rounded_rectangle([886, 226, 1046, 266], 6, fill=VERDE)
    d.text((966, 234), "GUICHÊ 03", font=fonte(22, True, mono=True), fill=AMBAR, anchor="ma")
    d.text((892, 292), "Conferir um prazo", font=fonte(24, True), fill=TEXTO)
    for rotulo, valor, yy in [("Protocolo", "2026.009999", 340), ("Prazo", "20/12/2026", 430), ("Hoje", "15/12/2026", 520)]:
        d.text((892, yy), rotulo, font=fonte(17, True), fill=TEXTO)
        d.rounded_rectangle([892, yy + 26, 1134, yy + 68], 5, fill=(255, 255, 255), outline=VERDE, width=3)
        d.text((906, yy + 36), valor, font=fonte(20, mono=True), fill=TEXTO)
    # Balcão de madeira + carimbo de ressalva
    d.rectangle([0, 690, 1200, 760], fill=MADEIRA)
    for x in range(0, 1200, 150):
        d.line([x, 690, x, 760], fill=(84, 61, 36), width=4)
    d.rounded_rectangle([648, 700, 1164, 748], 6, outline=(255, 220, 180), width=3)
    d.text((906, 714), "ORGANIZAÇÃO APENAS — NÃO SUBSTITUI O ÓRGÃO", font=fonte(16, True), fill=(255, 220, 180), anchor="ma")
    d.text((36, 712), "ARA 565 — Serviços Públicos", font=fonte(21, True), fill=(255, 248, 230))
    return img


def main():
    ASSETS.mkdir(exist_ok=True)
    cena(0, 0).save(ASSETS / "print.png")
    quadros = []
    for idx in range(3):
        for papel_y in (-46, -22, 0, 0):
            quadros.append(cena(idx, papel_y))
    quadros[0].save(ASSETS / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=520, loop=0, optimize=True)
    print("print.png e demo.gif gerados em", ASSETS)


if __name__ == "__main__":
    main()
