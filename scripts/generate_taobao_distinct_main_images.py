from __future__ import annotations

import math
import shutil
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
from typing import Callable

from PIL import Image, ImageDraw, ImageFont


ROOT = Path("/Users/tangjr/Desktop/淘宝AI商品上架素材")
LEGACY_AI_HUOKE_DIR = Path("/Users/tangjr/Desktop/AI获客系统淘宝主图-重点版")
SIZE = 1440

YELLOW = "#fff100"
RED = "#e71612"
DARK_RED = "#a50b08"
BLACK = "#050505"
BLUE = "#075b91"
WHITE = "#ffffff"
INK = "#202020"

FONT_CANDIDATES = [
    "/System/Library/Fonts/STHeiti Medium.ttc",
    "/System/Library/Fonts/Hiragino Sans GB.ttc",
    "/System/Library/Fonts/Supplemental/Songti.ttc",
    "/Library/Fonts/Arial Unicode.ttf",
]


@dataclass(frozen=True)
class Product:
    folder: str
    name: str
    headline: tuple[str, str]
    subline: str
    badges: tuple[str, str]
    bottom: str
    icon: str
    layout: int
    flow: tuple[str, str, str, str]
    scenes: tuple[str, str, str, str]
    deliverables: tuple[str, str, str, str]


def font(size: int) -> ImageFont.FreeTypeFont:
    for candidate in FONT_CANDIDATES:
        path = Path(candidate)
        if path.exists():
            return ImageFont.truetype(str(path), size=size)
    return ImageFont.load_default()


def text_bbox(draw: ImageDraw.ImageDraw, text: str, ft: ImageFont.ImageFont, stroke: int = 0) -> tuple[int, int]:
    box = draw.textbbox((0, 0), text, font=ft, stroke_width=stroke)
    return box[2] - box[0], box[3] - box[1]


def fit_font(
    draw: ImageDraw.ImageDraw,
    text: str,
    box: tuple[int, int, int, int],
    max_size: int,
    min_size: int = 28,
    stroke: int = 0,
) -> ImageFont.FreeTypeFont:
    w_limit = box[2] - box[0]
    h_limit = box[3] - box[1]
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        w, h = text_bbox(draw, text, ft, stroke)
        if w <= w_limit and h <= h_limit:
            return ft
    return font(min_size)


def fit_multiline_font(
    draw: ImageDraw.ImageDraw,
    lines: tuple[str, ...] | list[str],
    box: tuple[int, int, int, int],
    max_size: int,
    min_size: int = 26,
    stroke: int = 0,
    gap_ratio: float = 0.22,
) -> ImageFont.FreeTypeFont:
    w_limit = box[2] - box[0]
    h_limit = box[3] - box[1]
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        gap = int(size * gap_ratio)
        sizes = [text_bbox(draw, line, ft, stroke) for line in lines]
        width = max((w for w, _ in sizes), default=0)
        height = sum(h for _, h in sizes) + gap * max(len(lines) - 1, 0)
        if width <= w_limit and height <= h_limit:
            return ft
    return font(min_size)


def draw_text_box(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    text: str,
    *,
    fill: str = WHITE,
    max_size: int = 80,
    min_size: int = 28,
    stroke_fill: str = DARK_RED,
    stroke_width: int = 0,
    align: str = "center",
) -> None:
    ft = fit_font(draw, text, box, max_size, min_size, stroke_width)
    w, h = text_bbox(draw, text, ft, stroke_width)
    if align == "left":
        x = box[0]
    elif align == "right":
        x = box[2] - w
    else:
        x = box[0] + (box[2] - box[0] - w) / 2
    y = box[1] + (box[3] - box[1] - h) / 2 - 5
    draw.text((x, y), text, font=ft, fill=fill, stroke_width=stroke_width, stroke_fill=stroke_fill)


def draw_multiline(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    lines: tuple[str, ...] | list[str],
    *,
    fill: str = WHITE,
    max_size: int = 96,
    min_size: int = 28,
    stroke_fill: str = DARK_RED,
    stroke_width: int = 0,
    gap_ratio: float = 0.22,
    align: str = "center",
) -> None:
    ft = fit_multiline_font(draw, lines, box, max_size, min_size, stroke_width, gap_ratio)
    gap = int(ft.size * gap_ratio)
    sizes = [text_bbox(draw, line, ft, stroke_width) for line in lines]
    total_h = sum(h for _, h in sizes) + gap * max(len(lines) - 1, 0)
    y = box[1] + (box[3] - box[1] - total_h) / 2 - 4
    for line, (w, h) in zip(lines, sizes):
        if align == "left":
            x = box[0]
        elif align == "right":
            x = box[2] - w
        else:
            x = box[0] + (box[2] - box[0] - w) / 2
        draw.text((x, y), line, font=ft, fill=fill, stroke_width=stroke_width, stroke_fill=stroke_fill)
        y += h + gap


def pill(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    text: str,
    fill: str,
    *,
    text_fill: str = WHITE,
    max_size: int = 72,
    stroke: str | None = WHITE,
) -> None:
    outline_width = 5 if stroke else 0
    draw.rounded_rectangle(box, radius=min(44, (box[3] - box[1]) // 2), fill=fill, outline=stroke, width=outline_width)
    inset = 34
    draw_text_box(
        draw,
        (box[0] + inset, box[1] + 10, box[2] - inset, box[3] - 10),
        text,
        fill=text_fill,
        max_size=max_size,
        min_size=30,
        stroke_width=2,
        stroke_fill=DARK_RED if fill != BLACK else BLACK,
    )


def base_canvas() -> tuple[Image.Image, ImageDraw.ImageDraw]:
    img = Image.new("RGB", (SIZE, SIZE), YELLOW)
    draw = ImageDraw.Draw(img)
    draw.rounded_rectangle((30, 30, SIZE - 30, SIZE - 30), radius=44, outline=RED, width=18)
    for x in range(-SIZE, SIZE * 2, 94):
        draw.line((x, 0, x + SIZE, SIZE), fill="#ffe55a", width=8)
    draw.rounded_rectangle((48, 48, SIZE - 48, SIZE - 48), radius=30, outline="#ff7a00", width=4)
    return img, draw


def header(draw: ImageDraw.ImageDraw, title: str, *, variant: int) -> None:
    if variant % 3 == 0:
        box = (90, 58, SIZE - 90, 194)
    elif variant % 3 == 1:
        box = (60, 58, 970, 194)
        draw.rounded_rectangle((1010, 58, SIZE - 74, 194), radius=36, fill=BLACK)
        draw_text_box(draw, (1040, 76, SIZE - 104, 176), "真人服务", max_size=52, stroke_width=1, stroke_fill=BLACK)
    else:
        box = (230, 58, SIZE - 62, 194)
        draw.rounded_rectangle((64, 58, 200, 194), radius=42, fill=RED, outline=WHITE, width=4)
        draw_text_box(draw, (74, 78, 190, 174), "AI", max_size=64, stroke_width=1, stroke_fill=DARK_RED)
    draw.rounded_rectangle(box, radius=40, fill=RED)
    draw.rectangle((box[0] + 28, box[1], box[2] - 28, box[1] + 48), fill="#ff3b30")
    draw_text_box(draw, (box[0] + 32, box[1] + 18, box[2] - 32, box[3] - 12), title, max_size=92, stroke_width=4, stroke_fill=DARK_RED)


def footer(draw: ImageDraw.ImageDraw, text: str) -> None:
    pill(draw, (150, 1266, SIZE - 150, 1364), text, RED, max_size=60)


def draw_check(draw: ImageDraw.ImageDraw, x: int, y: int, scale: float = 1.0, color: str = RED) -> None:
    pts = [(x, y + int(22 * scale)), (x + int(22 * scale), y + int(45 * scale)), (x + int(70 * scale), y)]
    draw.line(pts, fill=color, width=max(8, int(11 * scale)), joint="curve")


def draw_icon(draw: ImageDraw.ImageDraw, kind: str, box: tuple[int, int, int, int]) -> None:
    x0, y0, x1, y1 = box
    w, h = x1 - x0, y1 - y0
    cx, cy = x0 + w // 2, y0 + h // 2

    if kind == "lead":
        draw.ellipse((x0 + 70, y0 + 40, x1 - 70, y1 - 120), fill=WHITE, outline=BLACK, width=8)
        for r in (84, 156, 230):
            draw.ellipse((cx - r, cy - r - 30, cx + r, cy + r - 30), outline=BLUE, width=6)
        draw.pieslice((cx - 235, cy - 265, cx + 235, cy + 205), start=318, end=28, fill=RED)
        draw.ellipse((cx - 38, cy - 68, cx + 38, cy + 8), fill=RED, outline=DARK_RED, width=4)
        draw.polygon([(cx - 130, cy + 80), (cx + 130, cy + 80), (cx + 62, cy + 210), (cx - 62, cy + 210)], fill=RED, outline=BLACK)
        for i, label in enumerate(("线索", "筛选", "跟进")):
            pill(draw, (x0 + 34, y0 + 420 + i * 82, x1 - 34, y0 + 486 + i * 82), label, BLACK if i == 1 else RED, max_size=42, stroke=None)

    elif kind == "drama":
        draw.rounded_rectangle((x0 + 24, y0 + 24, x1 - 24, y1 - 24), radius=30, fill=BLACK)
        clap_y0 = y0 + int(h * 0.16)
        clap_y1 = y0 + int(h * 0.34)
        draw.rectangle((x0 + 46, clap_y0, x1 - 46, clap_y1), fill=WHITE)
        for i in range(5):
            strip_w = max(38, int(w * 0.14))
            start_x = x0 + 54 + i * int(w * 0.16)
            draw.polygon(
                [
                    (start_x, clap_y0),
                    (start_x + strip_w, clap_y0),
                    (start_x + strip_w // 2, clap_y1),
                    (start_x - strip_w // 2, clap_y1),
                ],
                fill=RED if i % 2 == 0 else BLACK,
            )
        panel = (x0 + 70, y0 + int(h * 0.48), x1 - 70, y1 - 54)
        draw.rounded_rectangle(panel, radius=22, fill=WHITE, outline=RED, width=8)
        card_w = max(64, (panel[2] - panel[0] - 64) // 3)
        card_h = panel[3] - panel[1] - 56
        for i in range(3):
            cx0 = panel[0] + 20 + i * (card_w + 12)
            cy0 = panel[1] + 28
            draw.rounded_rectangle((cx0, cy0, cx0 + card_w, cy0 + card_h), radius=18, fill="#ffe56a", outline=BLACK, width=5)
            draw.line((cx0 + 18, cy0 + card_h - 28, cx0 + card_w - 18, cy0 + 28), fill=RED, width=7)

    elif kind == "service":
        draw.ellipse((cx - 215, cy - 235, cx + 215, cy + 195), fill=WHITE, outline=BLACK, width=8)
        draw.arc((cx - 265, cy - 205, cx + 265, cy + 325), start=198, end=342, fill=RED, width=20)
        draw.rounded_rectangle((cx + 200, cy + 80, cx + 286, cy + 188), radius=28, fill=RED, outline=BLACK, width=6)
        draw.ellipse((cx - 92, cy - 70, cx - 38, cy - 16), fill=BLACK)
        draw.ellipse((cx + 38, cy - 70, cx + 92, cy - 16), fill=BLACK)
        draw.arc((cx - 82, cy, cx + 82, cy + 94), start=15, end=165, fill=RED, width=10)
        for i, (sx, sy, txt) in enumerate(((x0 + 18, y0 + 360, "自动答"), (x1 - 220, y0 + 360, "不漏单"))):
            draw.rounded_rectangle((sx, sy, sx + 200, sy + 92), radius=28, fill=RED if i == 0 else BLACK)
            draw_text_box(draw, (sx + 18, sy + 18, sx + 182, sy + 74), txt, max_size=38, stroke_width=1, stroke_fill=BLACK if i else DARK_RED)

    elif kind == "bid":
        for i in range(3):
            ox = x0 + 130 + i * 38
            oy = y0 + 80 + i * 42
            draw.rounded_rectangle((ox, oy, ox + 300, oy + 430), radius=18, fill=WHITE, outline=BLACK, width=6)
            draw.rectangle((ox + 34, oy + 72, ox + 266, oy + 96), fill=RED)
            for j in range(5):
                draw.rectangle((ox + 34, oy + 140 + j * 48, ox + 250, oy + 158 + j * 48), fill="#222222")
        draw.ellipse((x1 - 260, y1 - 260, x1 - 54, y1 - 54), fill=RED, outline=DARK_RED, width=8)
        draw_text_box(draw, (x1 - 235, y1 - 220, x1 - 80, y1 - 88), "技术标", max_size=46, stroke_width=1, stroke_fill=DARK_RED)

    elif kind == "report":
        draw.rounded_rectangle((x0 + 60, y0 + 90, x1 - 60, y1 - 82), radius=28, fill=WHITE, outline=BLACK, width=8)
        draw.rectangle((x0 + 60, y0 + 90, x1 - 60, y0 + 182), fill=RED)
        for i, height in enumerate((170, 260, 120, 310)):
            bx = x0 + 130 + i * 96
            draw.rounded_rectangle((bx, y1 - 150 - height, bx + 56, y1 - 150), radius=14, fill=BLUE if i % 2 else RED)
        draw.line((x0 + 112, y0 + 452, x1 - 122, y0 + 300), fill=BLACK, width=10)
        for i, txt in enumerate(("结论", "图表", "汇报")):
            pill(draw, (x0 + 110, y0 + 214 + i * 76, x0 + 330, y0 + 270 + i * 76), txt, BLACK if i == 1 else RED, max_size=34, stroke=None)

    elif kind == "resume":
        draw.rounded_rectangle((x0 + 85, y0 + 85, x1 - 85, y1 - 85), radius=28, fill=WHITE, outline=BLACK, width=8)
        draw.ellipse((x0 + 138, y0 + 145, x0 + 278, y0 + 285), fill="#ffd35a", outline=BLACK, width=5)
        draw.rounded_rectangle((x0 + 124, y0 + 304, x0 + 292, y0 + 390), radius=40, fill=RED)
        for i in range(5):
            y = y0 + 148 + i * 78
            draw.rectangle((x0 + 350, y, x1 - 140, y + 24), fill=RED if i < 2 else BLACK)
        for y in (y0 + 535, y0 + 618):
            draw_check(draw, x0 + 140, y, 0.9)
            draw.rectangle((x0 + 230, y + 10, x1 - 140, y + 28), fill=BLUE)

    elif kind == "ppt":
        draw.rounded_rectangle((x0 + 76, y0 + 115, x1 - 76, y1 - 170), radius=30, fill=WHITE, outline=BLACK, width=9)
        draw.rectangle((x0 + 76, y0 + 115, x1 - 76, y0 + 210), fill=RED)
        draw.pieslice((x0 + 145, y0 + 280, x0 + 355, y0 + 490), start=270, end=90, fill=RED)
        draw.pieslice((x0 + 145, y0 + 280, x0 + 355, y0 + 490), start=90, end=270, fill=BLUE)
        for i in range(3):
            draw.rounded_rectangle((x0 + 420, y0 + 276 + i * 100, x1 - 150, y0 + 338 + i * 100), radius=18, fill=BLACK if i == 1 else RED)
        draw.line((cx - 90, y1 - 130, cx + 90, y1 - 130), fill=BLACK, width=12)
        draw.line((cx, y1 - 170, cx, y1 - 86), fill=BLACK, width=12)

    elif kind == "geo":
        draw.ellipse((x0 + 80, y0 + 90, x0 + 350, y0 + 360), fill=WHITE, outline=BLACK, width=8)
        draw.arc((x0 + 115, y0 + 125, x0 + 315, y0 + 325), start=0, end=360, fill=BLUE, width=6)
        draw.line((x0 + 310, y0 + 325, x0 + 430, y0 + 445), fill=BLACK, width=22)
        for i in range(3):
            yy = y0 + 120 + i * 150
            draw.rounded_rectangle((x0 + 420, yy, x1 - 70, yy + 104), radius=22, fill=WHITE, outline=RED if i == 0 else BLACK, width=7)
            draw.ellipse((x0 + 448, yy + 28, x0 + 496, yy + 76), fill=RED if i == 0 else BLUE)
            draw.rectangle((x0 + 522, yy + 34, x1 - 120, yy + 54), fill=BLACK)
            draw.rectangle((x0 + 522, yy + 68, x1 - 230, yy + 84), fill=RED)
        draw_text_box(draw, (x0 + 118, y0 + 176, x0 + 312, y0 + 286), "GEO", fill=RED, max_size=74, stroke_width=2, stroke_fill=WHITE)

    elif kind == "openclaw":
        draw.rounded_rectangle((x0 + 76, y0 + 170, x1 - 76, y1 - 160), radius=28, fill=WHITE, outline=BLACK, width=9)
        draw.rectangle((x0 + 76, y1 - 160, x1 - 76, y1 - 94), fill=BLACK)
        draw.ellipse((cx - 112, cy - 120, cx + 112, cy + 104), fill=RED, outline=DARK_RED, width=8)
        draw.ellipse((cx - 78, cy - 56, cx - 44, cy - 22), fill=BLACK)
        draw.ellipse((cx + 44, cy - 56, cx + 78, cy - 22), fill=BLACK)
        draw.arc((cx - 60, cy - 20, cx + 60, cy + 76), start=20, end=160, fill=WHITE, width=8)
        for side in (-1, 1):
            bx = cx + side * 125
            draw.ellipse((bx - 50, cy - 156, bx + 50, cy - 56), fill=RED, outline=BLACK, width=5)
            draw.pieslice((bx - 48, cy - 154, bx + 48, cy - 58), 250 if side < 0 else -70, 70 if side < 0 else 290, fill=YELLOW)
        draw.line((cx - 48, cy + 105, cx - 82, cy + 178), fill=BLACK, width=8)
        draw.line((cx + 48, cy + 105, cx + 82, cy + 178), fill=BLACK, width=8)

    elif kind == "agent":
        draw.ellipse((cx - 150, cy - 192, cx + 150, cy + 108), fill=WHITE, outline=BLACK, width=8)
        draw.rectangle((cx - 70, cy - 250, cx + 70, cy - 190), fill=RED)
        draw.ellipse((cx - 76, cy - 80, cx - 30, cy - 34), fill=BLACK)
        draw.ellipse((cx + 30, cy - 80, cx + 76, cy - 34), fill=BLACK)
        draw.rounded_rectangle((cx - 74, cy + 4, cx + 74, cy + 48), radius=16, fill=RED)
        nodes = [(x0 + 95, y0 + 420), (x0 + 300, y0 + 520), (x1 - 300, y0 + 420), (x1 - 120, y0 + 555)]
        for a, b in zip(nodes, nodes[1:]):
            draw.line((a[0], a[1], b[0], b[1]), fill=BLACK, width=8)
        for i, (nx, ny) in enumerate(nodes):
            draw.ellipse((nx - 46, ny - 46, nx + 46, ny + 46), fill=RED if i % 2 == 0 else BLUE, outline=WHITE, width=5)

    elif kind == "fashion":
        draw.rounded_rectangle((x0 + 50, y0 + 108, cx - 24, y1 - 88), radius=26, fill=WHITE, outline=BLACK, width=8)
        draw.rounded_rectangle((cx + 24, y0 + 108, x1 - 50, y1 - 88), radius=26, fill=WHITE, outline=BLACK, width=8)
        draw_text_box(draw, (x0 + 80, y0 + 130, cx - 54, y0 + 210), "原图", fill=BLACK, max_size=42, stroke_width=0)
        draw_text_box(draw, (cx + 54, y0 + 130, x1 - 80, y0 + 210), "成品", fill=RED, max_size=42, stroke_width=1, stroke_fill=WHITE)
        for base_x, color in ((x0 + 210, BLUE), (cx + 185, RED)):
            draw.ellipse((base_x - 42, y0 + 245, base_x + 42, y0 + 329), fill="#ffd35a", outline=BLACK, width=5)
            draw.polygon([(base_x - 110, y0 + 365), (base_x + 110, y0 + 365), (base_x + 70, y0 + 620), (base_x - 70, y0 + 620)], fill=color, outline=BLACK)
        draw.polygon([(cx - 45, cy - 20), (cx + 45, cy - 20), (cx + 15, cy - 55), (cx + 15, cy + 15), (cx + 45, cy + 50), (cx - 45, cy + 50), (cx - 15, cy + 15), (cx - 15, cy - 55)], fill=BLACK)


def primary_layout(product: Product, out_path: Path) -> None:
    img, draw = base_canvas()
    header(draw, product.name, variant=product.layout)

    if product.layout == 0:
        draw_icon(draw, product.icon, (64, 238, 610, 972))
        draw.rounded_rectangle((640, 246, 1348, 602), radius=36, fill=WHITE, outline=RED, width=8)
        draw_multiline(draw, (670, 272, 1318, 575), product.headline, fill=RED, max_size=118, stroke_width=2, stroke_fill=WHITE)
        pill(draw, (640, 648, 1348, 776), product.subline, RED, max_size=72)
        pill(draw, (640, 822, 980, 934), product.badges[0], BLACK, max_size=58, stroke=None)
        pill(draw, (1008, 822, 1348, 934), product.badges[1], RED, max_size=58)

    elif product.layout == 1:
        draw.rounded_rectangle((82, 238, 1358, 600), radius=36, fill=WHITE, outline=BLACK, width=8)
        draw_icon(draw, product.icon, (116, 262, 622, 588))
        draw_multiline(draw, (660, 276, 1318, 570), product.headline, fill=RED, max_size=112, stroke_width=2, stroke_fill=WHITE)
        pill(draw, (126, 662, 1314, 790), product.subline, RED, max_size=76)
        pill(draw, (160, 862, 668, 984), product.badges[0], BLACK, max_size=60, stroke=None)
        pill(draw, (772, 862, 1280, 984), product.badges[1], RED, max_size=60)

    elif product.layout == 2:
        draw.rounded_rectangle((74, 238, 596, 982), radius=36, fill=WHITE, outline=BLACK, width=8)
        draw_icon(draw, product.icon, (86, 260, 584, 960))
        draw_multiline(draw, (640, 254, 1348, 534), product.headline, fill=RED, max_size=116, stroke_width=2, stroke_fill=WHITE)
        draw.rounded_rectangle((642, 590, 1350, 746), radius=32, fill=BLUE, outline=WHITE, width=6)
        draw_text_box(draw, (684, 612, 1308, 720), product.subline, max_size=72, stroke_width=2, stroke_fill=BLUE)
        pill(draw, (642, 812, 978, 930), product.badges[0], BLACK, max_size=58, stroke=None)
        pill(draw, (1014, 812, 1350, 930), product.badges[1], RED, max_size=58)

    elif product.layout == 3:
        draw_icon(draw, product.icon, (760, 228, 1350, 974))
        draw.rounded_rectangle((78, 256, 724, 558), radius=34, fill=WHITE, outline=RED, width=8)
        draw_multiline(draw, (116, 282, 688, 532), product.headline, fill=RED, max_size=108, stroke_width=2, stroke_fill=WHITE)
        pill(draw, (88, 626, 740, 754), product.subline, RED, max_size=68)
        pill(draw, (88, 830, 390, 940), product.badges[0], BLACK, max_size=54, stroke=None)
        pill(draw, (424, 830, 740, 940), product.badges[1], RED, max_size=54)

    elif product.layout == 4:
        draw.rounded_rectangle((82, 238, 1358, 430), radius=34, fill=BLACK)
        draw_multiline(draw, (116, 260, 1324, 408), product.headline, fill=WHITE, max_size=96, stroke_width=2, stroke_fill=BLACK)
        draw_icon(draw, product.icon, (78, 474, 718, 1020))
        draw.rounded_rectangle((760, 488, 1350, 664), radius=30, fill=RED, outline=WHITE, width=6)
        draw_text_box(draw, (790, 514, 1320, 638), product.subline, max_size=68, stroke_width=2, stroke_fill=DARK_RED)
        pill(draw, (764, 724, 1044, 846), product.badges[0], BLACK, max_size=54, stroke=None)
        pill(draw, (1070, 724, 1350, 846), product.badges[1], RED, max_size=54)

    elif product.layout == 5:
        draw_icon(draw, product.icon, (470, 242, 970, 842))
        draw.rounded_rectangle((74, 286, 464, 720), radius=36, fill=RED, outline=WHITE, width=6)
        draw_multiline(draw, (106, 322, 432, 686), product.headline, fill=WHITE, max_size=88, stroke_width=2, stroke_fill=DARK_RED)
        draw.rounded_rectangle((982, 286, 1360, 720), radius=36, fill=WHITE, outline=BLACK, width=8)
        draw_text_box(draw, (1022, 332, 1320, 486), product.subline, fill=RED, max_size=66, stroke_width=1, stroke_fill=WHITE)
        pill(draw, (1008, 536, 1334, 638), product.badges[0], BLACK, max_size=48, stroke=None)
        pill(draw, (154, 820, 1286, 952), product.badges[1], RED, max_size=76)

    elif product.layout == 6:
        draw_icon(draw, product.icon, (82, 234, 1358, 824))
        draw.rounded_rectangle((98, 858, 1342, 1008), radius=36, fill=RED, outline=WHITE, width=6)
        draw_multiline(draw, (130, 878, 1310, 990), product.headline, fill=WHITE, max_size=82, stroke_width=2, stroke_fill=DARK_RED)
        pill(draw, (132, 1060, 734, 1162), product.badges[0], BLACK, max_size=50, stroke=None)
        pill(draw, (782, 1060, 1308, 1162), product.badges[1], RED, max_size=50)

    elif product.layout == 7:
        draw.rounded_rectangle((78, 248, 1358, 604), radius=36, fill=WHITE, outline=RED, width=8)
        draw_multiline(draw, (112, 274, 1324, 574), product.headline, fill=RED, max_size=118, stroke_width=2, stroke_fill=WHITE)
        draw_icon(draw, product.icon, (110, 642, 1330, 1042))
        pill(draw, (126, 1080, 608, 1182), product.badges[0], BLACK, max_size=48, stroke=None)
        pill(draw, (656, 1080, 1314, 1182), product.subline, RED, max_size=50)

    elif product.layout == 8:
        draw.rounded_rectangle((86, 244, 1354, 406), radius=36, fill=RED, outline=WHITE, width=6)
        draw_text_box(draw, (126, 264, 1314, 384), product.headline[0], max_size=86, stroke_width=2, stroke_fill=DARK_RED)
        draw_icon(draw, product.icon, (312, 440, 1128, 930))
        pill(draw, (96, 972, 608, 1090), product.headline[1], BLACK, max_size=58, stroke=None)
        pill(draw, (646, 972, 1344, 1090), product.subline, RED, max_size=58)
        pill(draw, (214, 1132, 668, 1226), product.badges[0], BLACK, max_size=46, stroke=None)
        pill(draw, (720, 1132, 1226, 1226), product.badges[1], RED, max_size=46)

    elif product.layout == 9:
        draw_icon(draw, product.icon, (92, 252, 1348, 930))
        draw.rounded_rectangle((100, 936, 1340, 1068), radius=34, fill=WHITE, outline=BLACK, width=7)
        draw_multiline(draw, (130, 946, 1310, 1058), product.headline, fill=RED, max_size=74, stroke_width=1, stroke_fill=WHITE)
        pill(draw, (116, 1108, 666, 1210), product.badges[0], BLACK, max_size=50, stroke=None)
        pill(draw, (724, 1108, 1324, 1210), product.subline, RED, max_size=48)

    else:
        draw.rounded_rectangle((82, 240, 1358, 528), radius=36, fill=RED, outline=WHITE, width=6)
        draw_multiline(draw, (120, 264, 1320, 506), product.headline, fill=WHITE, max_size=100, stroke_width=2, stroke_fill=DARK_RED)
        draw_icon(draw, product.icon, (92, 560, 1348, 1040))
        pill(draw, (122, 1084, 674, 1188), product.badges[0], BLACK, max_size=50, stroke=None)
        pill(draw, (730, 1084, 1318, 1188), product.subline, RED, max_size=50)

    footer(draw, product.bottom)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, quality=96)


def support_layout(product: Product, index: int, out_path: Path) -> None:
    img, draw = base_canvas()
    header_title = {
        2: "服务流程",
        3: "适合场景",
        4: "交付内容",
        5: "下单前沟通",
    }[index]
    header(draw, f"{product.name} {header_title}", variant=product.layout + index)

    if index == 2:
        draw_text_box(draw, (80, 238, 1360, 350), "小白也能看懂的流程", fill=RED, max_size=76, stroke_width=2, stroke_fill=WHITE)
        xs = [118, 456, 794, 1132]
        for i, (x, step) in enumerate(zip(xs, product.flow), start=1):
            draw.rounded_rectangle((x - 76, 444, x + 232, 858), radius=34, fill=WHITE, outline=BLACK, width=7)
            draw.ellipse((x + 10, 476, x + 146, 612), fill=RED, outline=DARK_RED, width=5)
            draw_text_box(draw, (x + 28, 494, x + 128, 594), str(i), max_size=70, stroke_width=2, stroke_fill=DARK_RED)
            draw_multiline(draw, (x - 38, 654, x + 194, 818), [step], fill=BLACK, max_size=46, stroke_width=0)
            if i < 4:
                draw.polygon([(x + 258, 628), (x + 318, 676), (x + 258, 724)], fill=RED)
        pill(draw, (158, 1006, 1282, 1142), "先沟通需求 再安排交付", RED, max_size=70)

    elif index == 3:
        draw_text_box(draw, (80, 240, 1360, 350), "这些情况都可以先问", fill=RED, max_size=78, stroke_width=2, stroke_fill=WHITE)
        coords = [(90, 424), (744, 424), (90, 728), (744, 728)]
        for i, ((x, y), scene) in enumerate(zip(coords, product.scenes)):
            fill = BLACK if i % 2 else RED
            draw.rounded_rectangle((x, y, x + 606, y + 216), radius=34, fill=fill, outline=WHITE, width=5)
            draw_text_box(draw, (x + 42, y + 40, x + 564, y + 176), scene, max_size=60, stroke_width=2, stroke_fill=fill)
        pill(draw, (158, 1054, 1282, 1168), "按你的业务场景出方案", RED, max_size=66)

    elif index == 4:
        draw_text_box(draw, (80, 240, 1360, 350), "交付清楚 不懂可问", fill=RED, max_size=78, stroke_width=2, stroke_fill=WHITE)
        y = 438
        for i, item in enumerate(product.deliverables):
            box = (142, y + i * 146, 1298, y + 112 + i * 146)
            draw.rounded_rectangle(box, radius=28, fill=WHITE, outline=RED if i % 2 == 0 else BLACK, width=7)
            draw_check(draw, box[0] + 38, box[1] + 31, 0.75, RED)
            draw_text_box(draw, (box[0] + 126, box[1] + 12, box[2] - 44, box[3] - 12), item, fill=BLACK, max_size=58, stroke_width=0)
        pill(draw, (216, 1082, 1224, 1190), "交付后可沟通调整", RED, max_size=62)

    else:
        draw.rounded_rectangle((118, 268, 1322, 596), radius=38, fill=WHITE, outline=BLACK, width=8)
        draw_multiline(
            draw,
            (166, 302, 1274, 560),
            (product.headline[0], product.headline[1]),
            fill=RED,
            max_size=100,
            stroke_width=2,
            stroke_fill=WHITE,
        )
        pill(draw, (176, 672, 1264, 806), product.subline, RED, max_size=72)
        pill(draw, (190, 880, 660, 998), product.badges[0], BLACK, max_size=56, stroke=None)
        pill(draw, (780, 880, 1250, 998), product.badges[1], RED, max_size=56)
        pill(draw, (236, 1090, 1204, 1204), product.bottom, RED, max_size=58)

    footer(draw, "咨询后再下单 更好匹配需求")
    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, quality=96)


def products() -> list[Product]:
    return [
        Product(
            "01-AI获客系统",
            "AI获客系统",
            ("精准找客户", "自动化跟进"),
            "线索采集 私域成交",
            ("远程搭建", "新手可用"),
            "先沟通行业 再做方案",
            "lead",
            0,
            ("看行业", "定渠道", "搭系统", "教使用"),
            ("销售获客", "本地服务", "招商加盟", "客户跟进"),
            ("获客方案", "线索表格", "跟进流程", "使用教学"),
        ),
        Product(
            "02-AI短剧",
            "AI短剧",
            ("脚本分镜", "爆点剧情"),
            "台词 人设 镜头节奏",
            ("小白可拍", "可改稿"),
            "先聊题材 再写脚本",
            "drama",
            1,
            ("定题材", "做人设", "写脚本", "出分镜"),
            ("带货剧情", "口播短剧", "品牌故事", "账号内容"),
            ("选题方向", "完整脚本", "分镜说明", "拍摄建议"),
        ),
        Product(
            "03-AI客服",
            "AI客服",
            ("自动回复", "客户不漏单"),
            "店铺 网站 私域可用",
            ("话术训练", "省时省人"),
            "先测业务话术 再配置",
            "service",
            2,
            ("整理问题", "训练话术", "接入测试", "上线优化"),
            ("售前咨询", "知识库问答", "订单引导", "重复回复"),
            ("话术模板", "知识库配置", "测试优化", "使用说明"),
        ),
        Product(
            "04-AI写标书",
            "AI写标书",
            ("投标文件", "技术商务标"),
            "评分点 响应点整理",
            ("资料保密", "格式清楚"),
            "先看招标文件 再报价",
            "bid",
            3,
            ("看文件", "列目录", "写内容", "排版检查"),
            ("技术方案", "商务响应", "服务方案", "资质整理"),
            ("目录框架", "响应内容", "格式排版", "修改建议"),
        ),
        Product(
            "05-AI写报告",
            "AI写报告",
            ("报告成稿", "结构清楚"),
            "调研 总结 汇报都能做",
            ("快速整理", "可润色"),
            "先发要求 再出框架",
            "report",
            4,
            ("发资料", "搭框架", "写正文", "做润色"),
            ("工作总结", "调研报告", "项目方案", "复盘分析"),
            ("报告框架", "正文内容", "图表建议", "排版润色"),
        ),
        Product(
            "06-AI写简历",
            "AI写简历",
            ("简历优化", "岗位匹配"),
            "ATS关键词 亮点提炼",
            ("中英可改", "求职加分"),
            "先看岗位 再改简历",
            "resume",
            5,
            ("看岗位", "挖亮点", "改表达", "出成稿"),
            ("应届求职", "转行跳槽", "英文简历", "面试介绍"),
            ("简历成稿", "关键词优化", "排版调整", "求职信建议"),
        ),
        Product(
            "07-AI制作PPT",
            "AI制作PPT",
            ("汇报路演", "排版美化"),
            "内容梳理 版式设计",
            ("快速成稿", "版式好看"),
            "先发资料 再定页数",
            "ppt",
            6,
            ("发资料", "梳逻辑", "做版式", "出PPT"),
            ("工作汇报", "商业路演", "课件培训", "项目复盘"),
            ("内容大纲", "PPT成稿", "图表美化", "讲稿建议"),
        ),
        Product(
            "08-GEO优化",
            "GEO优化",
            ("AI搜索曝光", "品牌内容布局"),
            "豆包 DeepSeek GPT",
            ("品牌问答", "内容矩阵"),
            "先测品牌词 再优化",
            "geo",
            7,
            ("测词", "补资料", "做内容", "看效果"),
            ("品牌词优化", "产品词布局", "问答内容", "百科文章"),
            ("诊断建议", "关键词表", "内容方案", "优化清单"),
        ),
        Product(
            "09-OpenClaw小龙虾",
            "OpenClaw",
            ("WIN/MAC远程部署", "安装配置定制"),
            "MAC WIN 都支持",
            ("真人在线", "安装快速"),
            "先看电脑环境 再安装",
            "openclaw",
            8,
            ("看环境", "装依赖", "配流程", "教使用"),
            ("本地部署", "工作流导入", "skills定制", "环境调试"),
            ("远程安装", "配置调试", "教程说明", "问题排查"),
        ),
        Product(
            "10-AI智能体开发",
            "AI智能体",
            ("AI员工定制", "工作流自动化"),
            "扣子 Dify 知识库",
            ("流程自动化", "定制开发"),
            "先看业务流程 再搭建",
            "agent",
            9,
            ("梳流程", "搭节点", "接工具", "测试交付"),
            ("客服员工", "销售助手", "资料整理", "报告生成"),
            ("流程图", "智能体配置", "知识库", "测试说明"),
        ),
        Product(
            "11-AI电商换装",
            "AI电商换装",
            ("模特上身图", "主图详情页"),
            "服装换模特 背景可换",
            ("电商可用", "批量出图"),
            "先看原图 再定效果",
            "fashion",
            10,
            ("看原图", "定风格", "生成图", "修细节"),
            ("服装主图", "模特上身", "背景替换", "详情场景"),
            ("主图成品", "详情配图", "换装流程", "批量建议"),
        ),
    ]


def backup_upload_dir(path: Path) -> None:
    if not path.exists():
        return
    old_pngs = sorted(path.glob("*.png"))
    if not old_pngs:
        return
    backup = path.parent / f"_旧上传主图备份-{datetime.now().strftime('%Y%m%d-%H%M%S')}"
    backup.mkdir(parents=True, exist_ok=True)
    for png in old_pngs:
        shutil.copy2(png, backup / png.name)
        png.unlink()


def write_product(product: Product) -> Path:
    category_dir = ROOT / product.folder
    primary_dir = category_dir / "差异化黄红主图"
    upload_dir = category_dir / "上传用-爆款主图5张"
    new_upload_dir = category_dir / "上传用-差异化主图5张"
    category_dir.mkdir(parents=True, exist_ok=True)
    primary_dir.mkdir(parents=True, exist_ok=True)
    upload_dir.mkdir(parents=True, exist_ok=True)
    new_upload_dir.mkdir(parents=True, exist_ok=True)
    backup_upload_dir(upload_dir)

    outputs = [
        (1, primary_layout, "01-主图-差异化黄红风.png"),
        (2, support_layout, "02-主图-服务流程.png"),
        (3, support_layout, "03-主图-适合场景.png"),
        (4, support_layout, "04-主图-交付内容.png"),
        (5, support_layout, "05-主图-下单沟通.png"),
    ]

    first_path = primary_dir / "01-主展示图-差异化黄红风.png"
    primary_layout(product, first_path)

    for idx, renderer, filename in outputs:
        out = new_upload_dir / filename
        if idx == 1:
            primary_layout(product, out)
        else:
            support_layout(product, idx, out)
        shutil.copy2(out, upload_dir / filename)

    if product.folder == "01-AI获客系统":
        LEGACY_AI_HUOKE_DIR.mkdir(parents=True, exist_ok=True)
        primary_layout(product, LEGACY_AI_HUOKE_DIR / "01-主图-差异化黄红风.png")

    return first_path


def make_overview(paths: list[Path]) -> Path:
    thumb = 360
    gap = 24
    cols = 4
    rows = math.ceil(len(paths) / cols)
    canvas = Image.new("RGB", (cols * thumb + (cols + 1) * gap, rows * thumb + (rows + 1) * gap), "#f4f4f4")
    for idx, path in enumerate(paths):
        img = Image.open(path).convert("RGB").resize((thumb, thumb), Image.LANCZOS)
        x = gap + (idx % cols) * (thumb + gap)
        y = gap + (idx // cols) * (thumb + gap)
        canvas.paste(img, (x, y))
    out = ROOT / "差异化黄红主图总览.jpg"
    canvas.save(out, quality=94)
    return out


def main() -> None:
    paths = [write_product(product) for product in products()]
    overview = make_overview(paths)
    print(f"generated {len(paths)} distinct primary images")
    print(overview)


if __name__ == "__main__":
    main()
