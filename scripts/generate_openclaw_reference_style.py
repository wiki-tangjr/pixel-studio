from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


SIZE = 1440
OUT_DIR = Path("/Users/tangjr/Desktop/淘宝AI商品上架素材/09-OpenClaw小龙虾/参考风格主图")
OUT = OUT_DIR / "01-OpenClaw在线部署-参考风格.png"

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


def bbox(draw: ImageDraw.ImageDraw, text: str, ft: ImageFont.ImageFont, stroke: int = 0) -> tuple[int, int]:
    box = draw.textbbox((0, 0), text, font=ft, stroke_width=stroke)
    return box[2] - box[0], box[3] - box[1]


def fit(draw: ImageDraw.ImageDraw, text: str, max_w: int, max_h: int, max_size: int, min_size: int = 26, stroke: int = 0):
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        w, h = bbox(draw, text, ft, stroke)
        if w <= max_w and h <= max_h:
            return ft
    return font(min_size)


def text_box(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    text: str,
    *,
    fill: str = "#ffffff",
    max_size: int = 80,
    stroke: int = 0,
    stroke_fill: str = "#000000",
    shadow: bool = False,
) -> None:
    x0, y0, x1, y1 = box
    ft = fit(draw, text, x1 - x0, y1 - y0, max_size, stroke=stroke)
    w, h = bbox(draw, text, ft, stroke)
    x = x0 + (x1 - x0 - w) / 2
    y = y0 + (y1 - y0 - h) / 2 - 6
    if shadow:
        draw.text((x + 7, y + 8), text, font=ft, fill="#351016", stroke_width=stroke, stroke_fill="#351016")
    draw.text((x, y), text, font=ft, fill=fill, stroke_width=stroke, stroke_fill=stroke_fill)


def round_rect(draw, box, fill, outline=None, width=0, radius=38):
    draw.rounded_rectangle(box, radius=radius, fill=fill, outline=outline, width=width)


def pill(draw, box, text, fill, *, text_fill="#ffffff", max_size=58, outline=None, stroke_fill=None):
    round_rect(draw, box, fill, outline=outline, width=4 if outline else 0, radius=(box[3] - box[1]) // 2)
    text_box(
        draw,
        (box[0] + 24, box[1] + 8, box[2] - 24, box[3] - 8),
        text,
        fill=text_fill,
        max_size=max_size,
        stroke=1,
        stroke_fill=stroke_fill or fill,
    )


def draw_robot(draw, x: int, y: int, scale: float = 1.0) -> None:
    s = scale
    draw.line((x + 72 * s, y + 4 * s, x + 72 * s, y + 28 * s), fill="#ef3b2d", width=int(7 * s))
    draw.ellipse((x + 62 * s, y - 8 * s, x + 82 * s, y + 12 * s), fill="#ef3b2d")
    round_rect(draw, (x + 18 * s, y + 28 * s, x + 126 * s, y + 112 * s), "#e60012", "#1f5d87", int(8 * s), int(22 * s))
    draw.rectangle((x + 42 * s, y + 18 * s, x + 102 * s, y + 30 * s), fill="#1f5d87")
    draw.ellipse((x + 42 * s, y + 58 * s, x + 58 * s, y + 74 * s), fill="#12d9ff")
    draw.ellipse((x + 88 * s, y + 58 * s, x + 104 * s, y + 74 * s), fill="#12d9ff")
    draw.rounded_rectangle((x + 52 * s, y + 88 * s, x + 94 * s, y + 98 * s), radius=int(4 * s), fill="#ffcc42")
    draw.line((x + 18 * s, y + 66 * s, x - 10 * s, y + 66 * s), fill="#1f5d87", width=int(8 * s))
    draw.line((x + 126 * s, y + 66 * s, x + 154 * s, y + 66 * s), fill="#1f5d87", width=int(8 * s))
    draw.line((x + 46 * s, y + 112 * s, x + 28 * s, y + 140 * s), fill="#1f5d87", width=int(8 * s))
    draw.line((x + 98 * s, y + 112 * s, x + 116 * s, y + 140 * s), fill="#1f5d87", width=int(8 * s))


def draw_rocket(draw, x: int, y: int, scale: float = 1.0) -> None:
    s = scale
    body = [(x + 52 * s, y + 0 * s), (x + 112 * s, y + 88 * s), (x + 28 * s, y + 132 * s)]
    draw.polygon(body, fill="#ffffff", outline="#1f2c39")
    draw.line((x + 52 * s, y, x + 112 * s, y + 88 * s, x + 28 * s, y + 132 * s, x + 52 * s, y), fill="#1f2c39", width=int(6 * s))
    draw.polygon([(x + 68 * s, y + 78 * s), (x + 130 * s, y + 116 * s), (x + 90 * s, y + 136 * s)], fill="#e60012", outline="#1f2c39")
    draw.polygon([(x + 34 * s, y + 94 * s), (x + 10 * s, y + 160 * s), (x + 64 * s, y + 132 * s)], fill="#e60012", outline="#1f2c39")
    draw.ellipse((x + 55 * s, y + 50 * s, x + 83 * s, y + 78 * s), fill="#00b7d7", outline="#1f2c39", width=int(4 * s))
    draw.polygon([(x + 12 * s, y + 144 * s), (x - 24 * s, y + 206 * s), (x + 40 * s, y + 168 * s)], fill="#ffcc42")
    draw.polygon([(x + 36 * s, y + 158 * s), (x + 8 * s, y + 236 * s), (x + 74 * s, y + 176 * s)], fill="#ff5b1a")


def vertical_gradient() -> Image.Image:
    top = (86, 17, 29)
    bottom = (121, 31, 34)
    img = Image.new("RGB", (SIZE, SIZE), top)
    pix = img.load()
    for y in range(SIZE):
        t = y / (SIZE - 1)
        color = tuple(int(top[i] * (1 - t) + bottom[i] * t) for i in range(3))
        for x in range(SIZE):
            pix[x, y] = color
    return img


def main() -> None:
    img = vertical_gradient()
    draw = ImageDraw.Draw(img)

    cream = "#f7d978"
    burgundy = "#6b1720"
    orange = "#ff4b19"
    teal = "#167083"
    blue = "#0e5c78"
    gold = "#ffd46a"
    black = "#202020"

    # Outer frame.
    round_rect(draw, (58, 58, SIZE - 58, SIZE - 58), None, cream, 6, 42)
    round_rect(draw, (82, 82, SIZE - 82, SIZE - 84), None, "#d9b25b", 2, 30)

    # Header.
    round_rect(draw, (96, 96, SIZE - 96, 284), cream, None, 0, 42)
    draw_robot(draw, 158, 128, 1.08)
    text_box(draw, (420, 112, 1088, 244), "OpenClaw", fill="#3b3b3b", max_size=108, stroke=1, stroke_fill=cream)

    # Main headline.
    text_box(draw, (438, 318, SIZE - 126, 456), "OpenClaw在线部署", fill="#ffffff", max_size=96, stroke=4, stroke_fill="#3a1116", shadow=True)
    text_box(draw, (190, 470, SIZE - 150, 570), "企业级AI机器人部署服务", fill="#d9d9d9", max_size=78, stroke=3, stroke_fill="#3a1116", shadow=True)

    # Promo tag.
    draw.polygon([(86, 328), (424, 328), (386, 444), (86, 444)], fill=orange)
    text_box(draw, (110, 350, 360, 422), "618开门红", fill="#ffffff", max_size=50, stroke=1, stroke_fill=orange)

    # Compatibility row.
    round_rect(draw, (150, 618, SIZE - 150, 790), blue, "#09465b", 5, 34)
    text_box(draw, (190, 644, 1082, 762), "MAC / Windows 全平台兼容", fill="#ffffff", max_size=76, stroke=2, stroke_fill=blue)
    round_rect(draw, (1120, 666, 1274, 748), "#eadfc2", "#6b644e", 3, 42)
    draw.ellipse((1200, 675, 1262, 737), fill="#d8c8a1", outline="#81745c", width=3)

    # Two service tabs.
    round_rect(draw, (150, 848, 710, 1014), black, None, 0, 18)
    text_box(draw, (180, 876, 680, 986), "远程部署", fill="#ffffff", max_size=76, stroke=2, stroke_fill=black)
    round_rect(draw, (710, 848, SIZE - 150, 1014), gold, None, 0, 18)
    text_box(draw, (742, 876, SIZE - 182, 986), "1对1技术服务", fill="#1d1d1d", max_size=72, stroke=1, stroke_fill=gold)

    # Info blue card.
    round_rect(draw, (150, 1014, SIZE - 150, 1218), teal, "#0b4e60", 4, 14)
    draw_rocket(draw, 214, 1040, 1.35)
    text_box(draw, (390, 1042, SIZE - 208, 1126), "远程协助·包安装成功·不成功退款", fill="#ffffff", max_size=50, stroke=1, stroke_fill=teal)
    text_box(draw, (390, 1128, SIZE - 228, 1196), "24小时资深IT工程师支持", fill="#ffffff", max_size=64, stroke=2, stroke_fill=teal)

    # Limited badge, partially outside card.
    draw.ellipse((1188, 1128, 1378, 1318), fill=gold, outline="#9b761e", width=5)
    text_box(draw, (1218, 1170, 1350, 1260), "限时", fill="#5b3700", max_size=48, stroke=1, stroke_fill=gold)

    # Bottom strip.
    round_rect(draw, (58, 1234, SIZE - 58, 1376), orange, None, 0, 36)
    text_box(draw, (100, 1258, SIZE - 100, 1350), "OpenClaw龙虾工程师24小时在线安装", fill="#ffffff", max_size=58, stroke=1, stroke_fill=orange)

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    img.save(OUT, quality=96)
    print(OUT)


if __name__ == "__main__":
    main()
