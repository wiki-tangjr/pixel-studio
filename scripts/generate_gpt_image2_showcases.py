#!/usr/bin/env python3
"""Generate real GPT-image-2 showcase assets for the landing gallery.

The prompt system is intentionally original. It borrows only high-level
commercial prompt patterns from public galleries: clear subject, platform use,
composition, lighting/material controls, and strict negative constraints.
"""

from __future__ import annotations

import argparse
from concurrent.futures import ThreadPoolExecutor, as_completed
import json
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
DEFAULT_VERSION = "gpt-image2-v2"
OUTPUT_ROOT = ROOT / "web" / "public" / "generated-showcases"
SKILL_SCRIPT = (
    Path.home()
    / ".codex"
    / "skills"
    / "gpt-imagegen"
    / "scripts"
    / "generate_image.py"
)


@dataclass(frozen=True)
class Orientation:
    key: str
    size: str
    frame: str


@dataclass(frozen=True)
class Scene:
    code: str
    name: str
    focuses: tuple[str, ...]
    prompt: str


ORIENTATIONS = (
    Orientation(
        key="portrait",
        size="1024x1536",
        frame="2:3 竖版，主体占画面 55%-70%，适合手机端首屏、海报、种草图和信息流投放",
    ),
    Orientation(
        key="square",
        size="1024x1024",
        frame="1:1 方图，中心稳定构图，四周留出安全边距，适合淘宝、京东、小红书和头像式缩略图",
    ),
    Orientation(
        key="landscape",
        size="1536x1024",
        frame="3:2 横版，主体和场景形成左右层次，适合详情页横幅、活动封面和案例展示",
    ),
)


SCENES = (
    Scene(
        code="ecommerce",
        name="电商品牌",
        focuses=(
            "淘宝女装主图",
            "京东家电场景",
            "闲鱼二手封面",
            "直播带货货架",
            "天猫美妆首图",
            "小红书种草封面",
            "1688 工厂产品图",
            "抖音短视频封面",
            "拼多多百货主图",
            "淘宝母婴用品图",
            "京东数码配件图",
            "生鲜食品场景图",
        ),
        prompt=(
            "生成一张面向中国电商卖家的高转化商业案例图。画面要服务淘宝、天猫、京东、闲鱼或抖音直播等本土平台，"
            "主体清楚、商品质感可信、构图有点击欲，适合做首图、详情页首屏或直播间封面。"
        ),
    ),
    Scene(
        code="fashion_beauty",
        name="服饰美妆",
        focuses=(
            "中国模特上新大片",
            "小红书美妆种草图",
            "鞋包配饰商业海报",
            "饰品细节近景",
            "国风服饰大片",
            "通勤女装 Lookbook",
            "男装商务穿搭",
            "运动户外服饰",
            "香氛身体护理",
            "珠宝腕表静物",
            "母婴亲子服饰",
            "国货美妆柜台",
        ),
        prompt=(
            "生成一张面向中国服装、鞋包、美妆品牌的轻奢商业视觉。人物必须是中国面孔，妆造自然耐看，"
            "重点表现面料垂感、皮革纹理、护肤品通透感、饰品反光和品牌上新氛围。"
        ),
    ),
    Scene(
        code="photo_studio",
        name="影楼修图",
        focuses=(
            "职业证件照样片",
            "婚纱摄影样片",
            "亲子全家福样片",
            "旧照修复概念展示",
            "新中式婚礼样片",
            "室内写真样片",
            "户外写真样片",
            "商务形象照",
            "毕业季写真",
            "宝宝周岁照",
            "国潮古风写真",
            "形象照精修概念",
        ),
        prompt=(
            "生成一张面向中国照相馆、影楼和修图机构的样片。人物必须是中国人，肤色自然、五官真实，"
            "精修要干净但不过度磨皮，成片要让客户觉得可信、温暖、专业。"
        ),
    ),
    Scene(
        code="interior_design",
        name="家装软装",
        focuses=(
            "现代轻奢客厅",
            "奶油风卧室",
            "亲子儿童房",
            "阳台茶角改造",
            "新中式茶室",
            "开放式厨房",
            "小户型玄关",
            "老房翻新概念",
            "民宿软装方案",
            "全屋定制收纳",
            "书房办公角",
            "餐厅灯光方案",
        ),
        prompt=(
            "生成一张面向中国装修公司、室内设计师和软装团队的空间效果图。空间尺度要符合中国住宅，"
            "家具比例真实可落地，强调奶油风、新中式、现代轻奢、原木质感、收纳与灯光层次。"
        ),
    ),
    Scene(
        code="graphic_design",
        name="广告营销",
        focuses=(
            "国货包装样机",
            "品牌活动主视觉",
            "餐饮茶饮海报底图",
            "品牌 IP 角色设定",
            "电商大促 KV",
            "新品发布会视觉",
            "教育课程海报底图",
            "医美轻奢广告底图",
            "文旅城市海报",
            "咖啡烘焙品牌视觉",
            "会员日活动背景",
            "企业服务品牌图",
        ),
        prompt=(
            "生成一张面向中国广告公司、品牌营销团队和设计工作室的商业提案视觉。画面要有清晰视觉中心，"
            "适合后期叠加中文标题或卖点，可用于包装样机、活动 KV、餐饮茶饮宣传或品牌 IP 延展。"
        ),
    ),
    Scene(
        code="property_hotel",
        name="房旅空间",
        focuses=(
            "房源客厅封面",
            "精品民宿卧室",
            "酒店大堂营销图",
            "商业招商空间",
            "城市公寓样板间",
            "亲子民宿空间",
            "度假酒店泳池",
            "餐厅包间空间",
            "写字楼办公区",
            "商铺门店内景",
            "温泉民宿休息区",
            "房车露营营地",
        ),
        prompt=(
            "生成一张面向中国房产、民宿、酒店和商业招商团队的营销封面图。空间要真实可信，"
            "突出采光、床品、软装、动线、城市窗景和入住体验，适合房源平台、OTA 和小红书封面。"
        ),
    ),
)


PROMPT_METHOD = (
    "提示词结构参考公开案例的写法，但内容必须原创：先定义商业用途，再明确主体和平台场景，"
    "接着指定构图、光线、材质、色彩、镜头质感，最后加入负面约束。"
)


def expected_outputs(output_dir: Path, scene: Scene, orientation: Orientation) -> list[Path]:
    return [
        output_dir / f"{scene.code}-{orientation.key}-{index}.png"
        for index in range(1, len(scene.focuses) + 1)
    ]


def build_prompt(scene: Scene, orientation: Orientation, focus: str) -> str:
    return (
        f"{PROMPT_METHOD}"
        f"行业：{scene.name}。细分场景：{focus}。{scene.prompt}"
        f"构图比例：{orientation.frame}。"
        "视觉风格：真实高级商业摄影或高端写实渲染，柔和自然光，浅景深，主体清晰，背景有层次但不抢主体；"
        "色彩以米白、奶油、暖金、木色、石材灰和深海军蓝为主，符合中国大陆用户对轻奢、高级、干净的审美；"
        "材质要有真实细节，皮肤、布料、玻璃、金属、木饰面、石材、纸张或包装都要可信；"
        "画面要像能直接放进商业案例广场的成片。"
        "严格限制：不要任何文字，不要水印，不要商标，不要品牌 logo，不要国外人物，不要欧美街拍审美，"
        "不要畸形手指，不要错误五官，不要廉价滤镜，不要低清噪点，不要 AI 感过强。"
    )


def generate_one(output_dir: Path, scene: Scene, orientation: Orientation, index: int, force: bool) -> Path:
    output_dir.mkdir(parents=True, exist_ok=True)
    output = output_dir / f"{scene.code}-{orientation.key}-{index}.png"
    if output.exists() and not force:
        print(f"skip {scene.code}/{orientation.key}/{index}: already generated", flush=True)
        return output

    focus = scene.focuses[(index - 1) % len(scene.focuses)]
    cmd = [
        sys.executable,
        str(SKILL_SCRIPT),
        "--prompt",
        build_prompt(scene, orientation, focus),
        "--size",
        orientation.size,
        "--count",
        "1",
        "--quality",
        "high",
        "--retries",
        "2",
        "--retry-delay",
        "8",
        "--output",
        str(output),
    ]
    print(f"generate {scene.code}/{orientation.key}/{index} -> {orientation.size}", flush=True)
    subprocess.run(cmd, cwd=str(ROOT), check=True)
    return output


def run_job(output_dir: Path, scene: Scene, orientation: Orientation, force: bool, max_workers: int) -> dict:
    outputs = expected_outputs(output_dir, scene, orientation)
    if not force and all(path.exists() for path in outputs):
        print(f"skip {scene.code}/{orientation.key}: already generated", flush=True)
        return {
            "scene": scene.code,
            "orientation": orientation.key,
            "status": "skipped",
            "outputs": [str(path.relative_to(ROOT / "web" / "public")) for path in outputs],
        }

    with ThreadPoolExecutor(max_workers=max_workers) as executor:
        futures = [
            executor.submit(generate_one, output_dir, scene, orientation, index, force)
            for index in range(1, len(scene.focuses) + 1)
        ]
        for future in as_completed(futures):
            future.result()

    return {
        "scene": scene.code,
        "orientation": orientation.key,
        "status": "generated",
        "outputs": [str(path.relative_to(ROOT / "web" / "public")) for path in outputs],
    }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--force", action="store_true", help="Regenerate existing images.")
    parser.add_argument("--limit", type=int, default=0, help="Generate only the first N jobs.")
    parser.add_argument("--workers", type=int, default=2, help="Concurrent image requests per scene/orientation.")
    parser.add_argument("--version", default=DEFAULT_VERSION, help="Output folder under web/public/generated-showcases.")
    parser.add_argument("--scene", action="append", help="Generate only selected scene code. Can be repeated.")
    args = parser.parse_args()
    output_dir = OUTPUT_ROOT / args.version
    max_workers = max(1, min(args.workers, 4))

    jobs = [(scene, orientation) for scene in SCENES for orientation in ORIENTATIONS]
    if args.scene:
        selected = set(args.scene)
        jobs = [(scene, orientation) for scene, orientation in jobs if scene.code in selected]
    if args.limit > 0:
        jobs = jobs[: args.limit]

    manifest = []
    for scene, orientation in jobs:
        manifest.append(run_job(output_dir, scene, orientation, force=args.force, max_workers=max_workers))

    output_dir.mkdir(parents=True, exist_ok=True)
    (output_dir / "manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(f"manifest written: {output_dir / 'manifest.json'}", flush=True)


if __name__ == "__main__":
    main()
