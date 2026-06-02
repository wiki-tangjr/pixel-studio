from __future__ import annotations

import shutil
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
from typing import Iterable

from PIL import Image, ImageDraw, ImageFont


ROOT = Path("/Users/tangjr/Desktop/淘宝AI商品上架素材")
AI_HUOKE_DIR = Path("/Users/tangjr/Desktop/AI获客系统淘宝主图-重点版")
SIZE = 1440


FONT_CANDIDATES = [
    "/System/Library/Fonts/STHeiti Medium.ttc",
    "/System/Library/Fonts/Hiragino Sans GB.ttc",
    "/System/Library/Fonts/Supplemental/Arial Bold.ttf",
]


@dataclass(frozen=True)
class Category:
    folder: str
    brand: str
    hero: str
    sub: str
    support: str
    fast: str
    trust: str
    bottom: str
    small: str
    variants: tuple[tuple[str, str, str, str, str], ...]


def font(size: int) -> ImageFont.FreeTypeFont:
    for candidate in FONT_CANDIDATES:
        path = Path(candidate)
        if path.exists():
            return ImageFont.truetype(str(path), size=size)
    return ImageFont.load_default()


def text_size(draw: ImageDraw.ImageDraw, text: str, ft: ImageFont.ImageFont, stroke: int = 0) -> tuple[int, int]:
    box = draw.textbbox((0, 0), text, font=ft, stroke_width=stroke)
    return box[2] - box[0], box[3] - box[1]


def fit_font(draw: ImageDraw.ImageDraw, text: str, max_width: int, max_size: int, min_size: int = 34, stroke: int = 0) -> ImageFont.FreeTypeFont:
    for size in range(max_size, min_size - 1, -2):
        ft = font(size)
        width, _ = text_size(draw, text, ft, stroke)
        if width <= max_width:
            return ft
    return font(min_size)


def draw_center(
    draw: ImageDraw.ImageDraw,
    y: int,
    text: str,
    max_width: int,
    max_size: int,
    fill: str,
    stroke_fill: str | None = None,
    stroke_width: int = 0,
    shadow: bool = False,
) -> int:
    ft = fit_font(draw, text, max_width, max_size, stroke=stroke_width)
    w, h = text_size(draw, text, ft, stroke_width)
    x = (SIZE - w) // 2
    if shadow:
        draw.text((x + 7, y + 8), text, font=ft, fill="#7a1d10", stroke_width=stroke_width, stroke_fill="#7a1d10")
    draw.text(
        (x, y),
        text,
        font=ft,
        fill=fill,
        stroke_width=stroke_width,
        stroke_fill=stroke_fill or fill,
    )
    return y + h


def draw_pill(
    draw: ImageDraw.ImageDraw,
    box: tuple[int, int, int, int],
    text: str,
    fill: str,
    text_fill: str = "#ffffff",
    max_size: int = 76,
    stroke: str | None = "#ffffff",
) -> None:
    x0, y0, x1, y1 = box
    draw.rounded_rectangle(box, radius=38, fill=fill, outline=stroke, width=4 if stroke else 0)
    ft = fit_font(draw, text, x1 - x0 - 46, max_size, min_size=28, stroke=2)
    w, h = text_size(draw, text, ft, 2)
    draw.text(
        (x0 + (x1 - x0 - w) / 2, y0 + (y1 - y0 - h) / 2 - 5),
        text,
        font=ft,
        fill=text_fill,
        stroke_width=2,
        stroke_fill="#222222" if fill == "#ffffff" else fill,
    )


def wrap_lines(draw: ImageDraw.ImageDraw, text: str, ft: ImageFont.ImageFont, max_width: int) -> list[str]:
    lines: list[str] = []
    current = ""
    for ch in text:
        candidate = current + ch
        if text_size(draw, candidate, ft)[0] <= max_width:
            current = candidate
        else:
            if current:
                lines.append(current)
            current = ch
    if current:
        lines.append(current)
    return lines[:3]


def draw_small(draw: ImageDraw.ImageDraw, text: str) -> None:
    ft = fit_font(draw, text, 1240, 42, min_size=30)
    lines = wrap_lines(draw, text, ft, 1190)
    y = 1030
    for line in lines:
        w, h = text_size(draw, line, ft)
        draw.text(((SIZE - w) / 2, y), line, font=ft, fill="#202020")
        y += h + 12


def draw_badge(draw: ImageDraw.ImageDraw, x: int, y: int, text: str, fill: str) -> None:
    draw.rounded_rectangle((x, y, x + 250, y + 72), radius=25, fill=fill, outline="#ffffff", width=3)
    ft = fit_font(draw, text, 210, 42, min_size=26)
    w, h = text_size(draw, text, ft, 1)
    draw.text((x + (250 - w) / 2, y + (72 - h) / 2 - 4), text, font=ft, fill="#ffffff", stroke_width=1, stroke_fill="#333333")


def render(category: Category, variant: tuple[str, str, str, str, str], out_path: Path) -> None:
    top, hero, sub, support, bottom = variant
    img = Image.new("RGB", (SIZE, SIZE), "#fff100")
    draw = ImageDraw.Draw(img)

    # Strong marketplace frame.
    draw.rounded_rectangle((34, 34, SIZE - 34, SIZE - 34), radius=34, outline="#e51f15", width=20)
    draw.rectangle((54, 118, SIZE - 54, 144), fill="#ffcc00")

    # Red brand header.
    header_box = (182, 38, SIZE - 182, 190)
    draw.rounded_rectangle(header_box, radius=36, fill="#d9130f")
    draw.rounded_rectangle((header_box[0], header_box[1], header_box[2], header_box[1] + 58), radius=28, fill="#ff3428")
    draw.ellipse((82, 56, 170, 144), fill="#e02c1c", outline="#b60e09", width=4)
    draw.text((105, 82), "AI", font=font(38), fill="#fff100", stroke_width=1, stroke_fill="#7a0804")
    draw_center(draw, 58, top, 960, 92, "#ffffff", "#7a0804", 3, shadow=True)

    # Big typographic stack.
    draw_center(draw, 250, hero, 1320, 126, "#ffffff", "#c71912", 8, shadow=True)
    draw_center(draw, 410, sub, 1320, 105, "#ffffff", "#0e4c7f", 7, shadow=False)

    # Main red banner.
    draw_pill(draw, (86, 562, SIZE - 86, 720), support, "#e61612", max_size=90)

    # Two contrast pills, close to the reference image.
    draw_pill(draw, (82, 788, 694, 916), category.fast, "#050505", max_size=82, stroke=None)
    draw_pill(draw, (720, 788, SIZE - 82, 916), category.trust, "#e61612", max_size=82)

    draw_small(draw, category.small)
    draw_pill(draw, (246, 1260, SIZE - 246, 1360), bottom, "#d9130f", max_size=70)

    draw_badge(draw, 102, 220, "新手可问", "#111111")
    draw_badge(draw, SIZE - 352, 220, "远程交付", "#e61612")

    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, quality=95)


def backup_existing(folder: Path) -> None:
    existing = sorted(folder.glob("主图-*.png"))
    if not existing:
        return
    stamp = datetime.now().strftime("%Y%m%d-%H%M%S")
    backup_dir = folder / f"_旧主图备份-{stamp}"
    backup_dir.mkdir(parents=True, exist_ok=True)
    for path in existing:
        shutil.copy2(path, backup_dir / path.name)


def categories() -> Iterable[Category]:
    yield Category(
        "01-AI获客系统",
        "AI获客系统",
        "精准获客系统",
        "自动找客户",
        "多渠道线索采集",
        "精准获客",
        "快速部署",
        "咨询行业方案",
        "适合企业销售、本地服务、招商加盟等获客场景，先看需求再给方案。",
        (
            ("AI获客系统", "精准获客系统", "自动找客户", "线索采集 私域成交", "先沟通再定制"),
            ("AI获客系统", "客户线索采集", "行业客户筛选", "获客渠道 一套打通", "销售团队可用"),
            ("AI获客系统", "找客户不盲扫", "先筛选再跟进", "采集 清洗 导出 跟进", "按行业做方案"),
            ("AI获客系统", "本地商家获客", "老板销售都能用", "装修教育招商都适合", "远程部署培训"),
            ("AI获客系统", "获客工具搭建", "不会用也能问", "系统部署 使用教学", "下单前先咨询"),
        ),
    )
    yield Category(
        "02-AI短剧",
        "AI短剧",
        "短剧脚本分镜",
        "成片方案定制",
        "剧情 爆点 人设 都能做",
        "爆款结构",
        "交付清楚",
        "先聊题材方向",
        "适合短视频账号、带货剧情、品牌故事、口播矩阵等内容制作。",
        (
            ("AI短剧", "短剧脚本分镜", "成片方案定制", "剧情 爆点 人设 都能做", "短剧先咨询"),
            ("AI短剧", "剧情脚本代写", "小白也能拍", "开头冲突 反转结尾", "按题材定制"),
            ("AI短剧", "分镜脚本整理", "拍摄更省心", "场景 台词 镜头 节奏", "交付可修改"),
            ("AI短剧", "口播剧情方案", "账号内容搭建", "带货 IP 品牌 都适合", "先看账号定位"),
            ("AI短剧", "短剧内容策划", "从0到脚本", "选题 人设 卖点 爆点", "咨询后报价"),
        ),
    )
    yield Category(
        "03-AI客服",
        "AI客服",
        "AI客服机器人",
        "自动回复不漏单",
        "店铺 网站 私域 都支持",
        "自动回复",
        "省时省人",
        "先测业务话术",
        "适合售前咨询、常见问题、订单引导、知识库问答等服务场景。",
        (
            ("AI客服", "AI客服机器人", "自动回复不漏单", "店铺 网站 私域 都支持", "客服搭建咨询"),
            ("AI客服", "知识库客服", "问答训练搭建", "常见问题 自动回复", "按业务训练"),
            ("AI客服", "售前客服助手", "客户来了先接待", "咨询 引导 留资 追问", "减少重复回复"),
            ("AI客服", "多场景客服", "网店网站都能接", "商品问答 业务问答", "远程配置交付"),
            ("AI客服", "客服系统定制", "不会也能上手", "话术整理 测试优化", "先沟通需求"),
        ),
    )
    yield Category(
        "04-AI写标书",
        "AI写标书",
        "投标文件代写",
        "技术标商务标",
        "标书框架 内容 排版",
        "标书成稿",
        "资料保密",
        "先看招标文件",
        "适合技术方案、服务方案、响应文件、商务资质整理等投标材料。",
        (
            ("AI写标书", "投标文件代写", "技术标商务标", "标书框架 内容 排版", "投标先咨询"),
            ("AI写标书", "技术标方案", "响应点整理", "目录 评分点 方案", "按文件定制"),
            ("AI写标书", "商务标整理", "资质材料排版", "偏离表 承诺函 目录", "资料清单明确"),
            ("AI写标书", "标书修改润色", "逻辑更清楚", "错漏检查 格式优化", "交付可沟通"),
            ("AI写标书", "投标材料服务", "急件先咨询", "先看要求 再报周期", "下单前沟通"),
        ),
    )
    yield Category(
        "05-AI写报告",
        "AI写报告",
        "报告快速成稿",
        "调研总结汇报",
        "框架 内容 图表 都能做",
        "成稿快速",
        "结构清楚",
        "先发报告要求",
        "适合工作总结、调研报告、项目方案、复盘分析、会议材料等。",
        (
            ("AI写报告", "报告快速成稿", "调研总结汇报", "框架 内容 图表 都能做", "报告先咨询"),
            ("AI写报告", "工作汇报材料", "领导能看懂", "背景 进展 问题 计划", "结构清楚"),
            ("AI写报告", "调研报告撰写", "资料整理成文", "数据 观点 结论 建议", "按行业定制"),
            ("AI写报告", "项目方案报告", "内容更完整", "目标 路径 预算 风险", "可修改润色"),
            ("AI写报告", "报告润色排版", "小白省时间", "降重 改写 美化 成稿", "先看样例"),
        ),
    )
    yield Category(
        "06-AI写简历",
        "AI写简历",
        "简历优化制作",
        "ATS关键词润色",
        "应届 转行 英文 都能改",
        "简历润色",
        "求职加分",
        "先看岗位方向",
        "适合应届生、转行跳槽、英文简历、求职信、面试自我介绍等。",
        (
            ("AI写简历", "简历优化制作", "ATS关键词润色", "应届 转行 英文 都能改", "简历先咨询"),
            ("AI写简历", "求职简历润色", "岗位匹配更清楚", "经历 亮点 关键词", "按岗位修改"),
            ("AI写简历", "英文简历修改", "表达更专业", "英文润色 格式优化", "中英都支持"),
            ("AI写简历", "转行简历包装", "项目经历重写", "能力提炼 亮点强化", "先看目标岗位"),
            ("AI写简历", "简历制作服务", "小白也能投", "排版 内容 求职信", "交付可修改"),
        ),
    )
    yield Category(
        "07-AI制作PPT",
        "AI制作PPT",
        "汇报路演成稿",
        "排版美化定制",
        "内容梳理 设计美化",
        "快速成稿",
        "版式好看",
        "先发资料需求",
        "适合工作汇报、商业计划书、课件培训、路演融资、项目复盘等。",
        (
            ("AI制作PPT", "汇报路演成稿", "排版美化定制", "内容梳理 设计美化", "PPT先咨询"),
            ("AI制作PPT", "工作汇报PPT", "领导汇报更清楚", "目录 逻辑 图表 版式", "快速排版"),
            ("AI制作PPT", "商业路演PPT", "方案更有重点", "痛点 方案 数据 优势", "按场景设计"),
            ("AI制作PPT", "课件培训PPT", "内容清晰好讲", "知识点 案例 练习", "可配讲稿"),
            ("AI制作PPT", "PPT美化修改", "旧稿变精致", "统一风格 图表重做", "先看原稿"),
        ),
    )
    yield Category(
        "08-GEO优化",
        "GEO优化",
        "AI搜索曝光",
        "品牌内容布局",
        "豆包 DeepSeek GPT 都能做",
        "搜索曝光",
        "内容布局",
        "先看品牌词",
        "适合品牌词、产品词、问答内容、百科矩阵、AI搜索结果优化。",
        (
            ("GEO优化", "AI搜索曝光", "品牌内容布局", "豆包 DeepSeek GPT 都能做", "GEO先咨询"),
            ("GEO优化", "品牌问答布局", "让AI更懂你", "品牌词 产品词 问答", "内容矩阵搭建"),
            ("GEO优化", "AI结果优化", "搜索更容易出现", "资料整理 内容发布", "按词制定方案"),
            ("GEO优化", "企业内容建设", "小白也能做", "官网 百科 问答 文章", "长期可维护"),
            ("GEO优化", "GEO诊断服务", "先测再优化", "品牌词检测 优化建议", "咨询后报价"),
        ),
    )
    yield Category(
        "09-OpenClaw小龙虾",
        "OpenClaw",
        "WIN/MAC远程部署",
        "小龙虾安装定制",
        "MAC WIN 都支持",
        "真人在线",
        "安装快速",
        "OpenClaw先咨询",
        "支持本地部署、环境配置、工作流导入、智能体和skills定制开发。",
        (
            ("OpenClaw", "WIN/MAC远程部署", "小龙虾安装定制", "MAC WIN 都支持", "远程部署安装"),
            ("OpenClaw", "OpenClaw安装", "环境配置服务", "依赖 模型 插件 配好", "安装快速"),
            ("OpenClaw", "智能体工作流", "skills定制开发", "教程 配置 调试", "小白可问"),
            ("OpenClaw", "本地部署指导", "电脑远程安装", "Windows Mac 都可", "真人在线协助"),
            ("OpenClaw", "小龙虾定制", "AI员工流程搭建", "功能配置 使用教学", "先沟通需求"),
        ),
    )
    yield Category(
        "10-AI智能体开发",
        "AI智能体",
        "AI员工定制",
        "工作流自动化",
        "扣子 Dify 知识库 都能做",
        "流程自动化",
        "定制开发",
        "先看业务流程",
        "适合客服、销售、运营、报告生成、资料整理等AI员工场景。",
        (
            ("AI智能体", "AI员工定制", "工作流自动化", "扣子 Dify 知识库 都能做", "智能体先咨询"),
            ("AI智能体", "Coze扣子搭建", "业务流程自动跑", "插件 表单 知识库", "按流程定制"),
            ("AI智能体", "Dify工作流", "数据问答生成", "节点 编排 调试 发布", "远程交付"),
            ("AI智能体", "知识库机器人", "资料上传可问答", "文档整理 检索 回复", "适合团队用"),
            ("AI智能体", "AI员工开发", "重复工作交给AI", "客服 销售 运营 报告", "先聊需求"),
        ),
    )
    yield Category(
        "11-AI电商换装",
        "AI电商换装",
        "模特上身图定制",
        "主图详情页出图",
        "服装换模特 背景 都能做",
        "出图快速",
        "电商可用",
        "先看原图要求",
        "适合服装主图、模特上身、背景替换、详情页场景图、电商批量出图。",
        (
            ("AI电商换装", "模特上身图定制", "主图详情页出图", "服装换模特 背景 都能做", "换装先咨询"),
            ("AI电商换装", "服装换模特", "不用重新拍摄", "平铺图 模特图 场景图", "电商主图可用"),
            ("AI电商换装", "商品背景替换", "风格更统一", "白底 场景 模特 姿势", "按店铺调性做"),
            ("AI电商换装", "详情页图片定制", "卖点图更清楚", "上身效果 场景展示", "可批量出图"),
            ("AI电商换装", "ComfyUI工作流", "换装流程定制", "节点 调试 模板 交付", "先看样图"),
        ),
    )


def write_category(category: Category) -> None:
    target = ROOT / category.folder
    if category.folder == "01-AI获客系统":
        target.mkdir(parents=True, exist_ok=True)
    backup_existing(target)
    for idx, variant in enumerate(category.variants, start=1):
        out = target / f"主图-{idx:02d}-爆款黄红风.png"
        render(category, variant, out)

    if category.folder == "01-AI获客系统":
        AI_HUOKE_DIR.mkdir(parents=True, exist_ok=True)
        for idx, variant in enumerate(category.variants, start=1):
            legacy = AI_HUOKE_DIR / f"{idx:02d}-baokuan-yellow-red.png"
            render(category, variant, legacy)


def main() -> None:
    for category in categories():
        write_category(category)
    print(f"done: generated yellow-red main images in {ROOT}")


if __name__ == "__main__":
    main()
