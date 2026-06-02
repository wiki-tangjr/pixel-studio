import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";

const root = "/Users/tangjr/Desktop/淘宝AI商品上架素材";

const products = [
  {
    no: "02",
    name: "AI短剧",
    title: "AI短剧剧本生成短视频剧情脚本分镜台词内容策划服务",
    hero: ["短剧脚本", "一套搞定"],
    pain: "不会写剧情？",
    bar: "人设 / 大纲 / 分镜 / 台词",
    chips: ["剧本大纲", "分镜台词", "内容策划"],
    scenes: ["短视频账号", "带货账号", "本地商家", "知识付费", "个人IP", "剪辑团队"],
    three: [["剧情梳理", "先定题材和卖点"], ["分集大纲", "每集冲突更清楚"], ["台词分镜", "剪辑更好执行"]],
    steps: [["沟通题材", "你想做什么类型"], ["设计人设", "主角、冲突、反转"], ["生成脚本", "大纲、台词、分镜"], ["修改优化", "按风格调整"], ["交付文档", "方便直接拍摄"]],
    packages: [["诊断版", "先判断题材能不能做"], ["基础版", "单条脚本"], ["标准版", "系列短剧方案"], ["定制版", "账号内容长期策划"]],
    notice: "不承诺爆火，只做清晰可执行脚本"
  },
  {
    no: "03",
    name: "AI客服",
    title: "AI客服机器人搭建淘宝店铺企微网站自动回复知识库训练服务",
    hero: ["客服回复", "自动接待"],
    pain: "消息太多回不过来？",
    bar: "自动回复 / 知识库 / 售前售后",
    chips: ["自动接待", "知识库训练", "售后答疑"],
    scenes: ["淘宝店铺", "企业官网", "企微私域", "教育咨询", "本地生活", "售后服务"],
    three: [["常见问题", "自动回答重复咨询"], ["知识库训练", "按你的资料来回复"], ["转人工提醒", "复杂问题再接手"]],
    steps: [["收集资料", "产品、价格、流程"], ["整理问答", "常见问题标准化"], ["搭建客服", "接入对应场景"], ["测试回复", "检查准确度"], ["交付使用", "教你维护更新"]],
    packages: [["诊断版", "先看适不适合自动回复"], ["基础版", "常见问题客服"], ["标准版", "知识库问答"], ["定制版", "多渠道客服流程"]],
    notice: "不代替人工判断，复杂问题建议转人工"
  },
  {
    no: "04",
    name: "AI写标书",
    title: "AI标书辅助撰写投标文件技术方案商务响应排版检查服务",
    hero: ["标书辅助", "省时整理"],
    pain: "投标文件不会写？",
    bar: "技术方案 / 商务响应 / 排版检查",
    chips: ["框架梳理", "内容辅助", "格式检查"],
    scenes: ["工程服务", "软件项目", "物业服务", "设备采购", "运营服务", "企业投标"],
    three: [["目录框架", "先把结构搭起来"], ["响应内容", "按招标要求整理"], ["排版检查", "减少低级格式问题"]],
    steps: [["看招标文件", "确认评分点和要求"], ["梳理目录", "搭建投标框架"], ["辅助撰写", "技术、商务内容"], ["排版检查", "格式、页码、附件"], ["交付修改", "按反馈调整"]],
    packages: [["诊断版", "先看文件和工作量"], ["基础版", "目录框架"], ["标准版", "章节辅助撰写"], ["定制版", "整套标书协助"]],
    notice: "不承诺中标，只做文档辅助和排版检查"
  },
  {
    no: "05",
    name: "AI写报告",
    title: "AI报告辅助撰写行业研究商业计划调研分析图表整理服务",
    hero: ["报告文案", "快速成稿"],
    pain: "报告没思路？",
    bar: "结构 / 内容 / 图表 / 润色",
    chips: ["大纲结构", "内容撰写", "图表整理"],
    scenes: ["行业研究", "商业计划", "工作总结", "调研报告", "项目汇报", "运营复盘"],
    three: [["大纲结构", "先搭清楚框架"], ["内容成稿", "按资料整理表达"], ["图表润色", "让页面更好看"]],
    steps: [["提供主题", "说明用途和风格"], ["整理资料", "提炼重点内容"], ["生成初稿", "结构化成文"], ["修改润色", "语言更像正式报告"], ["交付文件", "按需求给文档"]],
    packages: [["诊断版", "先定报告方向"], ["基础版", "大纲和框架"], ["标准版", "完整报告初稿"], ["定制版", "深度报告和图表"]],
    notice: "不做虚假数据，需提供真实资料"
  },
  {
    no: "06",
    name: "AI写简历",
    title: "AI简历优化求职简历润色英文简历ATS关键词修改制作服务",
    hero: ["简历优化", "突出亮点"],
    pain: "简历看着普通？",
    bar: "经历梳理 / 关键词 / 排版润色",
    chips: ["经历提炼", "岗位匹配", "版式优化"],
    scenes: ["应届求职", "转行求职", "英文简历", "实习申请", "职场跳槽", "面试准备"],
    three: [["经历提炼", "把做过的事讲清楚"], ["关键词优化", "贴近目标岗位"], ["排版润色", "更清爽更专业"]],
    steps: [["提供经历", "岗位、项目、技能"], ["分析岗位", "提取匹配关键词"], ["重写表达", "成果和亮点更明确"], ["优化排版", "版面清晰不花哨"], ["交付修改", "按反馈微调"]],
    packages: [["诊断版", "先看简历问题"], ["基础版", "单页简历润色"], ["标准版", "简历重写优化"], ["定制版", "中英文和面试辅导"]],
    notice: "不承诺录用，只做简历表达优化"
  },
  {
    no: "07",
    name: "AI制作PPT",
    title: "AI制作PPT商务汇报路演课件工作总结项目方案美化服务",
    hero: ["PPT制作", "排版美化"],
    pain: "PPT不好看？",
    bar: "大纲 / 文案 / 排版 / 美化",
    chips: ["内容梳理", "页面排版", "风格美化"],
    scenes: ["工作汇报", "项目方案", "路演融资", "课程课件", "年终总结", "商业计划"],
    three: [["内容梳理", "先把逻辑讲清楚"], ["页面排版", "重点信息更突出"], ["视觉美化", "统一配色和风格"]],
    steps: [["确认主题", "用途、页数、风格"], ["整理资料", "提炼重点和结构"], ["生成大纲", "确定每页讲什么"], ["设计页面", "排版、美化、图表"], ["交付修改", "按意见调整"]],
    packages: [["诊断版", "先看资料和页数"], ["基础版", "PPT美化"], ["标准版", "文案加设计"], ["定制版", "高质量路演汇报"]],
    notice: "复杂PPT按页数和工作量报价"
  },
  {
    no: "08",
    name: "GEO优化",
    title: "GEO优化AI搜索问答品牌曝光DeepSeek豆包ChatGPT内容布局服务",
    hero: ["AI搜索曝光", "内容布局"],
    pain: "AI搜不到你？",
    bar: "品牌词 / 问答内容 / 关键词布局",
    chips: ["品牌诊断", "问答布局", "内容优化"],
    scenes: ["企业品牌", "本地商家", "软件服务", "教育咨询", "电商品牌", "个人IP"],
    three: [["品牌诊断", "先看AI是否能搜到"], ["问答布局", "让内容更容易被理解"], ["内容优化", "围绕关键词做素材"]],
    steps: [["确认品牌", "业务、关键词、竞品"], ["搜索诊断", "看AI问答现状"], ["设计内容", "整理问答和介绍"], ["发布优化", "按渠道布局内容"], ["复盘调整", "看反馈继续优化"]],
    packages: [["诊断版", "先查AI搜索现状"], ["基础版", "关键词和问答"], ["标准版", "内容布局方案"], ["定制版", "长期内容优化"]],
    notice: "不承诺排名，只做内容和问答优化"
  },
  {
    no: "09",
    name: "OpenClaw小龙虾",
    title: "OpenClaw小龙虾本地部署安装教程工作流智能体skills定制开发",
    hero: ["OpenClaw", "远程部署"],
    pain: "小龙虾不会装？",
    bar: "安装 / 模型 / 工作流 / skills",
    chips: ["远程安装", "流程配置", "使用指导"],
    scenes: ["Mac电脑", "Windows电脑", "本地模型", "AI工作流", "自动化办公", "技能定制"],
    three: [["远程安装", "帮你把环境跑起来"], ["模型配置", "按你的电脑情况设置"], ["技能定制", "常用流程做成skills"]],
    steps: [["检查环境", "系统、配置、网络"], ["安装部署", "按步骤远程配置"], ["模型接入", "本地或云端模型"], ["测试运行", "确保功能可用"], ["使用指导", "教你怎么操作"]],
    packages: [["诊断版", "先检查能不能装"], ["基础版", "安装部署"], ["标准版", "部署加教程"], ["定制版", "工作流和skills"]],
    notice: "不同电脑环境不同，请先确认配置"
  },
  {
    no: "10",
    name: "AI智能体开发",
    title: "AI智能体定制开发Coze扣子Dify工作流搭建知识库AI员工",
    hero: ["AI智能体", "定制开发"],
    pain: "想要AI员工？",
    bar: "客服 / 销售 / 运营 / 办公",
    chips: ["工作流", "知识库", "自动化"],
    scenes: ["企业客服", "销售跟进", "运营助理", "办公自动化", "知识库问答", "数据整理"],
    three: [["工作流搭建", "把重复流程交给AI"], ["知识库问答", "按你的资料来回答"], ["AI员工", "客服、销售、运营都可做"]],
    steps: [["沟通场景", "你想让AI干什么"], ["设计流程", "拆解输入和输出"], ["搭建测试", "Coze、Dify等工具"], ["优化提示词", "让回复更稳定"], ["交付培训", "教你使用和维护"]],
    packages: [["诊断版", "先判断适合哪种智能体"], ["基础版", "简单工作流"], ["标准版", "知识库加自动化"], ["定制版", "企业AI员工"]],
    notice: "不夸大效果，只做真实可运行方案"
  },
  {
    no: "11",
    name: "AI电商换装",
    title: "ComfyUI电商换装工作流定制服装模特上身图换背景主图详情页",
    hero: ["电商换装", "主图出片"],
    pain: "商品图不会拍？",
    bar: "模特上身 / 换背景 / 主图详情",
    chips: ["服装换装", "背景替换", "详情图"],
    scenes: ["服装店", "淘宝主图", "小红书种草", "直播上新", "详情页素材", "批量出图"],
    three: [["模特换装", "衣服上身效果更直观"], ["背景替换", "场景更适合销售"], ["批量出图", "多款商品更省时间"]],
    steps: [["提供商品图", "衣服、模特或参考图"], ["确认风格", "通勤、户外、棚拍"], ["生成样图", "先看方向是否对"], ["批量制作", "按款式输出图片"], ["交付修改", "调整细节和比例"]],
    packages: [["诊断版", "先看图片能不能做"], ["基础版", "单张换装"], ["标准版", "多图主图详情"], ["定制版", "工作流搭建"]],
    notice: "图片质量会影响效果，请先发样图确认"
  }
];

const esc = (value) =>
  String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");

const font = "PingFang SC, Microsoft YaHei, sans-serif";

function weight(text) {
  return [...text].reduce((sum, ch) => sum + (/[ -~]/.test(ch) ? 0.58 : 1), 0);
}

function fit(text, maxWidth, base, min = 38) {
  return Math.max(min, Math.min(base, Math.floor(maxWidth / Math.max(1, weight(text)))));
}

function text(x, y, content, size, color = "#111827", anchor = "middle", weightValue = 900) {
  return `<text x="${x}" y="${y}" text-anchor="${anchor}" font-family="${font}" font-size="${size}" font-weight="${weightValue}" fill="${color}">${esc(content)}</text>`;
}

function bars(items, startY = 420) {
  return items
    .map(([title, desc], i) => {
      const y = startY + i * 250;
      const color = i % 2 === 0 ? "#156dff" : "#ff7a00";
      const titleFill = i % 2 === 0 ? "#ffffff" : "#111827";
      return `
        <rect x="110" y="${y}" width="1220" height="170" rx="32" fill="${i % 2 === 0 ? "#eef6ff" : "#fff4e6"}"/>
        <rect x="110" y="${y}" width="330" height="170" rx="32" fill="${color}"/>
        ${text(275, y + 104, title, fit(title, 250, 62), titleFill)}
        ${text(500, y + 78, desc[0], fit(desc[0], 760, 58), "#111827", "start")}
        ${desc[1] ? text(500, y + 132, desc[1], fit(desc[1], 770, 40), "#4b5563", "start", 800) : ""}
      `;
    })
    .join("");
}

function imageMain(p) {
  const heroSize = Math.min(fit(p.hero[1], 1180, 188, 104), 188);
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#020617"/>
  <rect width="1440" height="150" fill="#156dff"/>
  ${text(720, 100, `${p.name} · 1对1服务`, fit(`${p.name} · 1对1服务`, 1180, 66), "#ffffff")}
  <circle cx="1180" cy="330" r="230" fill="#156dff" opacity="0.22"/>
  <circle cx="160" cy="1120" r="310" fill="#ff7a00" opacity="0.22"/>
  ${text(90, 345, p.hero[0], fit(p.hero[0], 900, 118), "#ffffff", "start")}
  ${text(90, 570, p.hero[1], heroSize, "#ffdf00", "start")}
  <rect x="90" y="660" width="1260" height="150" rx="30" fill="#ffffff"/>
  ${text(720, 758, p.bar, fit(p.bar, 1110, 72), "#111827")}
  ${p.chips
    .map((chip, i) => {
      const xs = [90, 532, 975];
      const colors = ["#156dff", "#ff7a00", "#ffffff"];
      const fills = ["#ffffff", "#111827", "#111827"];
      return `<rect x="${xs[i]}" y="900" width="375" height="125" rx="24" fill="${colors[i]}"/>${text(xs[i] + 187, 980, chip, fit(chip, 300, 56), fills[i])}`;
    })
    .join("")}
  <rect x="90" y="1135" width="1260" height="110" rx="28" fill="#e60012"/>
  ${text(720, 1207, p.pain, fit(p.pain, 1110, 58), "#ffffff")}
  <rect y="1310" width="1440" height="130" fill="#ffffff"/>
  ${text(720, 1392, "下单前先咨询客服确认需求", 52, "#e60012")}
</svg>`;
}

function imageThree(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#ffffff"/>
  <rect width="1440" height="185" fill="#e60012"/>
  ${text(720, 120, "系统能帮你做 3 件事", 82, "#ffffff")}
  ${text(720, 305, p.hero[1], fit(p.hero[1], 1180, 92), "#111827")}
  ${p.three
    .map(([title, desc], i) => {
      const y = 405 + i * 305;
      const blue = i % 2 === 0;
      return `<rect x="105" y="${y}" width="1230" height="235" rx="36" fill="${blue ? "#eef6ff" : "#fff4e6"}"/>
      <circle cx="220" cy="${y + 117}" r="58" fill="${blue ? "#156dff" : "#ff7a00"}"/>
      ${text(220, y + 155, String(i + 1), 78, blue ? "#ffffff" : "#111827")}
      ${text(330, y + 95, title, fit(title, 700, 74), "#111827", "start")}
      ${text(330, y + 185, desc, fit(desc, 820, 48), "#4b5563", "start", 800)}`;
    })
    .join("")}
  ${text(720, 1370, "小白也能用，不懂技术也能沟通", 52, "#e60012")}
</svg>`;
}

function imageSteps(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#020617"/>
  ${text(720, 145, "服务流程", 100, "#ffffff")}
  ${text(720, 230, "每一步都确认，避免拍错", 58, "#ffdf00")}
  ${p.steps
    .map(([title, desc], i) => {
      const y = 330 + i * 195;
      const color = i % 2 === 0 ? "#156dff" : "#ff7a00";
      const fill = i % 2 === 0 ? "#ffffff" : "#111827";
      return `<rect x="140" y="${y}" width="1160" height="135" rx="30" fill="#ffffff"/>
      <circle cx="230" cy="${y + 68}" r="46" fill="${color}"/>
      ${text(230, y + 97, String(i + 1), 62, fill)}
      ${text(320, y + 88, title, fit(title, 300, 60), "#111827", "start")}
      ${text(640, y + 88, desc, fit(desc, 570, 44), "#4b5563", "start", 800)}`;
    })
    .join("")}
  ${text(720, 1360, "复杂项目请先联系客服确认工作量", 50, "#ffdf00")}
</svg>`;
}

function imageScenes(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#f3f6fb"/>
  <rect width="1440" height="185" fill="#ff7a00"/>
  ${text(720, 120, "哪些客户适合？", 84, "#111827")}
  ${text(720, 300, "这些场景最容易用上", 72, "#111827")}
  ${p.scenes
    .map((scene, i) => {
      const x = [100, 528, 955][i % 3];
      const y = i < 3 ? 395 : 675;
      return `<rect x="${x}" y="${y}" width="385" height="200" rx="30" fill="#ffffff"/>
      ${text(x + 192, y + 120, scene, fit(scene, 310, 66), "#111827")}
      ${text(x + 192, y + 172, i % 2 === 0 ? "咨询 / 整理 / 跟进" : "需求 / 交付 / 修改", 38, "#e60012")}`;
    })
    .join("")}
  <rect x="100" y="1005" width="1240" height="135" rx="32" fill="#156dff"/>
  ${text(720, 1092, "不同业务，可按流程定制", 62, "#ffffff")}
  <rect x="100" y="1235" width="1240" height="120" rx="30" fill="#111827"/>
  ${text(720, 1312, "先沟通场景，再确认方案", 54, "#ffffff")}
</svg>`;
}

function imagePackages(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#ffffff"/>
  <rect width="1440" height="190" fill="#156dff"/>
  ${text(720, 125, "不知道拍哪个？", 86, "#ffffff")}
  ${text(720, 330, "先问客服", 100, "#e60012")}
  ${text(720, 420, "不同需求，工作量不一样", 58, "#111827")}
  ${bars(p.packages.map(([a, b]) => [a, [b, ""]]), 535)}
  ${text(720, 1402, "先确认需求，再选择规格，避免拍错", 38, "#e60012")}
</svg>`;
}

function detailServices(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#ffffff"/>
  <rect width="1440" height="185" fill="#111827"/>
  ${text(720, 120, "服务内容", 84, "#ffffff")}
  ${text(720, 300, p.name, fit(p.name, 1000, 86), "#e60012")}
  ${bars(p.three.map(([a, b]) => [a, [b, ""]]), 450)}
  <rect x="110" y="1245" width="1220" height="105" rx="28" fill="#156dff"/>
  ${text(720, 1315, "按你的实际需求来做，不套模板", 50, "#ffffff")}
</svg>`;
}

function detailNeeds(p) {
  const needs = ["业务场景", "现有资料", "目标效果", "交付时间"];
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#f3f6fb"/>
  <rect width="1440" height="185" fill="#ff7a00"/>
  ${text(720, 120, "下单前准备什么？", 80, "#111827")}
  ${needs
    .map((n, i) => {
      const y = 310 + i * 240;
      return `<rect x="130" y="${y}" width="1180" height="155" rx="34" fill="#ffffff"/>
      <circle cx="230" cy="${y + 78}" r="52" fill="${i % 2 === 0 ? "#156dff" : "#ff7a00"}"/>
      ${text(230, y + 112, String(i + 1), 70, i % 2 === 0 ? "#ffffff" : "#111827")}
      ${text(330, y + 98, n, 66, "#111827", "start")}
      ${text(690, y + 98, ["你要解决什么问题", "文字、图片、文档都可以", "想做成什么样", "急单需先确认"][i], 46, "#4b5563", "start", 800)}`;
    })
    .join("")}
  ${text(720, 1370, "资料越清楚，交付越准确", 52, "#e60012")}
</svg>`;
}

function detailProcess(p) {
  return imageSteps({ ...p, steps: p.steps });
}

function detailPackages(p) {
  return imagePackages(p);
}

function detailNotice(p) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="1440" viewBox="0 0 1440 1440">
  <rect width="1440" height="1440" fill="#020617"/>
  <rect width="1440" height="185" fill="#e60012"/>
  ${text(720, 120, "服务说明", 86, "#ffffff")}
  ${text(720, 330, "先沟通，再下单", 100, "#ffdf00")}
  <rect x="120" y="470" width="1200" height="170" rx="34" fill="#ffffff"/>
  ${text(720, 575, "复杂需求需要先确认工作量", 60, "#111827")}
  <rect x="120" y="720" width="1200" height="170" rx="34" fill="#ffffff"/>
  ${text(720, 825, "支持按反馈修改，范围提前确认", 60, "#111827")}
  <rect x="120" y="970" width="1200" height="170" rx="34" fill="#ffffff"/>
  ${text(720, 1075, p.notice, fit(p.notice, 1040, 58), "#111827")}
  <rect x="120" y="1245" width="1200" height="105" rx="28" fill="#156dff"/>
  ${text(720, 1315, "所有服务以实际沟通确认为准", 50, "#ffffff")}
</svg>`;
}

const imageSets = [
  ["主图-01-核心卖点", imageMain],
  ["主图-02-三件事", imageThree],
  ["主图-03-流程", imageSteps],
  ["主图-04-适合客户", imageScenes],
  ["主图-05-套餐咨询", imagePackages],
  ["详情-01-服务内容", detailServices],
  ["详情-02-准备资料", detailNeeds],
  ["详情-03-交付流程", detailProcess],
  ["详情-04-套餐说明", detailPackages],
  ["详情-05-服务说明", detailNotice]
];

await mkdir(root, { recursive: true });

let summary = "# 淘宝AI商品上架素材\n\n";
for (const p of products) {
  const dir = join(root, `${p.no}-${p.name}`);
  await mkdir(dir, { recursive: true });
  summary += `## ${p.no}-${p.name}\n\n标题：${p.title}\n\n`;
  for (const [name, builder] of imageSets) {
    await writeFile(join(dir, `${name}.svg`), builder(p), "utf8");
  }
}

await writeFile(join(root, "商品标题汇总.md"), summary, "utf8");
console.log(root);
