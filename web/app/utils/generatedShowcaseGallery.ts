import type { StudioSample } from './studioCatalog'

type GalleryOrientation = 'landscape' | 'portrait' | 'square'

type ShowcaseFocus = {
  category: string
  title: string
  summary: string
  prompt: string
  useCase: string
}

type ShowcaseScene = {
  sceneName: string
  focuses: ShowcaseFocus[]
}

const generatedShowcaseVersion = 'gpt-image2-v2'
const galleryOrientations: GalleryOrientation[] = ['portrait', 'square', 'landscape']

const orientationMeta: Record<
  GalleryOrientation,
  { resolution: string; ratio: string; label: string; useLabel: string; guide: string }
> = {
  portrait: {
    resolution: '1024×1536',
    ratio: '2:3 竖图',
    label: '竖版主视觉',
    useLabel: '手机端首屏、海报和信息流投放',
    guide: '竖版主视觉构图，主体占画面 55%-70%，上下保留自然呼吸感'
  },
  square: {
    resolution: '1024×1024',
    ratio: '1:1 方图',
    label: '方图首图',
    useLabel: '淘宝、京东、小红书和缩略图预览',
    guide: '方图中心构图，主体稳定居中，四周留出安全边距'
  },
  landscape: {
    resolution: '1536×1024',
    ratio: '3:2 横图',
    label: '横版封面',
    useLabel: '详情页横幅、活动封面和案例展示',
    guide: '横版商业摄影构图，主体和场景形成左右层次'
  }
}

const showcaseScenes: Record<string, ShowcaseScene> = {
  ecommerce: {
    sceneName: '电商品牌',
    focuses: [
      {
        category: '淘宝主图',
        title: '淘宝女装主图',
        summary: '真人试穿、面料质感和首图点击率导向。',
        prompt:
          '中国淘宝女装商品主图，中国年轻女性模特，米白影棚，柔和侧光，真实服装面料纹理，主体清晰，适合淘宝天猫服饰上新首图',
        useCase: '淘宝服饰主图'
      },
      {
        category: '京东家电',
        title: '京东家电场景',
        summary: '家电主图更像真实中国家庭使用场景。',
        prompt:
          '中国京东家电商品场景图，现代中国家庭厨房或客厅，小家电主体清楚，台面干净，暖色自然光，适合京东详情页首屏',
        useCase: '京东家电图'
      },
      {
        category: '闲鱼封面',
        title: '闲鱼二手封面',
        summary: '让二手商品看起来更可信、更干净。',
        prompt:
          '中国闲鱼二手商品封面，真实生活桌面自然光，商品保存良好但有轻微使用痕迹，画面干净可信，适合二手交易平台',
        useCase: '闲鱼二手封面'
      },
      {
        category: '直播背景',
        title: '直播带货货架',
        summary: '适合直播间、短视频和货架陈列封面。',
        prompt:
          '中国直播电商背景图，整齐商品货架，暖色直播间灯光，商品有层次但不杂乱，适合抖音直播、淘宝直播和视频封面',
        useCase: '直播间背景'
      },
      {
        category: '天猫美妆',
        title: '天猫美妆首图',
        summary: '让护肤和彩妆首图更有品牌质感。',
        prompt:
          '中国天猫美妆商品首图，护肤瓶罐和彩妆套装，米白石材台面，柔和高光，包装干净高级，适合天猫旗舰店上新',
        useCase: '天猫美妆首图'
      },
      {
        category: '种草封面',
        title: '小红书种草封面',
        summary: '适合生活方式内容和商品种草封面。',
        prompt:
          '中国小红书商品种草封面，年轻女性生活方式场景，商品自然露出，柔和窗光，干净桌面，适合笔记首图和品牌种草',
        useCase: '小红书种草封面'
      },
      {
        category: '工厂产品',
        title: '1688 工厂产品图',
        summary: '面向批发采购，突出品质和供货可信度。',
        prompt:
          '中国 1688 工厂产品图，商品批量陈列，背景为干净生产车间或质检台，材质清楚，供货稳定可信，适合源头厂家展示',
        useCase: '1688 工厂产品'
      },
      {
        category: '短视频封面',
        title: '抖音短视频封面',
        summary: '适合短视频、电商内容和直播预热视频。',
        prompt:
          '中国抖音短视频商品封面，竖屏电商内容感，人物和商品有互动，明亮直播灯光，画面有停留欲，适合短视频首帧',
        useCase: '抖音短视频封面'
      },
      {
        category: '拼多多百货',
        title: '拼多多百货主图',
        summary: '日用百货首图，强调实用、清楚和亲民。',
        prompt:
          '中国拼多多日用百货主图，家居小物整齐陈列，浅色背景，真实尺度，干净明亮，适合家庭用户快速理解商品用途',
        useCase: '拼多多百货主图'
      },
      {
        category: '母婴用品',
        title: '淘宝母婴用品图',
        summary: '温暖安全，适合母婴品类首图和详情页。',
        prompt:
          '中国淘宝母婴用品商业图，婴儿用品、柔软布料和安全圆角道具，奶油色调，温暖自然光，适合母婴店铺首图',
        useCase: '淘宝母婴用品'
      },
      {
        category: '数码配件',
        title: '京东数码配件图',
        summary: '突出配件质感、科技感和使用场景。',
        prompt:
          '中国京东数码配件商品图，耳机、充电器、手机壳或桌面配件，现代办公桌场景，冷暖平衡光，科技但不冰冷',
        useCase: '京东数码配件'
      },
      {
        category: '生鲜食品',
        title: '生鲜食品场景图',
        summary: '适合社区团购、生鲜电商和餐饮配送。',
        prompt:
          '中国生鲜食品电商场景图，新鲜水果、蔬菜或熟食礼盒，干净厨房台面，自然光，食材水润真实，适合生鲜平台首图',
        useCase: '生鲜食品场景'
      }
    ]
  },
  fashion_beauty: {
    sceneName: '服饰美妆',
    focuses: [
      {
        category: 'AI 模特图',
        title: '中国模特上新大片',
        summary: '中国面孔、品牌大片和上新视觉。',
        prompt:
          '中国服饰品牌上新大片，中国女模特，轻奢米金色调，高级影棚布景，自然妆容，真实服装材质，适合国货服饰品牌投放',
        useCase: 'AI 模特图'
      },
      {
        category: '种草图',
        title: '小红书美妆种草',
        summary: '适合美妆护肤内容种草和首图点击。',
        prompt:
          '中国小红书美妆种草图，护肤品和彩妆摆在米色桌面，柔和自然光，精致生活方式构图，适合国货美妆内容投放',
        useCase: '小红书种草图'
      },
      {
        category: '鞋包海报',
        title: '鞋包配饰商业海报',
        summary: '适合包袋、鞋履和饰品的品牌横幅。',
        prompt:
          '中国轻奢鞋包配饰商业摄影，包袋、鞋履和金色饰品在暖色石材与丝绸上陈列，高级零售质感，适合品牌官网和电商横幅',
        useCase: '鞋包海报'
      },
      {
        category: '饰品近景',
        title: '饰品细节近景',
        summary: '用细节质感提升首图高级感。',
        prompt:
          '中国饰品品牌商业近景，耳环、项链或手链佩戴在中国模特身上，浅景深，皮肤真实，金属反光自然，轻奢摄影质感',
        useCase: '饰品近景'
      },
      {
        category: '国风服饰',
        title: '国风服饰大片',
        summary: '新中式、汉服和国风品牌的高级视觉。',
        prompt:
          '中国国风服饰品牌大片，中国模特穿新中式服装或改良汉服，竹影、屏风、木质空间，柔和自然光，东方轻奢质感',
        useCase: '国风服饰大片'
      },
      {
        category: '通勤穿搭',
        title: '通勤女装 Lookbook',
        summary: '适合职场通勤、女装上新和搭配合集。',
        prompt:
          '中国通勤女装 Lookbook，都市白领女性，米色风衣、针织或西装单品，城市办公室或街区背景，干净高级，适合服装品牌上新',
        useCase: '通勤女装 Lookbook'
      },
      {
        category: '男装商务',
        title: '男装商务穿搭',
        summary: '商务男装、衬衫西服和职场形象图。',
        prompt:
          '中国男装商务穿搭商业摄影，中国男性模特，西装、衬衫或轻商务外套，现代办公空间，真实面料纹理，稳重高级',
        useCase: '男装商务穿搭'
      },
      {
        category: '运动户外',
        title: '运动户外服饰',
        summary: '适合运动服、户外装备和功能面料展示。',
        prompt:
          '中国运动户外服饰商业图，中国模特穿轻量运动外套或瑜伽服，城市公园或室内训练空间，自然动感，面料功能感清楚',
        useCase: '运动户外服饰'
      },
      {
        category: '香氛护理',
        title: '香氛身体护理',
        summary: '适合香氛、沐浴、身体乳和护理套装。',
        prompt:
          '中国香氛身体护理产品商业图，香薰、身体乳、沐浴露和毛巾，奶油色浴室或梳妆台场景，柔和高光，清洁高级',
        useCase: '香氛身体护理'
      },
      {
        category: '珠宝腕表',
        title: '珠宝腕表静物',
        summary: '用高级静物光提升珠宝腕表质感。',
        prompt:
          '中国珠宝腕表品牌静物摄影，项链、戒指、腕表在米色丝绸和石材上陈列，浅景深，金属反光自然，轻奢商业质感',
        useCase: '珠宝腕表静物'
      },
      {
        category: '亲子服饰',
        title: '母婴亲子服饰',
        summary: '适合亲子装、童装和家庭生活方式图。',
        prompt:
          '中国母婴亲子服饰商业图，中国妈妈和孩子自然互动，柔软针织和棉麻材质，温暖室内光，干净亲和，高级不夸张',
        useCase: '母婴亲子服饰'
      },
      {
        category: '美妆柜台',
        title: '国货美妆柜台',
        summary: '适合品牌柜台、门店陈列和招商视觉。',
        prompt:
          '中国国货美妆柜台陈列图，护肤品和彩妆整齐摆放，暖金灯带，亚克力和玻璃材质，门店零售高级感，适合品牌招商',
        useCase: '国货美妆柜台'
      }
    ]
  },
  photo_studio: {
    sceneName: '影楼修图',
    focuses: [
      {
        category: '证件照',
        title: '职业证件照样片',
        summary: '适合照相馆展示干净专业的成片效果。',
        prompt:
          '中国职业证件照摄影样片，中国人物正面半身，干净蓝灰或白色背景，专业柔光，五官真实清晰，正式但自然',
        useCase: '中式证件照'
      },
      {
        category: '婚纱样片',
        title: '婚纱摄影样片',
        summary: '用于影楼客资转化的内外景样片。',
        prompt:
          '中国婚纱摄影样片，中国新人与高级婚纱礼服，香槟色内景或城市户外场景，柔和自然光，真实高级影楼摄影质感',
        useCase: '婚纱样片'
      },
      {
        category: '亲子全家福',
        title: '亲子全家福样片',
        summary: '温暖真实，适合亲子和家庭影楼引流。',
        prompt:
          '中国亲子全家福摄影样片，父母和孩子自然互动，奶油色室内或温暖影棚，真实笑容，柔和棚拍光，高级家庭摄影质感',
        useCase: '亲子全家福'
      },
      {
        category: '旧照修复',
        title: '旧照修复概念',
        summary: '适合展示修复、上色和清晰化能力。',
        prompt:
          '中国家庭旧照修复效果展示，一张年代感老照片被自然修复后的质感，保留真实年代氛围，人物五官清晰，色彩自然',
        useCase: '旧照修复'
      },
      {
        category: '中式婚礼',
        title: '新中式婚礼样片',
        summary: '适合中式婚礼、秀禾服和影楼套系展示。',
        prompt:
          '中国新中式婚礼摄影样片，中国新人穿秀禾服或新中式礼服，木质窗棂、红金点缀，柔和高级光线，真实影楼样片质感',
        useCase: '新中式婚礼样片'
      },
      {
        category: '室内写真',
        title: '室内写真样片',
        summary: '适合写真馆展示棚拍风格和妆造能力。',
        prompt:
          '中国室内写真摄影样片，中国女性或男性人物，奶油色影棚、轻纱、沙发或花艺道具，柔和侧光，真实高级写真质感',
        useCase: '室内写真样片'
      },
      {
        category: '户外写真',
        title: '户外写真样片',
        summary: '城市、公园和自然光写真获客图。',
        prompt:
          '中国户外写真摄影样片，中国人物在城市街区、公园或湖边自然光场景，轻松真实，浅景深，适合写真馆客片展示',
        useCase: '户外写真样片'
      },
      {
        category: '商务形象',
        title: '商务形象照',
        summary: '适合企业员工、老板头像和职业形象。',
        prompt:
          '中国商务形象照摄影样片，中国职场人物半身或全身，深蓝或灰色西装，现代办公室背景，专业柔光，自信可信',
        useCase: '商务形象照'
      },
      {
        category: '毕业写真',
        title: '毕业季写真',
        summary: '适合校园毕业季、学士服和青春写真。',
        prompt:
          '中国毕业季写真样片，中国学生穿学士服或校园制服，大学校园自然光，青春干净，真实笑容，适合毕业照套餐宣传',
        useCase: '毕业季写真'
      },
      {
        category: '宝宝照',
        title: '宝宝周岁照',
        summary: '亲子影楼高频需求，温暖可爱但不廉价。',
        prompt:
          '中国宝宝周岁照摄影样片，宝宝在奶油色影棚中自然坐姿，安全道具、柔软布景、温暖棚灯，真实可爱，高级亲子摄影',
        useCase: '宝宝周岁照'
      },
      {
        category: '古风写真',
        title: '国潮古风写真',
        summary: '适合汉服馆、古风摄影和国潮客资。',
        prompt:
          '中国国潮古风写真样片，中国人物穿汉服或新中式造型，屏风、竹影、宣纸色背景，东方美学，真实影楼精修质感',
        useCase: '国潮古风写真'
      },
      {
        category: '精修概念',
        title: '形象照精修概念',
        summary: '展示修图、肤色、光影和质感提升能力。',
        prompt:
          '中国形象照精修概念样片，人物自然肤色、清晰五官、干净背景，强调光影优化和质感提升，适合修图机构能力展示',
        useCase: '形象照精修概念'
      }
    ]
  },
  interior_design: {
    sceneName: '家装软装',
    focuses: [
      {
        category: '客厅效果图',
        title: '现代轻奢客厅',
        summary: '适合装修公司首轮风格沟通。',
        prompt:
          '中国城市住宅客厅室内设计效果图，现代轻奢，奶油色沙发，木饰面和石材，暖色间接光，真实装修方案质感',
        useCase: '客厅效果图'
      },
      {
        category: '卧室效果图',
        title: '奶油风卧室',
        summary: '展示床品、灯光和收纳的完整氛围。',
        prompt:
          '中国住宅主卧室室内设计效果图，奶油色床品，木质收纳，柔和窗光，温暖舒适但高级，真实软装方案图',
        useCase: '卧室效果图'
      },
      {
        category: '儿童房',
        title: '亲子儿童房',
        summary: '亲子家庭常见刚需空间，适合方案展示。',
        prompt:
          '中国家庭儿童房室内设计效果图，安全圆角家具，学习桌，温暖色彩，充足收纳，真实可落地装修方案',
        useCase: '儿童房设计'
      },
      {
        category: '阳台改造',
        title: '阳台茶角改造',
        summary: '小空间改造，适合本地生活获客内容。',
        prompt:
          '中国公寓阳台改造效果图，茶桌、藤编椅、绿植、竹影和城市窗景，午后自然光，真实可落地家装氛围图',
        useCase: '阳台改造'
      },
      {
        category: '新中式',
        title: '新中式茶室',
        summary: '适合高客单设计方案和东方审美沟通。',
        prompt:
          '中国新中式茶室室内设计效果图，原木、石材、格栅、茶桌和竹影，暖色间接光，安静高级，符合中国住宅或会所尺度',
        useCase: '新中式茶室'
      },
      {
        category: '开放厨房',
        title: '开放式厨房',
        summary: '展示厨房动线、收纳和家电嵌入方案。',
        prompt:
          '中国开放式厨房室内设计效果图，白色橱柜、石材岛台、嵌入式家电和暖色灯带，真实可落地，适合装修公司方案展示',
        useCase: '开放式厨房'
      },
      {
        category: '小户型',
        title: '小户型玄关',
        summary: '小户型刚需空间，突出收纳和动线优化。',
        prompt:
          '中国小户型玄关设计效果图，鞋柜、换鞋凳、全身镜和灯带收纳，空间紧凑但干净高级，真实住宅尺度',
        useCase: '小户型玄关'
      },
      {
        category: '老房翻新',
        title: '老房翻新概念',
        summary: '适合旧房改造、局部翻新和方案沟通。',
        prompt:
          '中国老房翻新室内设计概念图，明亮客厅或厨房，保留真实住宅结构，更新墙面、地面、灯光和收纳，温暖可落地',
        useCase: '老房翻新概念'
      },
      {
        category: '民宿软装',
        title: '民宿软装方案',
        summary: '适合民宿业主和软装团队展示氛围。',
        prompt:
          '中国精品民宿软装方案图，原木家具、棉麻床品、地方手作摆件和自然窗光，温暖治愈，适合小红书民宿宣传',
        useCase: '民宿软装方案'
      },
      {
        category: '全屋定制',
        title: '全屋定制收纳',
        summary: '突出柜体、收纳和空间利用率。',
        prompt:
          '中国全屋定制收纳效果图，客厅或卧室整墙柜体，木饰面、隐藏灯带、开放格和封闭收纳结合，真实比例，适合定制品牌展示',
        useCase: '全屋定制收纳'
      },
      {
        category: '书房办公',
        title: '书房办公角',
        summary: '适合居家办公、书房和学习空间设计。',
        prompt:
          '中国家庭书房办公角室内设计图，书桌、书柜、台灯、人体工学椅和窗边自然光，安静高效，真实住宅尺度',
        useCase: '书房办公角'
      },
      {
        category: '餐厅灯光',
        title: '餐厅灯光方案',
        summary: '用灯光和材质呈现家庭聚餐氛围。',
        prompt:
          '中国住宅餐厅灯光设计效果图，餐桌、吊灯、餐边柜和暖色间接光，石材与木质搭配，温暖高级，适合方案沟通',
        useCase: '餐厅灯光方案'
      }
    ]
  },
  graphic_design: {
    sceneName: '广告营销',
    focuses: [
      {
        category: '包装样机',
        title: '国货包装样机',
        summary: '适合品牌提案、包装延展和视觉系统展示。',
        prompt:
          '中国品牌包装样机，空白礼盒、手提袋、瓶罐和纸张物料组合，米金色调，柔和商业棚拍，高级但适合国货品牌',
        useCase: '包装样机'
      },
      {
        category: '品牌海报',
        title: '品牌活动主视觉',
        summary: '留出文案空间，方便后期叠加标题。',
        prompt:
          '中国品牌营销海报底图，轻奢米金色调，明确视觉主体和留白空间，适合新品发布、电商活动和线下物料',
        useCase: '品牌海报'
      },
      {
        category: '餐饮茶饮',
        title: '餐饮茶饮海报底图',
        summary: '适合新茶饮、烘焙和本地餐饮推广。',
        prompt:
          '中国餐饮茶饮品牌商业视觉，新茶饮杯、糕点或中式甜品，浅色桌面，竹影和自然光，清爽高级，适合小红书和门店海报',
        useCase: '餐饮茶饮图'
      },
      {
        category: '品牌 IP',
        title: '品牌 IP 角色设定',
        summary: '适合品牌活动、社群头像和包装延展。',
        prompt:
          '中国品牌 IP 角色设计，亲和可爱但有高级感，圆润造型，深蓝和金色点缀，适合商业品牌活动和包装延展，干净背景',
        useCase: '品牌 IP'
      },
      {
        category: '大促 KV',
        title: '电商大促 KV',
        summary: '适合双11、618、年货节等活动主视觉。',
        prompt:
          '中国电商大促活动 KV 底图，金色和深蓝视觉中心，商品展示台、光束和留白区域，适合后期叠加中文标题和促销卖点',
        useCase: '电商大促 KV'
      },
      {
        category: '发布会',
        title: '新品发布会视觉',
        summary: '适合品牌发布会、路演和新品招商。',
        prompt:
          '中国品牌新品发布会主视觉底图，舞台、产品展台、柔和聚光和高级背景，留出文案区域，适合线下发布会和招商物料',
        useCase: '新品发布会视觉'
      },
      {
        category: '教育课程',
        title: '教育课程海报底图',
        summary: '适合知识付费、培训机构和课程封面。',
        prompt:
          '中国教育课程海报底图，书桌、笔记本、平板和柔和学习灯光，干净专业，留出中文标题空间，适合培训机构投放',
        useCase: '教育课程海报'
      },
      {
        category: '医美广告',
        title: '医美轻奢广告底图',
        summary: '医美和皮肤管理行业的高级合规视觉。',
        prompt:
          '中国医美轻奢广告底图，洁净诊室、护肤仪器、柔和白金色灯光，专业可信但不过度医疗化，适合皮肤管理宣传',
        useCase: '医美广告底图'
      },
      {
        category: '文旅城市',
        title: '文旅城市海报',
        summary: '适合城市文旅、景区活动和目的地推广。',
        prompt:
          '中国文旅城市海报底图，城市地标、山水或古街元素，东方美学构图，留出标题空间，适合景区宣传和城市活动',
        useCase: '文旅城市海报'
      },
      {
        category: '咖啡烘焙',
        title: '咖啡烘焙品牌视觉',
        summary: '适合本地咖啡馆、烘焙店和门店活动。',
        prompt:
          '中国咖啡烘焙品牌商业视觉，咖啡杯、面包、木桌和暖色窗光，社区小店高级感，适合门店海报和小红书封面',
        useCase: '咖啡烘焙视觉'
      },
      {
        category: '会员活动',
        title: '会员日活动背景',
        summary: '适合私域、会员日和品牌社群运营。',
        prompt:
          '中国品牌会员日活动背景，礼盒、会员卡、金色丝带和深蓝米金配色，干净留白，适合后期叠加中文权益信息',
        useCase: '会员日活动背景'
      },
      {
        category: '企业服务',
        title: '企业服务品牌图',
        summary: '适合 B2B、SaaS、咨询和服务型品牌。',
        prompt:
          '中国企业服务品牌宣传图，现代办公室、数据屏幕、商务团队协作氛围，深蓝与米金色调，专业可信，适合官网首屏',
        useCase: '企业服务品牌图'
      }
    ]
  },
  property_hotel: {
    sceneName: '房旅空间',
    focuses: [
      {
        category: '房源封面',
        title: '房源客厅封面',
        summary: '适合贝壳、安居客、租售平台第一张图。',
        prompt:
          '中国房产房源客厅封面，明亮客厅，阳台采光，中性色软装，真实房产摄影，高级但可信，适合租售平台',
        useCase: '房源封面'
      },
      {
        category: '民宿封面',
        title: '精品民宿卧室',
        summary: '适合小红书、携程、飞猪和美团民宿。',
        prompt:
          '中国精品民宿卧室封面，舒适床品，木质元素，城市或山景窗光，干净高级，真实住宿平台视觉',
        useCase: '精品民宿'
      },
      {
        category: '酒店营销',
        title: '酒店大堂营销图',
        summary: '适合酒店官网、OTA 和招商物料。',
        prompt:
          '中国精品酒店营销空间，酒店大堂、休息区或餐厅，石材和木饰面，暖色灯光，真实高端酒店摄影',
        useCase: '酒店营销'
      },
      {
        category: '商业空间',
        title: '商业招商空间',
        summary: '适合写字楼、商铺和商业招商封面。',
        prompt:
          '中国商业招商空间视觉，现代办公、商铺或共享空间，干净明亮，真实建筑室内摄影，高级商务氛围',
        useCase: '商业空间'
      },
      {
        category: '城市公寓',
        title: '城市公寓样板间',
        summary: '适合长租公寓、租售平台和样板间展示。',
        prompt:
          '中国城市公寓样板间营销图，紧凑但明亮的客餐厅或卧室，现代家具、阳台采光、真实居住尺度，适合租房平台封面',
        useCase: '城市公寓样板间'
      },
      {
        category: '亲子民宿',
        title: '亲子民宿空间',
        summary: '适合家庭出游、亲子房和民宿平台。',
        prompt:
          '中国亲子民宿空间营销图，家庭房、儿童帐篷或玩具角，木质和奶油色软装，温暖窗光，适合携程、美团和小红书封面',
        useCase: '亲子民宿空间'
      },
      {
        category: '度假酒店',
        title: '度假酒店泳池',
        summary: '适合度假酒店、温泉酒店和 OTA 投放。',
        prompt:
          '中国度假酒店泳池营销图，泳池、水面反光、休闲躺椅和建筑立面，黄昏或清晨自然光，高级真实，适合酒店官网封面',
        useCase: '度假酒店泳池'
      },
      {
        category: '餐厅包间',
        title: '餐厅包间空间',
        summary: '适合酒店餐饮、商务宴请和团餐预订。',
        prompt:
          '中国餐厅包间空间摄影，高级圆桌、暖色吊灯、木饰面和中式摆件，商务宴请氛围，真实餐饮营销封面',
        useCase: '餐厅包间空间'
      },
      {
        category: '办公空间',
        title: '写字楼办公区',
        summary: '适合写字楼招商、联合办公和企业选址。',
        prompt:
          '中国写字楼办公区营销图，开放办公、会议室、城市窗景和深蓝商务软装，干净明亮，适合商业地产招商',
        useCase: '写字楼办公区'
      },
      {
        category: '门店内景',
        title: '商铺门店内景',
        summary: '适合零售门店、招商手册和品牌开店方案。',
        prompt:
          '中国商铺门店内景营销图，精品零售陈列、暖色灯光、木质和金属货架，动线清晰，适合商业招商和品牌门店展示',
        useCase: '商铺门店内景'
      },
      {
        category: '温泉民宿',
        title: '温泉民宿休息区',
        summary: '适合温泉、度假民宿和高客单住宿营销。',
        prompt:
          '中国温泉民宿休息区营销图，私汤、木质平台、石材、竹影和雾气，安静高级，真实度假住宿氛围',
        useCase: '温泉民宿休息区'
      },
      {
        category: '露营营地',
        title: '房车露营营地',
        summary: '适合营地、房车、户外民宿和亲子周末游。',
        prompt:
          '中国房车露营营地营销图，房车、帐篷、木平台、暖色串灯和山野背景，舒适安全，适合周末亲子和营地推广',
        useCase: '房车露营营地'
      }
    ]
  }
}

const scenePromptBoosters: Record<string, string[]> = {
  ecommerce: [
    '突出商品点击率和购买欲，画面干净但有真实生活气息',
    '参考淘宝、天猫、京东和闲鱼常见高转化主图逻辑，主体明确，卖点清晰',
    '适合中国年轻消费者审美，材质、包装和使用场景都要可信',
    '保留后期加价格、卖点和活动标签的留白区域'
  ],
  fashion_beauty: [
    '中国面孔、中国身形和本土妆造，避免欧美硬光和过度锐化',
    '强调面料垂感、皮革质感、彩妆光泽和护肤品透明质感',
    '适合小红书、抖音、淘宝上新和品牌内容投放',
    '整体偏轻奢、干净、耐看，让用户觉得品牌有档次'
  ],
  photo_studio: [
    '人物肤色真实自然，五官清晰，保留影楼精修但不过度磨皮',
    '适合中国证件照、婚纱摄影、亲子写真和旧照修复客资转化',
    '光线柔和，背景干净，成片要像能直接给客户看的样片',
    '画面强调可信、温暖和高级，不要夸张网红滤镜'
  ],
  interior_design: [
    '空间符合中国住宅尺度和生活习惯，家具比例真实可落地',
    '强调奶油风、新中式、现代轻奢、原木风等国内高频审美',
    '灯光、材质、收纳和软装层次要清楚，适合设计方案沟通',
    '画面像真实装修效果图，避免过度幻想和不合理结构'
  ],
  graphic_design: [
    '适合国货品牌提案，画面高级但方便后期叠加中文文案',
    '强调品牌调性、包装延展、活动氛围和商业落地感',
    '构图有明确视觉中心，材质和色彩保持统一',
    '适合广告公司、品牌营销团队和电商运营复用'
  ],
  property_hotel: [
    '空间像真实中国房源、民宿、酒店和商业招商场景',
    '强调采光、床品、动线、软装和空间可信度，避免样板间过假',
    '适合贝壳、安居客、携程、美团、飞猪和小红书封面',
    '让客户一眼看到居住体验、空间价值和商业氛围'
  ]
}

function imagePath(sceneCode: string, orientation: GalleryOrientation, index: number) {
  return `/generated-showcases/${generatedShowcaseVersion}/${sceneCode}-${orientation}-${index + 1}.png`
}

function buildProfessionalPrompt(sceneCode: string, scene: ShowcaseScene, focus: ShowcaseFocus, orientation: GalleryOrientation, index: number) {
  const meta = orientationMeta[orientation]
  const boosters = scenePromptBoosters[sceneCode] || []
  const booster = boosters[index % boosters.length] || '画面符合中国大陆商业审美，真实、干净、高级、可交付'

  return `${focus.prompt}。行业：${scene.sceneName}。细分场景：${focus.title}。构图要求：${meta.guide}，适合${meta.useLabel}。专业要求：${booster}，主体清晰，光线自然，材质真实，色彩偏米金、奶油、深蓝或中性色，画面适合商业交付和客户提案。负向约束：不要文字，不要水印，不要品牌商标，不要外国人物，不要夸张欧美审美，不要畸形手指，不要低清噪点，不要过度磨皮。`
}

export const generatedShowcaseGallerySamples: Record<string, StudioSample[]> = Object.fromEntries(
  Object.entries(showcaseScenes).map(([sceneCode, scene]) => [
    sceneCode,
    galleryOrientations.flatMap((orientation) =>
      scene.focuses.map((focus, index) => {
        const meta = orientationMeta[orientation]

        return {
          title: `${focus.title}｜${meta.label}`,
          image: imagePath(sceneCode, orientation, index),
          category: focus.category,
          summary: `${focus.summary}适合${meta.useLabel}。`,
          prompt: buildProfessionalPrompt(sceneCode, scene, focus, orientation, index),
          orientation,
          resolution: meta.resolution,
          ratio: meta.ratio,
          mode: '文生图',
          useCase: `${focus.useCase}｜${meta.useLabel}`,
          quality: 'GPT-image-2 实图生成｜中文商业提示词｜本土审美优化'
        }
      })
    )
  ])
) as Record<string, StudioSample[]>
