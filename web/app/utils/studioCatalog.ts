export type StudioTaskType =
  | 'image_generate'
  | 'image_to_image'
  | 'image_edit'
  | 'image_upscale'
  | 'inpaint'
  | 'background_replace'
  | 'video_generate'

export type StudioSample = {
  title: string
  image: string
  prompt: string
  category?: string
  summary?: string
  orientation?: 'landscape' | 'portrait' | 'square'
  resolution?: string
  ratio?: string
  mode?: string
  quality?: string
  useCase?: string
}

export type StudioScene = {
  code: string
  label: string
  short: string
  badge: string
  description: string
  heroImage: string
  prompt: string
  services: string[]
  samples: StudioSample[]
}

export const studioTaskModes: Array<{ value: StudioTaskType; label: string; description: string; requiresAsset: boolean }> = [
  { value: 'image_generate', label: '文生图', description: '直接输入需求生成商业视觉图。', requiresAsset: false },
  { value: 'image_to_image', label: '图生图', description: '上传参考图后延展风格或重构画面。', requiresAsset: true },
  { value: 'image_edit', label: '图像修复', description: '旧照修复、瑕疵清理、人物精修。', requiresAsset: true },
  { value: 'image_upscale', label: '高清放大', description: '把低清素材放大到更适合交付的规格。', requiresAsset: true },
  { value: 'inpaint', label: '局部重绘', description: '替换局部元素、修补背景和细节。', requiresAsset: true },
  { value: 'background_replace', label: '换背景', description: '商品、人像、空间图快速替换场景。', requiresAsset: true },
  { value: 'video_generate', label: '视频预留', description: '预留后续图片转视频和文生视频入口。', requiresAsset: false }
]

export const studioScenes: StudioScene[] = [
  {
    code: 'ecommerce',
    label: '电商 / 品牌零售',
    short: '电商',
    badge: 'TAOBAO / JD / Xianyu',
    description: '面向淘宝、天猫、京东、闲鱼、抖音小店和直播间，生成商品主图、详情图、卖点图、场景图和活动 KV。',
    heroImage: '/generated-showcases/thumb/china-ecommerce-product-hero.jpg',
    prompt: '中国电商高转化商品主图，干净高级棚拍，柔和阴影，淘宝天猫详情页风格，突出商品材质和卖点，真实商业摄影质感。',
    services: ['商品主图', '详情页卖点图', '闲鱼二手封面', '京东家电图', '直播间背景'],
    samples: [
      {
        title: '淘宝服饰主图',
        image: '/generated-showcases/thumb/china-ecommerce-taobao-fashion-hero.jpg',
        prompt: '中国年轻女性服饰淘宝主图，浅米色影棚，柔光，真实面料细节，适合首页点击。'
      },
      {
        title: '京东家电主图',
        image: '/generated-showcases/thumb/china-ecommerce-jd-appliance-hero.jpg',
        prompt: '中国家庭厨房小家电京东主图，现代厨房场景，干净高端，卖点留白。'
      },
      {
        title: '闲鱼二手封面',
        image: '/generated-showcases/thumb/china-ecommerce-xianyu-secondhand-hero.jpg',
        prompt: '闲鱼二手数码商品封面，桌面自然光，真实使用痕迹，可信赖交易氛围。'
      },
      {
        title: '直播电商背景',
        image: '/generated-showcases/thumb/china-ecommerce-livestream-hero.jpg',
        prompt: '中国直播间货架背景，暖光、整齐陈列、促销氛围，高级不杂乱。'
      },
      {
        title: '品牌零售产品图',
        image: '/generated-showcases/thumb/china-brand-skincare-kv-hero.jpg',
        prompt: '国货美妆品牌产品 KV，米金色背景，柔光反射，适合小红书和天猫首屏。'
      }
    ]
  },
  {
    code: 'fashion_beauty',
    label: '服装鞋包美妆',
    short: '服装美妆',
    badge: 'FASHION / BEAUTY',
    description: '为服装、鞋包、美妆、饰品和品牌零售团队生成中国模特图、上新大片、穿搭图、种草图和季节主题主视觉。',
    heroImage: '/generated-showcases/thumb/china-fashion-model-campaign-hero.jpg',
    prompt: '中国模特高级时装大片，国货品牌审美，米金色柔光，真实皮肤质感，适合小红书、天猫和品牌官网。',
    services: ['AI 模特图', '穿搭场景', '美妆大片', '鞋包海报', '季节主题'],
    samples: [
      {
        title: '服装鞋包大片',
        image: '/generated-showcases/thumb/china-fashion-model-campaign-hero.jpg',
        prompt: '中国女模特服装鞋包大片，轻奢色调，棚拍柔光，适合品牌上新。'
      },
      {
        title: '小红书美妆图',
        image: '/generated-showcases/thumb/china-fashion-xiaohongshu-beauty-hero.jpg',
        prompt: '中国美妆小红书种草图，干净桌面、柔和自然光，产品与妆容质感突出。'
      },
      {
        title: '成套穿搭陈列',
        image: '/generated-showcases/thumb/china-fashion-retail-hero.jpg',
        prompt: '中国城市女性成套穿搭，通勤轻奢风，适合淘宝详情页和社媒投放。'
      },
      {
        title: '季节主题主视觉',
        image: '/generated-showcases/thumb/china-fashion-seasonal-kv-hero.jpg',
        prompt: '国货服装品牌春夏上新主视觉，浅色布景，花材、包袋、服饰自然组合。'
      },
      {
        title: '美妆产品视觉',
        image: '/generated-showcases/thumb/china-fashion-beauty-hero.jpg',
        prompt: '中国美妆品牌高端产品海报，米色背景，真实瓶身反光，精致构图。'
      }
    ]
  },
  {
    code: 'photo_studio',
    label: '摄影影楼 / 修图机构',
    short: '影楼',
    badge: 'STUDIO / RETOUCH',
    description: '服务证件照、婚纱摄影、亲子写真、室内外写真、旧照修复和精修机构，让客户先看到可成交的样片。',
    heroImage: '/generated-showcases/thumb/china-studio-wedding-hero.jpg',
    prompt: '中国影楼高级样片，真实中国人物，柔光、干净背景、细腻皮肤质感，适合婚纱摄影和写真客资转化。',
    services: ['中式证件照', '婚纱样片', '室内写真', '室外写真', '旧照修复'],
    samples: [
      {
        title: '婚纱摄影样片',
        image: '/generated-showcases/thumb/china-studio-wedding-hero.jpg',
        prompt: '中国新娘婚纱影楼样片，香槟色场景，柔光，真实婚纱细节。'
      },
      {
        title: '中式证件照',
        image: '/generated-showcases/thumb/china-studio-id-hero.jpg',
        prompt: '中国年轻人证件照，蓝灰背景，干净面部光，专业照相馆质感。'
      },
      {
        title: '室内写真',
        image: '/generated-showcases/thumb/china-studio-indoor-portrait-hero.jpg',
        prompt: '中国女性室内写真，奶油色空间，自然窗光，轻奢肖像风。'
      },
      {
        title: '室外写真',
        image: '/generated-showcases/thumb/china-studio-outdoor-portrait-hero.jpg',
        prompt: '中国城市室外写真，公园与城市背景，柔和逆光，真实商业摄影。'
      },
      {
        title: '旧照修复',
        image: '/generated-showcases/thumb/china-studio-old-photo-restoration-hero.jpg',
        prompt: '中国家庭旧照片修复对比，保留年代感，清晰五官和自然色彩。'
      }
    ]
  },
  {
    code: 'interior_design',
    label: '装修 / 室内设计 / 软装',
    short: '空间',
    badge: 'INTERIOR / SOFT DECOR',
    description: '面向中国住宅、样板间、软装公司和设计师，快速生成客厅、厨房、茶室、儿童房和整屋氛围图。',
    heroImage: '/generated-showcases/thumb/china-interior-living-room-hero.jpg',
    prompt: '中国住宅室内设计效果图，现代轻奢，新中式细节，真实自然光，适合装修公司方案沟通。',
    services: ['客厅效果图', '软装方案', '新中式空间', '厨房效果图', '家庭房'],
    samples: [
      {
        title: '客厅效果图',
        image: '/generated-showcases/thumb/china-interior-living-room-hero.jpg',
        prompt: '中国城市住宅客厅，现代轻奢，石材、木饰面、暖光，真实空间层次。'
      },
      {
        title: '软装方案',
        image: '/generated-showcases/thumb/china-interior-soft-decor-hero.jpg',
        prompt: '中国家庭软装搭配，米色沙发、胡桃木、装饰画和绿植，高级温暖。'
      },
      {
        title: '新中式茶室',
        image: '/generated-showcases/thumb/china-interior-tea-room-hero.jpg',
        prompt: '中国新中式茶室，木格栅、茶桌、留白山水，安静高端。'
      },
      {
        title: '厨房空间',
        image: '/generated-showcases/thumb/china-interior-kitchen-hero.jpg',
        prompt: '中国家庭开放式厨房，浅色橱柜，真实家电，干净明亮。'
      },
      {
        title: '家庭房氛围',
        image: '/generated-showcases/thumb/china-interior-family-room-hero.jpg',
        prompt: '中国三口之家家庭房，温暖灯光，儿童活动区，真实居住感。'
      }
    ]
  },
  {
    code: 'graphic_design',
    label: '广告设计 / 品牌营销',
    short: '品牌',
    badge: 'BRAND / CAMPAIGN',
    description: '为广告设计、品牌营销、包装、电商大促、餐饮茶饮和品牌 IP 生成可提案的主视觉、海报和样机。',
    heroImage: '/generated-showcases/thumb/china-brand-skincare-kv-hero.jpg',
    prompt: '中国品牌营销主视觉，轻奢米金色调，适合国货品牌、电商活动、包装样机和线下物料。',
    services: ['品牌海报', '包装样机', '大促 KV', '餐饮茶饮图', '品牌 IP'],
    samples: [
      {
        title: '国货美妆 KV',
        image: '/generated-showcases/thumb/china-brand-skincare-kv-hero.jpg',
        prompt: '国货美妆品牌 KV，东方植物元素，米金背景，适合新品发布。'
      },
      {
        title: '包装样机',
        image: '/generated-showcases/thumb/china-brand-packaging-mockup-hero.jpg',
        prompt: '中国品牌包装样机，纸张肌理、礼盒、手提袋，简洁高级。'
      },
      {
        title: '美妆种草',
        image: '/generated-showcases/thumb/china-fashion-xiaohongshu-beauty-hero.jpg',
        prompt: '小红书风格美妆种草大片，金色丝绸质感，护肤彩妆产品与模特特写。'
      },
      {
        title: '茶饮餐饮视觉',
        image: '/generated-showcases/thumb/china-brand-tea-drink-hero.jpg',
        prompt: '中国新茶饮品牌海报，奶茶杯、竹影、茶叶元素，清爽高级。'
      },
      {
        title: '品牌 IP 角色',
        image: '/generated-showcases/thumb/china-brand-ip-character-hero.jpg',
        prompt: '中国品牌 IP 角色设定，可爱但高级，适合品牌活动和包装延展。'
      }
    ]
  },
  {
    code: 'property_hotel',
    label: '房产 / 民宿 / 酒店营销',
    short: '房旅',
    badge: 'PROPERTY / HOTEL',
    description: '服务房产中介、民宿主、酒店营销和招商团队，生成房源封面、酒店大堂、民宿空间、卧室和商业空间氛围图。',
    heroImage: '/generated-showcases/thumb/china-property-hotel-lobby-hero.jpg',
    prompt: '中国房产酒店营销图，真实空间摄影质感，干净高级，适合房源封面、民宿推广和酒店官网。',
    services: ['房源封面', '精品民宿', '酒店大堂', '卧室展示', '商业空间'],
    samples: [
      {
        title: '酒店大堂',
        image: '/generated-showcases/thumb/china-property-hotel-lobby-hero.jpg',
        prompt: '中国精品酒店大堂，石材、木饰面、暖光，适合酒店官网封面。'
      },
      {
        title: '民宿空间',
        image: '/generated-showcases/thumb/china-property-homestay-hero.jpg',
        prompt: '中国城市精品民宿，温暖自然光，干净床品，适合小红书和携程封面。'
      },
      {
        title: '房源封面',
        image: '/generated-showcases/thumb/china-property-apartment-listing-hero.jpg',
        prompt: '中国高端公寓房源封面，客厅宽敞明亮，真实房产摄影。'
      },
      {
        title: '卧室展示',
        image: '/generated-showcases/thumb/china-property-bedroom-cover-hero.jpg',
        prompt: '中国民宿卧室封面，奶油色床品，柔和窗光，舒适高级。'
      },
      {
        title: '商业空间',
        image: '/generated-showcases/thumb/china-property-commercial-space-hero.jpg',
        prompt: '中国商业招商空间，现代办公与店铺氛围，干净明亮，有成交感。'
      }
    ]
  }
]

export const studioSceneOptions = studioScenes.map((scene) => ({
  code: scene.code,
  label: scene.label,
  prompt: scene.prompt
}))

export function getStudioScene(code?: string) {
  return studioScenes.find((scene) => scene.code === code) || studioScenes[0]
}

export function studioSceneLabel(code?: string) {
  return getStudioScene(code).label
}

export function studioTaskLabel(value?: string) {
  // 后端可能产生 studioTaskModes 未覆盖的任务类型（如 ecommerce_image），补充中文回退，避免界面露出原始枚举
  const fallbackLabels: Record<string, string> = {
    image_generate: '文生图',
    text_to_image: '文生图',
    image_to_image: '图生图',
    ecommerce_image: '电商商品图',
    image_edit: '图像修复',
    inpaint: '局部重绘',
    image_upscale: '高清放大',
    background_replace: '背景移除',
    video_generate: '视频生成'
  }
  return (
    studioTaskModes.find((mode) => mode.value === value)?.label ||
    (value ? fallbackLabels[value] : '') ||
    value ||
    '-'
  )
}

export function studioTaskRequiresAsset(value?: string) {
  return studioTaskModes.find((mode) => mode.value === value)?.requiresAsset ?? false
}
