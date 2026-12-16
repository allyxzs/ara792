#!/usr/bin/env python3
"""Desenha assets/print.png e assets/demo.gif do ARA 792 (fábrica de chaves)
com PIL: quadro perfurado com chaves-molde de latão penduradas em ganchos,
etiquetas de papel e a bancada cortando cópias Go/TypeScript/Python."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")

FERRO = (33, 28, 22)
FERRO2 = (43, 38, 32)
MADEIRA = (58, 47, 34)
FURO = (36, 28, 19)
LATAO = (201, 162, 39)
LATAO_ESC = (140, 106, 29)
LATAO_CLARO = (232, 207, 122)
PAPEL = (239, 227, 194)
TINTA = (74, 58, 20)
CREME = (232, 217, 174)
VERDE = (216, 230, 195)


def fonte(tamanho, negrito=False, mono=False, serif=False):
    if mono:
        nome = "DejaVuSansMono-Bold.ttf" if negrito else "DejaVuSansMono.ttf"
    elif serif:
        nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    else:
        nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    return ImageFont.truetype(f"/usr/share/fonts/truetype/dejavu/{nome}", tamanho)


def chave(d, x, y, escala=1.0, angulo=0, dentes=2, cor=LATAO):
    """Chave de latão horizontal: argola à esquerda, haste e dentes na ponta."""
    r = 26 * escala
    comp = 150 * escala
    # desenha numa camada e rotaciona, para pendurar torta no gancho
    camada = Image.new("RGBA", (int(comp + 2 * r + 20), int(4 * r)), (0, 0, 0, 0))
    cd = ImageDraw.Draw(camada)
    cy = 2 * r
    cd.ellipse([4, cy - r, 4 + 2 * r, cy + r], outline=cor + (255,), width=max(3, int(11 * escala)))
    cd.ellipse([4 + 6 * escala, cy - r + 6 * escala, 4 + 2 * r - 6 * escala, cy + r - 6 * escala],
               outline=LATAO_CLARO + (160,), width=max(1, int(2 * escala)))
    x0 = 4 + r
    cd.rounded_rectangle([x0, cy - 7 * escala, x0 + comp, cy + 7 * escala], radius=6 * escala, fill=cor + (255,))
    cd.rectangle([x0, cy - 7 * escala, x0 + comp, cy - 2 * escala], fill=LATAO_CLARO + (120,))
    if dentes >= 1:
        cd.rectangle([x0 + comp - 44 * escala, cy + 4 * escala, x0 + comp - 30 * escala, cy + 32 * escala], fill=cor + (255,))
    if dentes >= 2:
        cd.rectangle([x0 + comp - 20 * escala, cy + 4 * escala, x0 + comp - 6 * escala, cy + 24 * escala], fill=cor + (255,))
    if angulo:
        camada = camada.rotate(angulo, expand=True, resample=Image.BICUBIC)
    return camada, (int(x), int(y))


def colar_chave(img, x, y, **kw):
    camada, pos = chave(ImageDraw.Draw(img), x, y, **kw)
    img.paste(camada, pos, camada)


def etiqueta(d, x, y, linhas, largura=190):
    d.rounded_rectangle([x + 4, y + 5, x + largura + 4, y + 30 + 20 * len(linhas)], radius=6, fill=(0, 0, 0))
    d.rounded_rectangle([x, y, x + largura, y + 26 + 20 * len(linhas)], radius=6, fill=PAPEL)
    d.ellipse([x + 8, y + 8, x + 20, y + 20], outline=LATAO_ESC, width=3)
    for i, (texto, negrito) in enumerate(linhas):
        d.text((x + 28, y + 8 + 20 * i), texto, font=fonte(16, negrito), fill=TINTA)


def quadro(d, x0, y0, x1, y1):
    d.rectangle([x0, y0, x1, y1], fill=MADEIRA)
    for x in range(x0 + 24, x1 - 10, 36):
        for y in range(y0 + 24, y1 - 10, 36):
            d.ellipse([x - 4, y - 4, x + 4, y + 4], fill=FURO)


def print_png():
    img = Image.new("RGB", (1200, 750), FERRO2)
    d = ImageDraw.Draw(img)
    # cabeçalho com placa de latão
    d.rectangle([0, 0, 1200, 104], fill=(23, 19, 16))
    d.rectangle([0, 104, 1200, 110], fill=LATAO_ESC)
    d.rounded_rectangle([28, 18, 238, 90], radius=8, fill=LATAO, outline=(110, 82, 16), width=4)
    d.text((52, 28), "ARA 792", font=fonte(34, True, serif=True), fill=(43, 31, 5))
    d.text((52, 66), "SDK GENERATOR", font=fonte(15, True), fill=(43, 31, 5))
    d.text((268, 24), "Fábrica de chaves", font=fonte(38, True, serif=True), fill=CREME)
    d.text((270, 70), "um molde (spec da API) · três cópias: Go, TypeScript e Python · 127.0.0.1:7920",
           font=fonte(18), fill=(203, 189, 147))
    # quadro de moldes à esquerda
    quadro(d, 0, 110, 470, 750)
    d.rectangle([462, 110, 472, 750], fill=(23, 19, 16))
    d.text((28, 128), "Quadro de moldes", font=fonte(24, True, serif=True), fill=CREME)
    operacoes = [
        ("listarLivros", "GET /livros", -6), ("obterLivro", "GET /livros/{id}", 5),
        ("criarLivro", "POST /livros", -4), ("atualizarEstoque", "PATCH .../estoque", 7),
        ("removerLivro", "DELETE /livros/{id}", -5),
    ]
    for i, (nome, rota, ang) in enumerate(operacoes):
        y = 164 + i * 112
        d.rectangle([54, y, 60, y + 26], fill=(17, 17, 17))  # gancho
        colar_chave(img, 30, y + 8, escala=0.92, angulo=ang)
        etiqueta(d, 252, y + 26, [(nome, True), (rota, False)], largura=198)
    # bancada à direita
    d.text((512, 128), "Bancada de corte", font=fonte(24, True, serif=True), fill=CREME)
    d.rounded_rectangle([512, 168, 1168, 392], radius=8, fill=(23, 19, 16), outline=LATAO_ESC, width=3)
    spec = ['{', '  "nome": "Livraria", "versao": "1.0.0",', '  "operacoes": [',
            '    {"nome": "listarLivros", "metodo": "GET",', '     "caminho": "/livros", "parametros": [...]},',
            '    {"nome": "criarLivro", "metodo": "POST", ...}', '  ]', '}']
    for i, linha in enumerate(spec):
        d.text((536, 186 + i * 25), linha, font=fonte(17, mono=True), fill=CREME)
    # botão
    d.rounded_rectangle([512, 412, 905, 464], radius=8, fill=LATAO, outline=(110, 82, 16), width=3)
    d.text((542, 426), "Cortar 3 cópias (Go · TS · Py)", font=fonte(20, True), fill=(43, 31, 5))
    d.text((512, 482), "Cópias cortadas: 5 operações · Go 115 linhas · TS 50 · Py 56",
           font=fonte(19), fill=CREME)
    # três cópias penduradas embaixo
    for i, (rotulo, arquivo) in enumerate([("Go", "cliente.go"), ("TypeScript", "cliente.ts"), ("Python", "cliente.py")]):
        x = 512 + i * 224
        colar_chave(img, x, 516, escala=0.72, angulo=[-5, 4, -3][i])
        etiqueta(d, x + 6, 606, [(rotulo, True), (arquivo, False)], largura=168)
    d.text((512, 706), "diff v1→v2: +1 −1 ~2 · breaking 2 · semver major", font=fonte(18), fill=(184, 168, 136))
    img.save(os.path.join(ASSETS, "print.png"))
    print("print.png", img.size)


def demo_gif():
    quadros = []
    for f in range(14):
        img = Image.new("RGB", (820, 460), FERRO2)
        d = ImageDraw.Draw(img)
        quadro(d, 0, 0, 820, 460)
        d.rectangle([0, 0, 820, 64], fill=(23, 19, 16))
        d.rectangle([0, 64, 820, 69], fill=LATAO_ESC)
        d.text((24, 16), "ARA 792 · fábrica de chaves", font=fonte(26, True, serif=True), fill=CREME)
        # molde no topo
        d.text((24, 86), "molde: Livraria 1.0.0 (5 operações)", font=fonte(18), fill=(203, 189, 147))
        colar_chave(img, 24, 104, escala=0.95, angulo=0, dentes=2 if f >= 2 else 0)
        if f < 4:
            # máquina cortando: faíscas
            d.text((24, 198), "cortando os dentes do molde…", font=fonte(20), fill=CREME)
            for i in range(10):
                ang = i * 0.63 + f
                cx, cy = 470, 168
                d.line([cx, cy, cx + 34 * math.cos(ang), cy + 34 * math.sin(ang)], fill=LATAO_CLARO, width=3)
        else:
            copias = [("Go", "cliente.go", "115 linhas"), ("TypeScript", "cliente.ts", "50 linhas"),
                      ("Python", "cliente.py", "56 linhas")]
            d.text((24, 198), "três cópias cortadas do mesmo molde:", font=fonte(20), fill=CREME)
            for i, (rotulo, arquivo, linhas) in enumerate(copias):
                if f >= 5 + i * 3:  # cada cópia aparece na sua vez
                    y = 232 + i * 60
                    colar_chave(img, 24, y - 8, escala=0.62, angulo=[-4, 3, -3][i])
                    etiqueta(d, 260, y, [(rotulo + " · " + arquivo + " · " + linhas, True)], largura=360)
            if f >= 13:
                d.text((24, 420), "diff v1→v2: breaking 2 · sugestão semver major", font=fonte(18), fill=LATAO_CLARO)
        quadros.append(img)
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True, append_images=quadros[1:],
                    duration=420, loop=0)
    print("demo.gif", quadros[0].size, len(quadros), "quadros")


if __name__ == "__main__":
    os.makedirs(ASSETS, exist_ok=True)
    print_png()
    demo_gif()
