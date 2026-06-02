from __future__ import annotations

import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

from generate_taobao_distinct_main_images import products


ROOT = Path("/Users/tangjr/Desktop/淘宝AI商品上架素材")
SIZE = 1440
YELLOW = "#fff100"
RED = "#e60012"
DARK_RED = "#a40000"
BLACK = "#050505"
WHITE = "#ffffff"
BLUE = "#075b91"

FONT_CANDIDATES = [
    "/System/Library/Fonts/STHeiti Medium.ttc",
    "/System/Library/Fonts/Hiragino Sans GB.ttc",
    "/System/Library/Fonts/Supplemental/Songti.ttc",
    "/Library/Fonts/Arial Unicode.ttf",
]


def font(size: int) -> ImageFont.FreeTypeFont:
    for candidate in FONT_CANDIDATES:
        path = Path(candidate)
        if path.exists():
            return ImageFont.truetype(str(path), size=size)
    return ImageFont.load_default()


def measure(draw: ImageDraw.ImageDraw, text: str, ft: ImageFont.ImageFont, stroke: int = 0) -> tuple[int, int]:
    box = draw.textbbox((0, 0), text, font=ft, stroke_width=stroke)
    return box[2] - box[0], box[3] - box[1]


def fit(draw: ImageDraw.ImageDraw, text: str, box: tuple[int, int, int, int], max_size: int, min_size: int = 28, stroke: int = 0):
    width = box[2] - box[0]
    height = box[3] - box[1]
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        tw, th = measure(draw, text, ft, stroke)
        if tw <= width and th <= height:
            return ft
    return font(min_size)


def fit_lines(draw, lines, box, max_size, min_size=28, stroke=0, gap_ratio=0.18):
    width = box[2] - box[0]
    height = box[3] - box[1]
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        gap = int(size * gap_ratio)
        dims = [measure(draw, line, ft, stroke) for line in lines]
        if max(w for w, _ in dims) <= width and sum(h for _, h in dims) + gap * (len(lines) - 1) <= height:
            return ft
    return font(min_size)


def text(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    value: str,
    *,
    fill: str = WHITE,
    max_size: int = 90,
    stroke: int = 0,
    stroke_fill: str = BLACK,
    align: str = "center",
    shadow: bool = False,
) -> None:
    ft = fit(draw, value, box, max_size, stroke=stroke)
    tw, th = measure(draw, value, ft, stroke)
    if align == "left":
        x = box[0]
    elif align == "right":
        x = box[2] - tw
    else:
        x = box[0] + (box[2] - box[0] - tw) / 2
    y = box[1] + (box[3] - box[1] - th) / 2 - 6
    if shadow:
        draw.text((x + 8, y + 9), value, font=ft, fill="#4a0000", stroke_width=stroke, stroke_fill="#4a0000")
    draw.text((x, y), value, font=ft, fill=fill, stroke_width=stroke, stroke_fill=stroke_fill)


def lines(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    values: tuple[str, ...] | list[str],
    *,
    fill: str = WHITE,
    max_size: int = 110,
    stroke: int = 0,
    stroke_fill: str = BLACK,
    gap_ratio: float = 0.18,
    shadow: bool = False,
) -> None:
    ft = fit_lines(draw, values, box, max_size, stroke=stroke, gap_ratio=gap_ratio)
    gap = int(ft.size * gap_ratio)
    dims = [measure(draw, line, ft, stroke) for line in values]
    total_h = sum(h for _, h in dims) + gap * (len(values) - 1)
    y = box[1] + (box[3] - box[1] - total_h) / 2 - 6
    for line, (tw, th) in zip(values, dims):
        x = box[0] + (box[2] - box[0] - tw) / 2
        if shadow:
            draw.text((x + 8, y + 9), line, font=ft, fill="#4a0000", stroke_width=stroke, stroke_fill="#4a0000")
        draw.text((x, y), line, font=ft, fill=fill, stroke_width=stroke, stroke_fill=stroke_fill)
        y += th + gap


def rounded(draw, box, fill, outline=None, width=0, radius=34):
    draw.rounded_rectangle(box, radius=radius, fill=fill, outline=outline, width=width)


def pill(draw, box, value, fill=RED, *, max_size=58, text_fill=WHITE, outline=WHITE):
    rounded(draw, box, fill, outline, 4 if outline else 0, radius=(box[3] - box[1]) // 2)
    text(draw, (box[0] + 24, box[1] + 8, box[2] - 24, box[3] - 8), value, fill=text_fill, max_size=max_size, stroke=1, stroke_fill=fill)


def canvas() -> tuple[Image.Image, ImageDraw.ImageDraw]:
    img = Image.new("RGB", (SIZE, SIZE), YELLOW)
    draw = ImageDraw.Draw(img)
    for y in range(0, SIZE):
        if y % 6 < 3:
            draw.line((0, y, SIZE, y), fill="#fff64c")
    for x in range(-SIZE, SIZE * 2, 120):
        draw.line((x, 0, x + SIZE, SIZE), fill="#ffd900", width=7)
    rounded(draw, (28, 28, SIZE - 28, SIZE - 28), None, RED, 18, radius=38)
    rounded(draw, (52, 52, SIZE - 52, SIZE - 52), None, "#ff7a00", 4, radius=28)
    return img, draw


def brand_header(draw, name, style):
    if style in (2, 7):
        rounded(draw, (66, 58, SIZE - 66, 184), RED, DARK_RED, 4, radius=36)
        text(draw, (104, 74, SIZE - 104, 164), name, max_size=82, stroke=3, stroke_fill=DARK_RED, shadow=True)
    elif style in (4, 10):
        rounded(draw, (72, 62, 430, 188), BLACK, None, 0, radius=32)
        text(draw, (98, 80, 404, 170), name, max_size=58, stroke=1, stroke_fill=BLACK)
        rounded(draw, (462, 62, SIZE - 72, 188), RED, None, 0, radius=32)
        text(draw, (500, 80, SIZE - 110, 170), "淘宝服务主图", max_size=58, stroke=2, stroke_fill=DARK_RED)
    else:
        rounded(draw, (160, 56, SIZE - 160, 188), RED, DARK_RED, 4, radius=38)
        text(draw, (198, 74, SIZE - 198, 166), name, max_size=86, stroke=4, stroke_fill=DARK_RED, shadow=True)


def bottom_bar(draw, value):
    pill(draw, (178, 1260, SIZE - 178, 1360), value, RED, max_size=62)


def primary(product, out_path: Path) -> None:
    img, draw = canvas()
    s = product.layout
    brand_header(draw, product.name, s)
    h1, h2 = product.headline

    if s == 0:
        rounded(draw, (84, 232, 1356, 562), WHITE, RED, 10, radius=38)
        lines(draw, (120, 258, 1320, 536), (h1, h2), fill=RED, max_size=132, stroke=3, stroke_fill=WHITE)
        rounded(draw, (92, 642, 902, 806), BLACK, None, 0, radius=42)
        text(draw, (130, 668, 864, 780), product.subline, max_size=82, stroke=2, stroke_fill=BLACK)
        pill(draw, (950, 642, 1346, 806), product.badges[0], RED, max_size=68)
        pill(draw, (138, 900, 660, 1026), product.badges[1], RED, max_size=64)
        pill(draw, (740, 900, 1302, 1026), "下单前先咨询", BLACK, max_size=64, outline=None)

    elif s == 1:
        draw.polygon([(66, 230), (980, 230), (780, 704), (66, 704)], fill=RED)
        lines(draw, (112, 270, 836, 662), (h1, h2), fill=WHITE, max_size=126, stroke=2, stroke_fill=DARK_RED)
        rounded(draw, (818, 286, 1330, 520), WHITE, BLACK, 8, radius=30)
        text(draw, (860, 318, 1288, 488), product.subline, fill=RED, max_size=70, stroke=2, stroke_fill=WHITE)
        pill(draw, (160, 820, 680, 954), product.badges[0], BLACK, max_size=66, outline=None)
        pill(draw, (760, 820, 1280, 954), product.badges[1], RED, max_size=66)

    elif s == 2:
        rounded(draw, (94, 244, 1346, 514), RED, WHITE, 8, radius=34)
        text(draw, (140, 278, 1300, 476), h1, max_size=122, stroke=3, stroke_fill=DARK_RED)
        rounded(draw, (168, 588, 1272, 824), BLACK, None, 0, radius=38)
        text(draw, (210, 620, 1230, 790), h2, max_size=116, stroke=2, stroke_fill=BLACK)
        pill(draw, (174, 920, 680, 1042), product.subline, RED, max_size=58)
        pill(draw, (756, 920, 1266, 1042), product.badges[1], BLACK, max_size=58, outline=None)

    elif s == 3:
        rounded(draw, (86, 236, 774, 582), WHITE, RED, 9, radius=34)
        lines(draw, (126, 270, 734, 548), (h1, h2), fill=RED, max_size=108, stroke=2, stroke_fill=WHITE)
        rounded(draw, (812, 248, 1324, 780), BLACK, WHITE, 6, radius=42)
        text(draw, (852, 300, 1284, 432), product.badges[0], max_size=72, stroke=2, stroke_fill=BLACK)
        text(draw, (852, 486, 1284, 610), product.badges[1], max_size=72, stroke=2, stroke_fill=BLACK)
        pill(draw, (120, 830, 748, 970), product.subline, RED, max_size=66)
        pill(draw, (806, 850, 1306, 960), "先看资料", RED, max_size=62)

    elif s == 4:
        rounded(draw, (88, 236, 1348, 418), BLACK, None, 0, radius=34)
        text(draw, (130, 260, 1306, 394), h1, max_size=108, stroke=2, stroke_fill=BLACK)
        rounded(draw, (88, 500, 1348, 692), RED, WHITE, 6, radius=34)
        text(draw, (130, 526, 1306, 666), h2, max_size=112, stroke=2, stroke_fill=DARK_RED)
        rounded(draw, (156, 794, 1284, 934), WHITE, BLACK, 7, radius=30)
        text(draw, (198, 818, 1242, 908), product.subline, fill=BLACK, max_size=68)
        pill(draw, (206, 1020, 668, 1138), product.badges[0], BLACK, max_size=56, outline=None)
        pill(draw, (766, 1020, 1234, 1138), product.badges[1], RED, max_size=56)

    elif s == 5:
        rounded(draw, (86, 236, 548, 940), RED, WHITE, 7, radius=38)
        lines(draw, (130, 292, 504, 892), (h1, h2), fill=WHITE, max_size=96, stroke=2, stroke_fill=DARK_RED)
        rounded(draw, (604, 256, 1344, 560), WHITE, BLACK, 8, radius=34)
        text(draw, (650, 298, 1298, 514), product.subline, fill=RED, max_size=82, stroke=2, stroke_fill=WHITE)
        pill(draw, (640, 662, 1310, 800), product.badges[0], BLACK, max_size=70, outline=None)
        pill(draw, (640, 888, 1310, 1018), product.badges[1], RED, max_size=66)

    elif s == 6:
        rounded(draw, (82, 236, 1358, 542), WHITE, RED, 9, radius=36)
        text(draw, (122, 274, 1318, 498), h1, fill=RED, max_size=128, stroke=3, stroke_fill=WHITE)
        rounded(draw, (116, 618, 1324, 802), RED, WHITE, 7, radius=34)
        text(draw, (156, 648, 1284, 774), h2, max_size=94, stroke=2, stroke_fill=DARK_RED)
        pill(draw, (130, 902, 622, 1026), product.badges[0], BLACK, max_size=60, outline=None)
        pill(draw, (700, 902, 1310, 1026), product.subline, RED, max_size=58)

    elif s == 7:
        rounded(draw, (86, 238, 1354, 512), WHITE, RED, 9, radius=34)
        lines(draw, (130, 268, 1310, 486), (h1, h2), fill=RED, max_size=106, stroke=2, stroke_fill=WHITE)
        for i, label in enumerate(("品牌词", "产品词", "问答词")):
            y = 610 + i * 132
            rounded(draw, (166, y, 1274, y + 92), WHITE, BLACK if i == 1 else RED, 7, radius=26)
            pill(draw, (196, y + 18, 418, y + 74), label, RED if i != 1 else BLACK, max_size=34, outline=None)
            draw.rectangle((470, y + 30, 1190, y + 48), fill=RED if i == 0 else BLACK)
            draw.rectangle((470, y + 60, 1030, y + 74), fill=BLUE)
        pill(draw, (250, 1044, 1190, 1160), product.subline, RED, max_size=58)

    elif s == 8:
        rounded(draw, (88, 238, 1352, 384), RED, WHITE, 7, radius=34)
        text(draw, (130, 260, 1310, 362), h1, max_size=82, stroke=2, stroke_fill=DARK_RED)
        rounded(draw, (98, 470, 626, 720), BLACK, None, 0, radius=34)
        text(draw, (130, 506, 594, 684), "MAC WIN", max_size=90, stroke=2, stroke_fill=BLACK)
        rounded(draw, (704, 470, 1342, 720), RED, WHITE, 6, radius=34)
        text(draw, (740, 506, 1306, 684), "都支持", max_size=102, stroke=2, stroke_fill=DARK_RED)
        pill(draw, (110, 830, 654, 954), product.badges[0], BLACK, max_size=62, outline=None)
        pill(draw, (760, 830, 1300, 954), product.badges[1], RED, max_size=62)
        pill(draw, (238, 1040, 1202, 1150), product.subline, RED, max_size=64)

    elif s == 9:
        rounded(draw, (92, 236, 1348, 558), BLACK, None, 0, radius=38)
        lines(draw, (134, 272, 1306, 524), (h1, h2), fill=WHITE, max_size=112, stroke=2, stroke_fill=BLACK)
        for i, label in enumerate(("客服", "销售", "运营", "报告")):
            x = 150 + i * 300
            rounded(draw, (x, 664, x + 236, 820), RED if i % 2 else WHITE, BLACK, 7, radius=28)
            text(draw, (x + 18, 690, x + 218, 796), label, fill=WHITE if i % 2 else RED, max_size=58, stroke=1, stroke_fill=DARK_RED if i % 2 else WHITE)
        pill(draw, (184, 942, 708, 1064), product.badges[0], RED, max_size=58)
        pill(draw, (760, 942, 1256, 1064), product.badges[1], BLACK, max_size=58, outline=None)

    else:
        draw.rectangle((58, 230, 720, 930), fill=BLACK)
        draw.rectangle((720, 230, 1382, 930), fill=RED)
        text(draw, (100, 278, 678, 388), "原图", max_size=74, stroke=2, stroke_fill=BLACK)
        text(draw, (760, 278, 1340, 388), "成品", max_size=74, stroke=2, stroke_fill=DARK_RED)
        lines(draw, (104, 474, 674, 810), (h1,), fill=WHITE, max_size=108, stroke=2, stroke_fill=BLACK)
        lines(draw, (770, 474, 1336, 810), (h2,), fill=WHITE, max_size=108, stroke=2, stroke_fill=DARK_RED)
        pill(draw, (140, 1002, 632, 1120), product.badges[0], BLACK, max_size=54, outline=None)
        pill(draw, (786, 1002, 1300, 1120), product.subline, RED, max_size=52)

    bottom_bar(draw, product.bottom)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, quality=96)


def support(product, index: int, out_path: Path) -> None:
    img, draw = canvas()
    brand_header(draw, product.name, product.layout + index)
    if index == 2:
        title = "服务流程"
        data = product.flow
    elif index == 3:
        title = "适合场景"
        data = product.scenes
    elif index == 4:
        title = "交付内容"
        data = product.deliverables
    else:
        title = "下单前沟通"
        data = ("先发需求", "确认范围", "再下单", "再交付")

    rounded(draw, (110, 240, 1330, 410), RED, WHITE, 6, radius=34)
    text(draw, (150, 268, 1290, 382), title, max_size=86, stroke=2, stroke_fill=DARK_RED)
    coords = [(112, 500), (744, 500), (112, 806), (744, 806)]
    for i, (x, y) in enumerate(coords):
        fill = BLACK if i % 2 else WHITE
        outline = RED if i % 2 == 0 else WHITE
        rounded(draw, (x, y, x + 584, y + 214), fill, outline, 7, radius=34)
        badge_fill = RED if i % 2 == 0 else WHITE
        badge_text = WHITE if i % 2 == 0 else RED
        pill(draw, (x + 34, y + 36, x + 168, y + 104), str(i + 1), badge_fill, max_size=42, text_fill=badge_text, outline=None)
        text(draw, (x + 194, y + 36, x + 540, y + 176), data[i], fill=BLACK if i % 2 == 0 else WHITE, max_size=58, stroke=0)
    bottom_bar(draw, "咨询后再下单 更好匹配需求")
    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, quality=96)


def write_all() -> list[Path]:
    primary_paths: list[Path] = []
    for product in products():
        out_dir = ROOT / product.folder / "上传用-强冲击主图5张"
        out_dir.mkdir(parents=True, exist_ok=True)
        for old in out_dir.glob("*.png"):
            old.unlink()
        primary_path = out_dir / "01-主图-强冲击版.png"
        primary(product, primary_path)
        primary_paths.append(primary_path)
        for idx, name in (
            (2, "02-主图-服务流程.png"),
            (3, "03-主图-适合场景.png"),
            (4, "04-主图-交付内容.png"),
            (5, "05-主图-下单沟通.png"),
        ):
            support(product, idx, out_dir / name)
    return primary_paths


def overview(paths: list[Path]) -> Path:
    thumb = 360
    gap = 24
    cols = 4
    rows = math.ceil(len(paths) / cols)
    img = Image.new("RGB", (cols * thumb + (cols + 1) * gap, rows * thumb + (rows + 1) * gap), "#efefef")
    for idx, path in enumerate(paths):
        tile = Image.open(path).convert("RGB").resize((thumb, thumb), Image.LANCZOS)
        x = gap + (idx % cols) * (thumb + gap)
        y = gap + (idx // cols) * (thumb + gap)
        img.paste(tile, (x, y))
    out = ROOT / "强冲击主图总览.jpg"
    img.save(out, quality=94)
    return out


def main() -> None:
    paths = write_all()
    out = overview(paths)
    print(out)


if __name__ == "__main__":
    main()
