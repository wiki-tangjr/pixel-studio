export const userNavItems = [
  { group: '创作中心', label: '图片生成', to: '/workspace?tool=image-generate', icon: 'Sparkles' },
  { group: '创作中心', label: '文字生图', to: '/workspace?tool=text-to-image', icon: 'TextCursorInput' },
  { group: '创作中心', label: '图像生图', to: '/workspace?tool=image-to-image', icon: 'ImagePlus' },
  { group: '创作中心', label: '电商商品图', to: '/workspace?tool=ecommerce', icon: 'ShoppingBag' },
  { group: '创作中心', label: '图像修复', to: '/workspace?tool=repair', icon: 'WandSparkles' },
  { group: '创作中心', label: '高清放大', to: '/workspace?tool=upscale', icon: 'Maximize2' },
  { group: '创作中心', label: '背景移除', to: '/workspace?tool=remove-background', icon: 'Scissors' },
  { group: '创作中心', label: '视频生成', to: '/workspace?tool=video', icon: 'Clapperboard' },
  { group: '创作中心', label: '文字工作台', to: '/workspace?tool=text-generate', icon: 'ScrollText' },
  { group: '创作中心', label: '一句话建站', to: '/workspace?tool=site-builder', icon: 'LayoutTemplate' },
  { group: '资源中心', label: '资源市场', to: '/market', icon: 'Store' },
  { group: '资源中心', label: '案例库', to: '/showcases', icon: 'GalleryHorizontalEnd' },
  { group: '资源中心', label: '项目库', to: '/projects', icon: 'FolderKanban' },
  { group: '资源中心', label: '收藏夹', to: '/favorites', icon: 'Heart' },
  { group: '我的资产', label: '作品列表', to: '/works', icon: 'Images' },
  { group: '账户与计费', label: '套餐充值', to: '/billing', icon: 'CreditCard' },
  { group: '账户与计费', label: '我的订单', to: '/orders', icon: 'ShoppingCart' },
  { group: '账户与计费', label: '创作者激励', to: '/rewards', icon: 'BadgePercent' },
  { group: '账户与计费', label: '客户端下载', to: '/client', icon: 'Download' },
  { group: '账户与计费', label: '接入文档', to: '/docs', icon: 'FileText' },
  { group: '账户与计费', label: '个人设置', to: '/account', icon: 'UserCog' },
  { group: '账户与计费', label: '账号安全', to: '/security', icon: 'LockKeyhole' },
  { group: '账户与计费', label: '代理申请', to: '/agent/apply', icon: 'Handshake' }
]

export const adminNavItems = [
  { group: '日常运营', label: '后台首页', to: '/admin', icon: '总' },
  { group: '日常运营', label: '数据大盘', to: '/admin/dashboard', icon: '数' },
  { group: '日常运营', label: '任务记录', to: '/admin/tasks', icon: '任' },
  { group: '日常运营', label: '用户管理', to: '/admin/users', icon: '用' },
  { group: '日常运营', label: '订单管理', to: '/admin/orders', icon: '单' },
  { group: '日常运营', label: '套餐配置', to: '/admin/plans', icon: '套' },
  { group: '日常运营', label: '代理商管理', to: '/admin/agents', icon: '代' },
  { group: '日常运营', label: '返佣管理', to: '/admin/affiliate', icon: '返' },
  { group: '日常运营', label: '市场管理', to: '/admin/market', icon: '市' },
  { group: '日常运营', label: '投稿审核', to: '/admin/reward-submissions', icon: '审' },
  { group: '模型与渠道', label: '模型路由', to: '/admin/model-routing', icon: '模' },
  { group: '模型与渠道', label: '模型节点', to: '/admin/models', icon: '节' },
  { group: '模型与渠道', label: '连接器管理', to: '/admin/connectors', icon: '连' },
  { group: '模型与渠道', label: '外部联调', to: '/admin/external-services', icon: '联' },
  { group: '模型与渠道', label: '行业场景', to: '/admin/industry-scenes', icon: '业' },
  { group: '模型与渠道', label: '提示词策略', to: '/admin/prompt-strategy', icon: '词' },
  { group: '安全与上线', label: '初始化向导', to: '/admin/onboarding', icon: '启' },
  { group: '安全与上线', label: '上线体检', to: '/admin/launch-readiness', icon: '检' },
  { group: '安全与上线', label: '业务闭环', to: '/admin/core-workflow', icon: '闭' },
  { group: '安全与上线', label: 'UAT验收', to: '/admin/uat', icon: '验' },
  { group: '安全与上线', label: '角色权限', to: '/admin/roles', icon: '权' },
  { group: '安全与上线', label: '备份中心', to: '/admin/backups', icon: '备' },
  { group: '安全与上线', label: '系统日志', to: '/admin/logs', icon: '志' },
  { group: '安全与上线', label: '日志风控', to: '/admin/risk-control', icon: '控' },
  { group: '系统配置', label: '配置中心', to: '/admin/config-center', icon: '配' },
  { group: '系统配置', label: '站点设置', to: '/admin/site-settings', icon: '站' },
  { group: '系统配置', label: '运营设置', to: '/admin/operations', icon: '运' },
  { group: '系统配置', label: 'AI 标识', to: '/admin/ai-label', icon: '标' }
]

export const agentNavItems = [
  { label: '代理首页', to: '/agent', icon: '代' },
  { label: '客户管理', to: '/agent/customers', icon: '客' },
  { label: '邀请链接', to: '/agent/invites', icon: '邀' },
  { label: '收益订单', to: '/agent/earnings', icon: '收' },
  { label: '佣金结算', to: '/agent/settlements', icon: '结' },
  { label: '行业数据', to: '/agent/industry-data', icon: '业' },
  { label: '推广素材', to: '/agent/assets', icon: '素' },
  { label: '代理设置', to: '/agent/settings', icon: '设' },
  { label: '我的返佣', to: '/affiliate', icon: '返' },
  { label: '创作工作台', to: '/workspace', icon: '创' },
  { label: '充值购买', to: '/billing', icon: '充' }
]

export const userShellNote = {
  eyebrow: 'PIXEL WORKFLOW',
  title: '先选行业，再做创作',
  text: '后台会给每个行业配置隐藏提示词，前台用户只要说清需求，就能稳定输出可交付图片。'
}

export const adminShellNote = {
  eyebrow: 'ADMIN CENTER',
  title: '总后台控制全站',
  text: '模型、支付、积分、代理、白标、水印、备案与风控都在后台统一配置。'
}

export const agentShellNote = {
  eyebrow: 'AGENT PORTAL',
  title: '代理权限由总后台控制',
  text: '代理商可管理品牌、域名、客户和零售价，但敏感权限始终由总管理员开关。'
}
