<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="AI Studio"
    title="像素群岛"
    variant="user"
  >
    <section class="studio-head">
      <div>
        <p class="px-eyebrow">CREATIVE STUDIO</p>
        <h1>{{ activeTool?.label || '图片生成' }}</h1>
        <p>{{ activeTool?.description || '左侧选择工具，右侧完成生成、管理和复用。' }}</p>
      </div>
      <div class="studio-head__actions">
        <div class="credit-badge">
          <WalletCards :size="16" aria-hidden="true" />
          <span>余额</span>
          <strong>{{ walletBalance }}</strong>
        </div>
        <NuxtLink class="px-btn-ghost" to="/works">
          <Images :size="15" aria-hidden="true" />
          作品
        </NuxtLink>
        <NuxtLink class="px-btn" to="/billing">
          <CreditCard :size="15" aria-hidden="true" />
          充值
        </NuxtLink>
      </div>
    </section>

    <section class="studio-grid">
      <main class="studio-main">
        <template v-if="activeToolId === 'models'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">MODEL LIBRARY</p>
                <h2>模型库</h2>
              </div>
              <div class="segmented-control compact">
                <button
                  v-for="item in modelFilters"
                  :key="item.value"
                  :class="{ active: modelFilter === item.value }"
                  type="button"
                  @click="modelFilter = item.value"
                >
                  {{ item.label }}
                </button>
              </div>
            </div>
            <div class="model-grid">
              <article v-for="model in filteredModels" :key="model.id" class="model-card">
                <div class="model-card__top">
                  <span><Cpu :size="17" aria-hidden="true" /></span>
                  <strong>{{ model.name }}</strong>
                </div>
                <p>{{ model.vendor }} / {{ capabilityLabel(model.capability) }}</p>
                <div class="tag-row">
                  <span v-for="tag in model.tags" :key="tag">{{ tag }}</span>
                </div>
                <div class="model-card__foot">
                  <small>{{ model.credit_label }}</small>
                  <button class="px-btn-ghost mini" type="button" @click="selectModel(model)">
                    {{ selectedModelId === model.id ? '已选择' : '选择' }}
                  </button>
                </div>
              </article>
            </div>
          </section>
        </template>

        <template v-else-if="activeToolId === 'prompts'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">PROMPT LIBRARY</p>
                <h2>灵感库</h2>
              </div>
              <div class="prompt-search">
                <Search :size="15" aria-hidden="true" />
                <input v-model="promptKeyword" aria-label="搜索提示词" placeholder="搜索行业、场景或关键词" @keyup.enter="loadPrompts" />
                <button class="px-btn-ghost mini" type="button" @click="loadPrompts">搜索</button>
              </div>
            </div>
            <div class="prompt-grid">
              <article v-for="prompt in visiblePrompts" :key="prompt.id" class="prompt-card">
                <div>
                  <span>{{ prompt.category }}</span>
                  <h3>{{ prompt.title }}</h3>
                  <p>{{ prompt.prompt }}</p>
                </div>
                <div class="tag-row">
                  <span v-for="tag in prompt.tags" :key="tag">{{ tag }}</span>
                </div>
                <div class="prompt-actions">
                  <button class="px-btn-ghost mini" type="button" @click="copyPrompt(prompt)">
                    <Copy :size="14" aria-hidden="true" />
                    复制
                  </button>
                  <button class="px-btn-ghost mini" type="button" @click="favoritePrompt(prompt)">
                    <Heart :size="14" aria-hidden="true" />
                    收藏
                  </button>
                  <button class="px-btn mini" type="button" @click="applyPrompt(prompt)">
                    <ArrowUpRight :size="14" aria-hidden="true" />
                    带入
                  </button>
                </div>
              </article>
            </div>
          </section>
        </template>

        <template v-else-if="activeToolId === 'tasks' || activeToolId === 'downloads' || activeToolId === 'ledger'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">{{ activeToolId === 'ledger' ? 'CREDIT LEDGER' : 'TASK ASSETS' }}</p>
                <h2>{{ activeTool?.label }}</h2>
              </div>
              <button class="px-btn-ghost" type="button" @click="refreshStudioData">
                <RefreshCcw :size="15" aria-hidden="true" />
                刷新
              </button>
            </div>

            <div v-if="activeToolId === 'ledger'" class="studio-table">
              <div class="studio-table__row head">
                <span>类型</span><span>金额</span><span>余额</span><span>说明</span><span>时间</span>
              </div>
              <div v-for="item in visibleLedgerRows" :key="item.id" class="studio-table__row">
                <span>{{ item.type }}</span><strong>{{ formatNumber(item.amount) }}</strong><span>{{ formatNumber(item.balance) }}</span><span>{{ item.remark }}</span><span>{{ formatDate(item.created_at) }}</span>
              </div>
              <EmptyStudioState v-if="ledger.length === 0" title="暂无点数明细" text="充值、生成、退款都会在这里留下记录。" />
              <p v-else-if="ledger.length > visibleLedgerRows.length" class="table-footnote">已显示最近 {{ visibleLedgerRows.length }} 条，共 {{ ledger.length }} 条。</p>
            </div>

            <div v-else class="studio-table">
              <div class="studio-table__row head">
                <span>任务</span><span>状态</span><span>分辨率</span><span>消耗</span><span>操作</span>
              </div>
              <div v-for="task in visibleTaskRows" :key="task.id" class="studio-table__row">
                <span>#{{ task.id }} {{ capabilityLabel(task.task_type) }}</span>
                <strong>{{ taskStatusLabel(task.status) }}</strong>
                <span>{{ task.resolution }}</span>
                <span>{{ task.metadata?.estimated_cost?.amount || '-' }} {{ task.metadata?.estimated_cost?.unit || '' }}</span>
                <span class="table-actions">
                  <button class="icon-btn" type="button" aria-label="重试任务" title="重试" @click="retryTask(task)">
                    <RefreshCcw :size="14" aria-hidden="true" />
                  </button>
                  <button class="icon-btn" type="button" aria-label="复用任务参数" title="复用" @click="reuseTask(task)">
                    <Repeat2 :size="14" aria-hidden="true" />
                  </button>
                </span>
              </div>
              <EmptyStudioState v-if="visibleTaskRows.length === 0" title="暂无任务" text="创建一次生成后，任务会自动出现在这里。" />
              <p v-else-if="filteredTaskRows.length > visibleTaskRows.length" class="table-footnote">已显示最近 {{ visibleTaskRows.length }} 条，共 {{ filteredTaskRows.length }} 条。</p>
            </div>
          </section>
        </template>

        <template v-else>
          <section class="ws-studio">
            <!-- 左：参数面板（提示词 / 工具专属 / 行业 / 模型 / 画幅 / 数量 / 高级）-->
            <div class="ws-panel ws-controls">
              <div class="ws-controls__scroll">
                <div class="ws-field">
                  <div class="ws-flabel-row">
                    <label class="ws-flabel">提示词</label>
                    <span class="status-pill" :class="{ sandbox: activeTool?.sandbox }">{{ activeTool?.sandbox ? '沙箱' : '可用' }}</span>
                  </div>
                  <textarea v-model="toolForm.prompt" class="ws-textarea" :placeholder="promptPlaceholder" rows="7" :maxlength="promptMaxLen"></textarea>
                  <div class="ws-charcount" :class="{ 'is-warn': toolForm.prompt.length > promptMaxLen * 0.9 }">{{ toolForm.prompt.length }} / {{ promptMaxLen }} 字</div>
                </div>

                <!-- 主操作闭环：提示词 → 行业/数量 → 预计消耗 → 生成（贴近输入） -->
                <div v-if="isImageOutput" class="ws-primary">
                  <div class="ws-field">
                    <label class="ws-flabel">行业场景</label>
                    <div class="ws-chips">
                      <button v-for="ind in industries" :key="ind" type="button" :class="{ active: toolForm.industry === ind }" @click="toolForm.industry = ind">{{ ind }}</button>
                    </div>
                  </div>
                  <div v-if="activeToolId !== 'video'" class="ws-field">
                    <label class="ws-flabel">生成数量</label>
                    <div class="ws-segrow">
                      <button v-for="n in countOptions" :key="n" type="button" :class="{ active: toolForm.generate_count === n }" @click="toolForm.generate_count = n">{{ n }}</button>
                    </div>
                  </div>
                  <div class="ws-foot-row"><span>预计消耗</span><strong>{{ estimatedCostLabel }}</strong></div>
                  <button class="ws-generate" type="button" :disabled="isGenerating" @click="submitTool">
                    <Loader2 v-if="isGenerating" class="spin" :size="17" aria-hidden="true" />
                    <Sparkles v-else :size="17" aria-hidden="true" />
                    {{ isGenerating ? '生成中…' : submitLabel }}
                  </button>
                </div>

                <label v-if="toolNeedsUpload" class="ws-upload" :class="{ active: Boolean(toolForm.input_asset_url) }">
                  <input accept="image/*" type="file" aria-label="上传参考图" @change="uploadAsset" />
                  <UploadCloud :size="20" aria-hidden="true" />
                  <strong>{{ toolForm.input_asset_url ? '已选择参考图' : '上传参考图' }}</strong>
                  <span>{{ uploadStatus }}</span>
                </label>

                <div v-if="activeToolId === 'ecommerce'" class="ws-field-grid">
                  <div class="ws-field">
                    <label class="ws-flabel">商品类目</label>
                    <select v-model="toolForm.category" class="ws-select">
                      <option>服饰鞋包</option><option>美妆护肤</option><option>数码家电</option><option>家居百货</option><option>食品生鲜</option>
                    </select>
                  </div>
                  <div class="ws-field">
                    <label class="ws-flabel">输出类型</label>
                    <select v-model="toolForm.deliverable" class="ws-select">
                      <option>淘宝主图</option><option>详情页首屏</option><option>活动海报</option><option>直播封面</option><option>小红书封面</option>
                    </select>
                  </div>
                </div>

                <div v-if="activeToolId === 'video'" class="ws-field-grid">
                  <div class="ws-field">
                    <label class="ws-flabel">时长</label>
                    <select v-model="toolForm.duration" class="ws-select"><option>4 秒</option><option>6 秒</option><option>8 秒</option></select>
                  </div>
                  <div class="ws-field">
                    <label class="ws-flabel">运镜</label>
                    <select v-model="toolForm.camera" class="ws-select"><option>缓慢推进</option><option>环绕展示</option><option>轻微摇移</option><option>静态质感</option></select>
                  </div>
                </div>

                <template v-if="isImageOutput">
                <!-- 新手 / 专业模式切换：新手隐藏负向提示词与生成策略，专业全显示 -->
                <div class="ws-mode">
                  <span class="ws-flabel">参数模式</span>
                  <div class="ws-mode__seg" role="group" aria-label="参数模式切换">
                    <button type="button" :class="{ active: !proMode }" :aria-pressed="!proMode" @click="proMode = false">新手</button>
                    <button type="button" :class="{ active: proMode }" :aria-pressed="proMode" @click="proMode = true">专业</button>
                  </div>
                </div>

                <div class="ws-field">
                  <div class="ws-flabel-row">
                    <label class="ws-flabel">画幅比例</label>
                    <HelpCircle class="ws-help" :size="13" aria-hidden="true" title="1:1 适合朋友圈/小红书，3:4 适合电商详情，16:9 适合视频封面" />
                  </div>
                  <div class="ws-segrow">
                    <button v-for="item in aspectOptions" :key="item.value" type="button" :class="{ active: aspect === item.value }" @click="aspect = item.value">{{ item.label }}</button>
                  </div>
                </div>

                <div v-if="proMode" class="ws-field">
                  <label class="ws-flabel">生成策略</label>
                  <div class="ws-segrow">
                    <button v-for="s in genStrategyOptions" :key="s" type="button" :class="{ active: genStrategy === s }" :aria-pressed="genStrategy === s" @click="genStrategy = s">{{ s }}</button>
                  </div>
                </div>

                <div class="ws-field">
                  <button type="button" class="ws-adv-toggle" :aria-expanded="showMoreSettings" @click="showMoreSettings = !showMoreSettings">
                    <Sliders :size="14" aria-hidden="true" />
                    更多设置
                    <ChevronRight :size="14" class="ws-adv-caret" :class="{ open: showMoreSettings }" aria-hidden="true" />
                  </button>
                  <div class="ws-adv-reveal" :class="{ 'is-open': showMoreSettings }" :inert="!showMoreSettings">
                  <div class="ws-adv">
                    <div class="ws-field">
                      <div class="ws-flabel-row">
                        <label class="ws-flabel">模型</label>
                        <HelpCircle class="ws-help" :size="13" aria-hidden="true" title="FLUX 出图快、SDXL 质量高、MJ 偏艺术，按需求挑选；拿不准就用默认推荐。" />
                      </div>
                      <div class="ws-models">
                        <button v-for="model in quickModels" :key="model.id" type="button" class="ws-model" :class="{ active: selectedModelId === model.id }" @click="selectModel(model)">
                          <span class="ws-model__info">
                            <strong>{{ model.name }}</strong>
                            <small>{{ model.vendor }} / {{ capabilityLabel(model.capability) }}</small>
                            <small class="ws-model__use">{{ modelUseLabel(model) }}</small>
                          </span>
                          <span class="ws-model__credit">{{ model.credit_label || '按量计费' }}</span>
                        </button>
                        <template v-if="!quickModels.length">
                          <template v-if="modelsStatus === 'pending' || modelsStatus === 'idle'">
                            <AppSkeleton v-for="n in 4" :key="`mk-${n}`" height="58px" radius="12px" />
                          </template>
                          <p v-else-if="modelsStatus === 'error'" class="ws-muted">模型加载失败，<button type="button" style="background:none;border:none;padding:0;color:var(--ds-accent);cursor:pointer;text-decoration:underline;font:inherit" @click="refreshModels">点击重试</button>。</p>
                          <p v-else class="ws-muted">暂无可用模型，请联系管理员配置。</p>
                        </template>
                      </div>
                    </div>

                    <div class="ws-field">
                      <label class="ws-flabel">清晰度</label>
                      <div class="ws-segrow">
                        <button v-for="item in qualityOptions" :key="item" type="button" :class="{ active: quality === item }" @click="quality = item">{{ item }}</button>
                      </div>
                    </div>

                    <div class="ws-field">
                      <label class="ws-flabel">风格</label>
                      <select v-model="toolForm.style" class="ws-select">
                        <option>商业摄影</option><option>真实人像</option><option>国货品牌</option><option>家居空间</option><option>低饱和高级</option>
                      </select>
                    </div>

                    <div v-if="proMode" class="ws-field">
                      <div class="ws-flabel-row">
                        <label class="ws-flabel">负向提示词</label>
                        <HelpCircle class="ws-help" :size="13" aria-hidden="true" title="写下你不想出现的元素，比如文字、水印、畸形手指、低清噪点，AI 会尽量避开。" />
                      </div>
                      <input v-model="toolForm.negative_prompt" class="ws-input" placeholder="不要文字、水印、畸形手指、低清噪点" />
                    </div>
                  </div>
                  </div>
                </div>
                </template>
              </div>

              <div v-if="!isImageOutput" class="ws-controls__foot">
                <div class="ws-foot-row"><span>预计消耗</span><strong>{{ estimatedCostLabel }}</strong></div>
                <button class="ws-generate" type="button" :disabled="isGenerating" @click="submitTool">
                  <Loader2 v-if="isGenerating" class="spin" :size="17" aria-hidden="true" />
                  <Sparkles v-else :size="17" aria-hidden="true" />
                  {{ isGenerating ? '生成中…' : submitLabel }}
                </button>
              </div>
            </div>

            <!-- 右：结果区 + 最近任务 -->
            <div class="ws-panel ws-results">
              <div class="ws-results__top">
                <div class="ws-results__title">
                  <span>结果预览</span>
                  <strong v-if="isImageOutput && lastTaskAssets.length"> / {{ lastTaskAssets.length }} 张</strong>
                </div>
                <div class="ws-results__meta">
                  <span>{{ taskProgressText }}</span>
                  <span>{{ selectedModel?.name || '默认模型' }}</span>
                </div>
                <button class="ws-icon" type="button" :disabled="!lastTask" aria-label="刷新结果" title="刷新" @click="refreshStudioData">
                  <RefreshCcw :size="16" aria-hidden="true" />
                </button>
              </div>

              <div class="ws-results__body">
                <div v-if="isGenerating" class="ws-state">
                  <div class="ws-state__icon is-active"><Loader2 :size="30" class="spin" aria-hidden="true" /></div>
                  <strong>{{ runningStatusLabel }}</strong>
                  <span>已等待 {{ waitedLabel }}{{ activeProgressLabel ? ` · 进度 ${activeProgressLabel}` : '' }}</span>
                  <span>{{ outputType === 'web' ? '正在生成网站，约 1-2 分钟' : (outputType === 'text' ? '正在生成内容，约 5-15 秒' : '通常需要 10-30 秒，请稍等') }}</span>
                  <div class="ws-progress" :class="{ 'is-indeterminate': activeTaskProgress === null }">
                    <span :style="activeTaskProgress === null ? undefined : { width: `${activeTaskProgress}%` }"></span>
                  </div>
                </div>
                <div v-else-if="activeTaskOutcome === 'failed'" class="ws-state">
                  <div class="ws-state__icon is-failed"><AlertCircle :size="30" aria-hidden="true" /></div>
                  <strong>生成失败</strong>
                  <span>{{ activeTaskFailReason || '生成过程中出现异常，请调整提示词或稍后重试。' }}</span>
                  <span v-if="activeTaskRefunded" class="ws-refund">点数已自动退还</span>
                  <div class="ws-state__actions">
                    <button class="px-btn" type="button" @click="submitTool"><RefreshCcw :size="15" aria-hidden="true" />重试</button>
                  </div>
                </div>
                <div v-else-if="activeTaskOutcome === 'canceled'" class="ws-state">
                  <div class="ws-state__icon"><Ban :size="30" aria-hidden="true" /></div>
                  <strong>已取消</strong>
                  <span>本次任务已取消，未产出结果。</span>
                  <span v-if="activeTaskRefunded" class="ws-refund">点数已自动退还</span>
                </div>
                <div v-else-if="activeTaskOutcome === 'timeout'" class="ws-state">
                  <div class="ws-state__icon"><Hourglass :size="30" aria-hidden="true" /></div>
                  <strong>生成超时</strong>
                  <span>任务可能仍在后台执行，可以继续等待，或稍后在任务记录中查看结果。</span>
                  <div class="ws-state__actions">
                    <button class="px-btn" type="button" @click="resumePolling"><RefreshCcw :size="15" aria-hidden="true" />继续等待</button>
                    <button class="px-btn-ghost" type="button" @click="jumpToTool('tasks')"><ListChecks :size="15" aria-hidden="true" />查看任务记录</button>
                  </div>
                </div>
                <div v-else-if="outputType === 'text' && lastTaskText" class="ws-textout">
                  <pre class="ws-textout__body">{{ lastTaskText }}</pre>
                  <div class="ws-textout__foot">
                    <button class="px-btn-ghost" type="button" @click="copyText(lastTaskText)"><Copy :size="15" aria-hidden="true" />复制全文</button>
                    <button class="px-btn-ghost" type="button" @click="submitTool"><RefreshCcw :size="15" aria-hidden="true" />重新生成</button>
                  </div>
                </div>
                <div v-else-if="outputType === 'web' && lastTaskWebUrl" class="ws-webout">
                  <div class="ws-webout__bar">
                    <span class="ws-webout__url" :title="lastTaskWebUrl">{{ lastTaskWebUrl }}</span>
                    <button class="ws-rbtn" type="button" aria-label="新窗口打开" title="新窗口打开" @click="openAsset(lastTaskWebUrl)"><ExternalLink :size="15" aria-hidden="true" /></button>
                  </div>
                  <iframe class="ws-webout__frame" :src="lastTaskWebUrl" title="生成的网站预览" sandbox="allow-scripts allow-popups"></iframe>
                  <div class="ws-webout__foot">
                    <a class="px-btn" :href="lastTaskWebUrl" target="_blank" rel="noopener" download><Download :size="15" aria-hidden="true" />下载 HTML</a>
                    <button class="px-btn-ghost" type="button" @click="submitTool"><RefreshCcw :size="15" aria-hidden="true" />重新生成</button>
                  </div>
                </div>
                <div v-else-if="isImageOutput && lastTaskAssets.length" class="ws-grid" :class="{ 'is-single': lastTaskAssets.length === 1 }">
                  <article v-for="asset in lastTaskAssets" :key="asset.url || asset.index" class="ws-result">
                    <video v-if="asset.type === 'video'" class="ws-result__video" :src="asset.url" controls playsinline preload="metadata" aria-label="生成的结果视频"></video>
                    <img v-else :src="asset.url" :alt="`生成的结果图片 ${asset.index || 1}`" />
                    <div class="ws-result__hover">
                      <button class="ws-rbtn" type="button" :aria-label="asset.type === 'video' ? '查看视频' : '查看图片'" title="查看" @click="openAsset(asset.url)"><Eye :size="16" aria-hidden="true" /></button>
                      <button class="ws-rbtn" type="button" :aria-label="asset.type === 'video' ? '下载视频' : '下载图片'" title="下载" @click="openAsset(asset.url)"><Download :size="16" aria-hidden="true" /></button>
                      <button class="ws-rbtn" type="button" aria-label="收藏作品" title="收藏" @click="favoriteTask(lastTask)"><Heart :size="16" aria-hidden="true" /></button>
                      <button class="ws-rbtn" type="button" aria-label="复用参数" title="复用" @click="reuseTask(lastTask)"><Repeat2 :size="16" aria-hidden="true" /></button>
                    </div>
                    <span class="ws-result__idx">#{{ asset.index || 1 }}</span>
                  </article>
                </div>
                <div v-else class="ws-state">
                  <div class="ws-state__icon"><ImageIcon :size="30" aria-hidden="true" /></div>
                  <strong>等待开始创作</strong>
                  <span>输入一句需求，确认行业、数量和画幅，就能开始生成。也可以直接套用下方场景。</span>
                  <div class="ws-presets">
                    <button v-for="preset in quickStartPresets" :key="preset.id" type="button" class="ws-preset" @click="applyPreset(preset)">
                      <strong>{{ preset.title }}</strong>
                      <small>{{ preset.desc }}</small>
                    </button>
                  </div>
                </div>
              </div>

              <div v-if="isImageOutput && lastTaskAssets.length && !isGenerating && !activeTaskOutcome" class="ws-actions">
                <button class="px-btn-ghost" type="button" @click="submitTool"><RefreshCcw :size="15" aria-hidden="true" />重新生成</button>
                <button class="px-btn" type="button" @click="openAsset(lastTaskAssets[0]?.url)"><Download :size="15" aria-hidden="true" />下载</button>
                <button class="px-btn-ghost ws-actions__end" type="button" @click="jumpToTool('upscale')"><Maximize2 :size="15" aria-hidden="true" />高清放大</button>
              </div>

              <div class="ws-recent">
                <div class="ws-recent__head">
                  <span>最近任务</span>
                  <NuxtLink to="/works">查看全部</NuxtLink>
                </div>
                <div class="ws-recent__list">
                  <article v-for="task in tasks.slice(0, 5)" :key="task.id" class="ws-task">
                    <span class="ws-dot" :class="taskDotClass(task.status)"></span>
                    <span class="ws-task__name">#{{ task.id }} {{ capabilityLabel(task.task_type) }}</span>
                    <span class="ws-task__meta">{{ taskStatusLabel(task.status) }}</span>
                  </article>
                  <p v-if="!tasks.length" class="ws-muted">创建一次生成后，任务会出现在这里。</p>
                </div>
              </div>
            </div>
          </section>
        </template>
      </main>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import {
  AlertCircle,
  ArrowUpRight,
  Ban,
  ChevronRight,
  Copy,
  Cpu,
  CreditCard,
  Download,
  ExternalLink,
  Eye,
  Heart,
  HelpCircle,
  Hourglass,
  ImageIcon,
  Images,
  ListChecks,
  Loader2,
  Maximize2,
  RefreshCcw,
  Repeat2,
  Search,
  Sliders,
  Sparkles,
  UploadCloud,
  WalletCards
} from 'lucide-vue-next'
import { useApiClient } from '../composables/useApiClient'
import { useAuthToken } from '../composables/useAuthToken'
import { userNavItems, userShellNote } from '../utils/pixelNav'

type ToolRecord = {
  id: string
  group: string
  label: string
  description: string
  icon: string
  capability: string
  route: string
  endpoint?: string
  requires?: string[]
  sandbox?: boolean
  outputType?: 'image' | 'text' | 'web'
  enabled: boolean
}

type ModelRecord = {
  id: string
  name: string
  vendor: string
  capability: string
  credit_label: string
  tags: string[]
  enabled: boolean
  recommended?: boolean
  sandbox?: boolean
}

type PromptRecord = {
  id: number
  title: string
  scene_code: string
  category: string
  prompt: string
  tags: string[]
}

const props = withDefaults(defineProps<{ defaultTool?: string }>(), {
  defaultTool: 'image-generate'
})

const route = useRoute()
const router = useRouter()
const { apiFetch, baseURL } = useApiClient()
const { readToken } = useAuthToken()
const { notifySuccess, notifyWarning } = useAppFeedback()
const token = readToken()
const authHeaders = token ? { Authorization: `Bearer ${token}` } : undefined

const promptKeyword = ref('')
const modelFilter = ref('all')
const selectedModelId = ref('')
const activeToolId = ref(toolFromRoute())
const quality = ref('1K')
const aspect = ref('1:1')
const uploadStatus = ref('支持 JPG、PNG、WebP，上传后自动用于当前任务。')
const creatingTask = ref(false)
// 本次生成任务的真实状态跟踪：全部由轮询接口回填，杜绝假进度与假结果
const pollingTask = ref(false)
const activeTaskId = ref<number | null>(null)
const activeTaskStatus = ref('')
const activeTaskProgress = ref<number | null>(null)
const activeTaskFailReason = ref('')
const activeTaskRefunded = ref(false)
const activeTaskOutcome = ref<'' | 'failed' | 'canceled' | 'timeout'>('')
const waitedSeconds = ref(0)
let waitTimer: ReturnType<typeof setInterval> | null = null
let waitStartedAt = 0
let workspaceDisposed = false
const showAdvanced = ref(false)
const advStrength = ref(80)
const advSteps = ref(30)
const showMoreSettings = ref(false)
const proMode = ref(false)
const genStrategy = ref('标准')

// 生成策略预设：选中策略时同步驱动 advStrength / advSteps（保留这两个 ref 不变，仅换控制 UI）
const genStrategyPresets: Record<string, { strength: number; steps: number }> = {
  快速: { strength: 30, steps: 15 },
  标准: { strength: 60, steps: 25 },
  精修: { strength: 90, steps: 40 }
}
watch(genStrategy, (value) => {
  const preset = genStrategyPresets[value]
  if (!preset) return
  advStrength.value = preset.strength
  advSteps.value = preset.steps
}, { immediate: true })

const toolForm = reactive({
  prompt: '中国电商商品主图，真实棚拍质感，柔和侧光，主体清晰，背景干净，适合手机端首屏展示。',
  negative_prompt: '不要文字、水印、商标、畸形手指、低清噪点',
  generate_count: 1,
  input_asset_url: '',
  industry: '不限',
  category: '服饰鞋包',
  deliverable: '淘宝主图',
  style: '商业摄影',
  duration: '4 秒',
  camera: '缓慢推进'
})

const industries = ['不限', '电商品牌', '服饰美妆', '影楼修图', '家装软装', '广告营销', '房旅空间']
const countOptions = [1, 2, 4, 8]
const genStrategyOptions = ['快速', '标准', '精修']
const promptMaxLen = 2000

const qualityOptions = ['1K', '2K', '4K']
const aspectOptions = [
  { label: '1:1', value: '1:1' },
  { label: '3:4', value: '3:4' },
  { label: '16:9', value: '16:9' }
]
const modelFilters = [
  { label: '全部', value: 'all' },
  { label: '图片', value: 'image_generate' },
  { label: '电商', value: 'ecommerce_image' },
  { label: '修复', value: 'image_edit' },
  { label: '视频', value: 'video_generate' }
]

const fallbackTools: ToolRecord[] = [
  { id: 'image-generate', group: '创作中心', label: '图片生成', description: '提示词、模型、画幅和结果预览。', icon: 'Sparkles', capability: 'image_generate', route: '/workspace?tool=image-generate', endpoint: '/api/image/generate', enabled: true },
  { id: 'text-to-image', group: '创作中心', label: '文字生图', description: '用中文需求生成商业视觉。', icon: 'TextCursorInput', capability: 'image_generate', route: '/workspace?tool=text-to-image', endpoint: '/api/image/generate', enabled: true },
  { id: 'image-to-image', group: '创作中心', label: '图像生图', description: '上传参考图控制结构和风格。', icon: 'ImagePlus', capability: 'image_to_image', route: '/workspace?tool=image-to-image', endpoint: '/api/image/image-to-image', requires: ['image'], enabled: true },
  { id: 'ecommerce', group: '创作中心', label: '电商商品图', description: '主图、海报、直播封面一处生成。', icon: 'ShoppingBag', capability: 'ecommerce_image', route: '/workspace?tool=ecommerce', endpoint: '/api/image/ecommerce', enabled: true },
  { id: 'repair', group: '创作中心', label: '图像修复', description: '旧照修复、瑕疵清理和局部重绘。', icon: 'WandSparkles', capability: 'image_edit', route: '/workspace?tool=repair', endpoint: '/api/image/repair', requires: ['image'], enabled: true },
  { id: 'upscale', group: '创作中心', label: '高清放大', description: '1K、2K、4K 清晰度工作流。', icon: 'Maximize2', capability: 'image_upscale', route: '/workspace?tool=upscale', endpoint: '/api/image/upscale', requires: ['image'], enabled: true },
  { id: 'remove-background', group: '创作中心', label: '背景移除', description: '透明底、纯色底和场景替换。', icon: 'Scissors', capability: 'background_replace', route: '/workspace?tool=remove-background', endpoint: '/api/image/remove-background', requires: ['image'], enabled: true },
  { id: 'video', group: '创作中心', label: '视频生成', description: '文生视频、图生视频。', icon: 'Clapperboard', capability: 'video_generate', route: '/workspace?tool=video', endpoint: '/api/video/generate', enabled: true },
  { id: 'text-generate', group: '创作中心', label: '文字工作台', description: '对话生成文案、文章、代码。', icon: 'ScrollText', capability: 'text_generate', route: '/workspace?tool=text-generate', endpoint: '/api/text/generate', outputType: 'text', enabled: true },
  { id: 'site-builder', group: '创作中心', label: '一句话建站', description: '自然语言生成完整网站。', icon: 'LayoutTemplate', capability: 'web_generate', route: '/workspace?tool=site-builder', endpoint: '/api/web/generate', outputType: 'web', enabled: true },
  { id: 'models', group: '资源中心', label: '模型库', description: '按能力选择模型。', icon: 'Cpu', capability: 'model_library', route: '/workspace?tool=models', enabled: true },
  { id: 'prompts', group: '资源中心', label: '灵感库', description: '搜索、复制、收藏和带入。', icon: 'FileText', capability: 'prompt_library', route: '/workspace?tool=prompts', enabled: true },
  { id: 'tasks', group: '我的资产', label: '任务记录', description: '查看状态和重试。', icon: 'ListChecks', capability: 'tasks', route: '/workspace?tool=tasks', enabled: true },
  { id: 'downloads', group: '我的资产', label: '下载记录', description: '找回最近结果。', icon: 'Download', capability: 'downloads', route: '/workspace?tool=downloads', enabled: true },
  { id: 'ledger', group: '账户与计费', label: '点数明细', description: '核对点数变化。', icon: 'WalletCards', capability: 'ledger', route: '/workspace?tool=ledger', enabled: true }
]

const { data: publicConfig } = await useFetch<any>(`${baseURL}/api/public/config`, {
  key: 'user-studio-public-config',
  server: false,
  default: () => ({ logo_url: '/brand/pixel-islands-logo.svg' }),
  transform: (response) => response.data
})

const { data: toolsData, refresh: refreshTools } = await useFetch<ToolRecord[]>(`${baseURL}/api/user/tools`, {
  key: 'user-studio-tools',
  server: false,
  headers: authHeaders,
  default: () => fallbackTools,
  transform: (response) => response.data
})

const { data: modelsData, refresh: refreshModels, status: modelsStatus } = await useFetch<ModelRecord[]>(`${baseURL}/api/user/models`, {
  key: 'user-studio-models',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: promptsData, refresh: refreshPrompts } = await useFetch<PromptRecord[]>(() => `${baseURL}/api/user/prompt-library?q=${encodeURIComponent(promptKeyword.value)}`, {
  key: 'user-studio-prompts',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: tasksData, refresh: refreshTasks } = await useFetch<any[]>(`${baseURL}/api/tasks`, {
  key: 'user-studio-tasks',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: walletData, refresh: refreshWallet } = await useFetch<any>(`${baseURL}/api/me/wallet`, {
  key: 'user-studio-wallet',
  server: false,
  headers: authHeaders,
  default: () => ({ balance: 0, currency: 'CNY' }),
  transform: (response) => response.data
})

const { data: ledgerData, refresh: refreshLedger } = await useFetch<any[]>(`${baseURL}/api/wallet/ledger`, {
  key: 'user-studio-ledger',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const siteLogo = computed(() => publicConfig.value?.logo_url || '/brand/pixel-islands-logo.svg')
// 文字工作台 / 一句话建站为前端内置能力，无论后端工具接口是否返回都需保证存在
const studioExtraTools = fallbackTools.filter((item) => item.id === 'text-generate' || item.id === 'site-builder')
const tools = computed(() => {
  const base = (toolsData.value?.length ? toolsData.value : fallbackTools).filter((item) => item.enabled)
  const ids = new Set(base.map((item) => item.id))
  const extras = studioExtraTools.filter((item) => !ids.has(item.id))
  return [...base, ...extras]
})
const models = computed(() => modelsData.value || [])
const prompts = computed(() => promptsData.value || [])
const tasks = computed(() => tasksData.value || [])
const ledger = computed(() => ledgerData.value || [])
const activeTool = computed(() => tools.value.find((item) => item.id === activeToolId.value) || tools.value[0])
const toolNeedsUpload = computed(() => Boolean(activeTool.value?.requires?.includes('image')))
const walletBalance = computed(() => `${formatNumber(walletData.value?.balance || 0)} 点数`)
const selectedModel = computed(() => models.value.find((item) => item.id === selectedModelId.value) || quickModels.value[0])
const quickModels = computed(() => {
  const capability = activeTool.value?.capability
  const list = models.value.filter((item) => item.enabled && (item.capability === capability || item.capability === 'image_generate' || capability === 'ecommerce_image'))
  return (list.length ? list : models.value).slice(0, 3)
})
const filteredModels = computed(() => modelFilter.value === 'all' ? models.value : models.value.filter((item) => item.capability === modelFilter.value || (modelFilter.value === 'ecommerce_image' && item.tags?.includes('电商'))))
const visiblePrompts = computed(() => {
  const keyword = promptKeyword.value.trim().toLowerCase()
  if (!keyword) return prompts.value
  return prompts.value.filter((item) => `${item.title} ${item.category} ${item.prompt} ${item.tags?.join(' ')}`.toLowerCase().includes(keyword))
})
const filteredTaskRows = computed(() => activeToolId.value === 'downloads' ? tasks.value.filter((item) => item.status === 'succeeded') : tasks.value)
const visibleTaskRows = computed(() => filteredTaskRows.value.slice(0, 30))
const visibleLedgerRows = computed(() => ledger.value.slice(0, 30))
const taskOutputType = (task: any): 'image' | 'text' | 'web' | 'video' => {
  const t = task?.task_type
  if (t === 'text_generate' || t === 'text_assist') return 'text'
  if (t === 'web_generate') return 'web'
  if (t === 'video_generate') return 'video'
  return 'image'
}
const outputType = computed(() => activeTool.value?.outputType || 'image')
const isImageOutput = computed(() => outputType.value === 'image')
// 当前工具期望的任务类别（按 capability 判定）。视频工具沿用图片栅格渲染，但任务类别需单独区分，
// 否则视频/图片任务会互相串台（视频工具显示图片结果、图片工具显示视频结果）。
const lastTaskCategory = computed<'image' | 'text' | 'web' | 'video'>(() => {
  const c = activeTool.value?.capability
  if (c === 'text_generate' || c === 'text_assist') return 'text'
  if (c === 'web_generate') return 'web'
  if (c === 'video_generate') return 'video'
  return 'image'
})
// 只取与当前工具类别一致的最近任务，避免切换工具时结果区串台（如把网页任务渲染成裂图、视频图片混淆）。
const lastTask = computed(() => tasks.value.find((item) => taskOutputType(item) === lastTaskCategory.value) || null)
// 只渲染本次任务真实产出的资源；没有产出就走空态/结局卡片，禁止用历史作品冒充结果。
const lastTaskAssets = computed(() => {
  const assets = lastTask.value?.metadata?.result_assets
  if (Array.isArray(assets) && assets.length) {
    const usable = assets.filter((item: any) => item?.type !== 'web' && item?.url)
    if (usable.length) return usable
  }
  return []
})
const lastTaskText = computed<string>(() => lastTask.value?.metadata?.result_text || '')
const lastTaskWebUrl = computed<string>(() => lastTask.value?.metadata?.output_asset_url || '')
const taskProgressText = computed(() => {
  if (!lastTask.value) return '等待创建任务'
  return `最近任务 #${lastTask.value.id} / ${taskStatusLabel(lastTask.value.status)}`
})
// 生成中面板的真实反馈：提交/轮询期间为生成态，状态文案与进度全部来自轮询结果
const isGenerating = computed(() => creatingTask.value || pollingTask.value)
const runningStatusLabel = computed(() => {
  if (activeTaskStatus.value === 'processing') return '生成中'
  if (activeTaskStatus.value === 'retrying') return '重试中'
  return '排队中'
})
const waitedLabel = computed(() => {
  const minutes = Math.floor(waitedSeconds.value / 60)
  const seconds = waitedSeconds.value % 60
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
})
const activeProgressLabel = computed(() => activeTaskProgress.value === null ? '' : `${Math.round(activeTaskProgress.value)}%`)
const estimatedCostLabel = computed(() => {
  if (outputType.value === 'text') return `${formatNumber(0.5)} 点数`
  if (outputType.value === 'web') return `${formatNumber(3)} 点数`
  if (activeTool.value?.capability === 'video_generate') return `${formatNumber(12)} 点数`
  const count = Number(toolForm.generate_count || 1)
  const base = activeTool.value?.capability === 'video_generate' ? 12 : activeTool.value?.capability === 'image_upscale' ? 2 : activeTool.value?.capability === 'background_replace' ? 1.6 : 1
  return `${formatNumber(base * count)} 点数`
})
const submitLabel = computed(() => {
  if (activeToolId.value === 'video') return '生成视频'
  if (activeToolId.value === 'ecommerce') return '生成电商商品图'
  if (activeToolId.value === 'remove-background') return '移除背景'
  if (activeToolId.value === 'text-generate') return '生成文字'
  if (activeToolId.value === 'site-builder') return '生成网站'
  return '开始生成'
})
const promptPlaceholder = computed(() => {
  if (activeToolId.value === 'video') return '描述画面、主体动作、镜头和氛围。'
  if (activeToolId.value === 'ecommerce') return '描述商品、类目、目标平台、场景和卖点。'
  if (activeToolId.value === 'text-generate') return '描述要写的内容：文案、文章、脚本或代码需求。'
  if (activeToolId.value === 'site-builder') return '用一句话描述网站：行业、风格、栏目、主色与卖点。'
  if (toolNeedsUpload.value) return '说明希望基于参考图如何变化、修复或放大。'
  return '描述主体、场景、光线、构图和用途。'
})
watch(
  () => route.query.tool,
  () => {
    activeToolId.value = toolFromRoute()
    if (process.client) {
      nextTick(() => window.scrollTo({ top: 0, behavior: 'smooth' }))
    }
  }
)

// 切换工具时清掉上一次任务的结局卡片，避免失败/超时提示串台到其他工具
watch(activeToolId, () => {
  if (!isGenerating.value) activeTaskOutcome.value = ''
})

onMounted(async () => {
  await refreshStudioData()
  if (!selectedModelId.value && models.value[0]) selectedModelId.value = models.value[0].id
})

onBeforeUnmount(() => {
  workspaceDisposed = true
  stopWaitTimer()
})

function toolFromRoute() {
  return typeof route.query.tool === 'string' ? route.query.tool : props.defaultTool
}

async function jumpToTool(id: string) {
  const tool = tools.value.find((item) => item.id === id)
  if (!tool) return
  if (!tool.route.startsWith('/workspace')) {
    await router.push(tool.route)
    return
  }
  activeToolId.value = id
  await router.push({ path: '/workspace', query: { tool: id } })
}

async function refreshStudioData() {
  await Promise.allSettled([refreshTools(), refreshModels(), refreshPrompts(), refreshTasks(), refreshWallet(), refreshLedger()])
}

async function loadPrompts() {
  await refreshPrompts()
  notifySuccess('提示词已刷新')
}

async function uploadAsset(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadStatus.value = '正在上传...'
  const formData = new FormData()
  formData.append('file', file)
  formData.append('purpose', activeTool.value?.capability || 'image_generate')
  try {
    const response = await apiFetch<any>('/api/media/upload', { method: 'POST', body: formData })
    toolForm.input_asset_url = response.data?.url || ''
    uploadStatus.value = response.data?.name || file.name
    notifySuccess('参考图已上传')
  } finally {
    input.value = ''
  }
}

async function submitTool() {
  const tool = activeTool.value
  if (!tool?.endpoint) return
  if (!toolForm.prompt.trim()) {
    notifyWarning('请先填写提示词')
    return
  }
  if (toolNeedsUpload.value && !toolForm.input_asset_url) {
    notifyWarning('请先上传参考图')
    return
  }
  creatingTask.value = true
  beginActiveTask()
  try {
    const response = await apiFetch<any>(tool.endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        task_type: tool.capability,
        prompt: buildPrompt(),
        generate_count: Number(toolForm.generate_count || 1),
        resolution: computedResolution(),
        input_asset_url: toolForm.input_asset_url,
        backend_id: selectedModel.value?.id
      }
    })
    const taskId = response.data?.id
    notifySuccess('任务已提交', `#${taskId || '-'}，生成中…`)
    await refreshStudioData()
    if (taskId) await pollTask(taskId)
  } finally {
    creatingTask.value = false
    stopWaitTimer()
  }
}

// 已等待时长计时器：从任务提交时刻起算，每秒更新；reset=false 用于超时后「继续等待」接着计时
function startWaitTimer(reset = true) {
  stopWaitTimer()
  if (reset || !waitStartedAt) waitStartedAt = Date.now()
  waitedSeconds.value = Math.floor((Date.now() - waitStartedAt) / 1000)
  if (import.meta.client) {
    waitTimer = setInterval(() => {
      waitedSeconds.value = Math.floor((Date.now() - waitStartedAt) / 1000)
    }, 1000)
  }
}

function stopWaitTimer() {
  if (waitTimer) {
    clearInterval(waitTimer)
    waitTimer = null
  }
}

// 提交新任务前重置上一次任务的状态、结局与等待计时
function beginActiveTask() {
  activeTaskId.value = null
  activeTaskStatus.value = ''
  activeTaskProgress.value = null
  activeTaskFailReason.value = ''
  activeTaskRefunded.value = false
  activeTaskOutcome.value = ''
  startWaitTimer()
}

// 异步出图：轮询任务状态直到成功/失败/取消（慢模型可达数分钟），状态、进度、失败原因全部来自接口
async function pollTask(id: number, resume = false) {
  activeTaskId.value = id
  activeTaskOutcome.value = ''
  if (resume) startWaitTimer(false)
  pollingTask.value = true
  // 视频生成最长（网关默认上限 ~10 分钟），给足轮询时间；其余任务 6 分钟。
  const deadline = Date.now() + (lastTaskCategory.value === 'video' ? 11 : 6) * 60 * 1000
  try {
    while (Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 2500))
      if (workspaceDisposed || activeTaskId.value !== id) return
      try {
        const res = await apiFetch<any>(`/api/tasks/${id}`, { toast: false })
        const status = res?.data?.status
        const metadata = res?.data?.metadata || {}
        if (status) activeTaskStatus.value = status
        activeTaskProgress.value = typeof metadata.progress === 'number' ? Math.min(100, Math.max(0, metadata.progress)) : null
        if (metadata.billing_status === 'refunded') activeTaskRefunded.value = true
        if (status === 'succeeded') {
          await refreshStudioData()
          notifySuccess('生成完成')
          return
        }
        if (status === 'failed') {
          activeTaskFailReason.value = metadata.failure_reason || ''
          activeTaskOutcome.value = 'failed'
          await refreshStudioData()
          notifyWarning('生成失败', activeTaskRefunded.value ? '点数已自动退还' : (metadata.failure_reason || '请稍后重试'))
          return
        }
        if (status === 'canceled') {
          activeTaskOutcome.value = 'canceled'
          await refreshStudioData()
          notifyWarning('任务已取消')
          return
        }
      } catch (err) {
        // 单次轮询失败忽略，继续重试
      }
    }
    // 超时：停止轮询，由结果区给出「继续等待 / 查看任务记录」操作
    activeTaskOutcome.value = 'timeout'
    await refreshStudioData()
  } finally {
    pollingTask.value = false
    stopWaitTimer()
  }
}

// 超时卡片「继续等待」：沿用原任务 id 重新开始轮询，等待时长接着计
async function resumePolling() {
  if (!activeTaskId.value || pollingTask.value) return
  await pollTask(activeTaskId.value, true)
}

function buildPrompt() {
  // 文本/建站直接用原始提示词，不拼接图像相关的风格/负向等参数
  if (!isImageOutput.value) return toolForm.prompt
  const extras = []
  if (activeToolId.value === 'ecommerce') extras.push(`商品类目：${toolForm.category}`, `输出类型：${toolForm.deliverable}`)
  if (activeToolId.value === 'video') extras.push(`时长：${toolForm.duration}`, `运镜：${toolForm.camera}`)
  if (toolForm.industry && toolForm.industry !== '不限') extras.push(`行业场景：${toolForm.industry}`)
  extras.push(`风格：${toolForm.style}`)
  if (toolForm.negative_prompt) extras.push(`负向约束：${toolForm.negative_prompt}`)
  return [toolForm.prompt, ...extras].join('。')
}

function computedResolution() {
  if (quality.value === '2K' || quality.value === '4K') return '2048x2048'
  if (aspect.value === '3:4') return '1024x1536'
  if (aspect.value === '16:9') return '1536x1024'
  return '1024x1024'
}

function selectModel(model: ModelRecord) {
  selectedModelId.value = model.id
  notifySuccess('模型已选择', model.name)
}

// 模型「适合场景」小标签：按模型名/id 关键字映射大白话文案
function modelUseLabel(model: ModelRecord) {
  const key = `${model.name || ''} ${model.id || ''}`.toLowerCase()
  if (key.includes('flux')) return '出图快'
  if (key.includes('sdxl') || key.includes('sd-xl')) return '质量高'
  if (key.includes('mj') || key.includes('midjourney')) return '偏艺术'
  if (key.includes('dall')) return '懂语义'
  return '通用稳'
}

async function copyPrompt(prompt: PromptRecord) {
  if (process.client) await navigator.clipboard?.writeText(prompt.prompt)
  notifySuccess('提示词已复制')
}

async function copyText(text: string) {
  if (!text) return
  try {
    if (process.client) await navigator.clipboard?.writeText(text)
    notifySuccess('已复制全文')
  } catch {
    notifyWarning('复制失败，请手动选择文本')
  }
}

async function favoritePrompt(prompt: PromptRecord) {
  await apiFetch('/api/user/prompt-library/favorite', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: { template_id: prompt.id, favorited: true }
  })
  notifySuccess('提示词已收藏')
}

async function applyPrompt(prompt: PromptRecord) {
  toolForm.prompt = prompt.prompt
  await jumpToTool('image-generate')
  notifySuccess('已带入工作台', prompt.title)
}

// 空状态「快速开始」预设卡：一键把示例提示词与场景填进工作台，引导首次用户启动
const quickStartPresets = [
  { id: 'ecommerce', title: '电商主图', desc: '真实棚拍质感，干净背景', scene: '电商品牌', prompt: '中国电商商品主图，真实棚拍质感，柔和侧光，主体清晰，背景干净，适合手机端首屏展示。' },
  { id: 'poster', title: '广告海报', desc: '强视觉冲击，活动促销', scene: '广告营销', prompt: '商业广告海报，强烈视觉冲击，鲜明主色调，留出标题与卖点排版空间，节日促销氛围。' },
  { id: 'interior', title: '家居空间', desc: '自然采光，温馨质感', scene: '家装软装', prompt: '现代家居空间实景，自然采光，温馨质感，软装搭配协调，杂志级室内摄影构图。' }
]

function applyPreset(preset: { prompt: string; scene?: string }) {
  toolForm.prompt = preset.prompt
  if (preset.scene && industries.includes(preset.scene)) toolForm.industry = preset.scene
  notifySuccess('已填入示例提示词')
}

async function retryTask(task: any) {
  await apiFetch(`/api/tasks/${task.id}/retry`, { method: 'POST' })
  notifySuccess('任务已重试')
  await refreshStudioData()
}

function reuseTask(task: any) {
  toolForm.prompt = task.prompt || toolForm.prompt
  toolForm.input_asset_url = task.metadata?.result_assets?.[0]?.url || task.metadata?.input_asset_url || toolForm.input_asset_url
  notifySuccess('参数已复用')
}

async function favoriteTask(task: any) {
  if (!task?.id) return
  await apiFetch(`/api/works/${task.id}/favorite`, { method: 'POST' })
  notifySuccess('作品已收藏')
  await refreshStudioData()
}

function openAsset(url: string) {
  if (process.client && url) window.open(url, '_blank')
}

function formatNumber(value: number) {
  return new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 2 }).format(Number(value || 0))
}

function formatDate(value: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function capabilityLabel(value: string) {
  const labels: Record<string, string> = {
    image_generate: '图片生成',
    image_to_image: '图像生图',
    ecommerce_image: '电商商品图',
    image_edit: '图像修复',
    image_upscale: '高清放大',
    background_replace: '背景移除',
    video_generate: '视频生成',
    text_generate: '文字工作台',
    text_assist: '文本辅助',
    web_generate: '网页生成'
  }
  return labels[value] || value || '任务'
}

function taskDotClass(value: string) {
  if (value === 'succeeded') return 'is-done'
  if (value === 'failed' || value === 'canceled') return 'is-failed'
  return 'is-running'
}

function taskStatusLabel(value: string) {
  const labels: Record<string, string> = {
    pending: '排队中',
    queued: '排队中',
    processing: '处理中',
    running: '处理中',
    retrying: '重试中',
    succeeded: '已完成',
    failed: '失败',
    canceled: '已取消'
  }
  return labels[value] || value || '-'
}

</script>

<style scoped>
.studio-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
  gap: 18px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 24px 26px;
  background:
    radial-gradient(circle at 92% 0%, color-mix(in srgb, var(--ds-accent) 5%, transparent), transparent 38%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg)));
  box-shadow: var(--ds-shadow-lg);
}

.studio-head h1 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(23px, 2.1vw, 30px);
  line-height: 1.1;
  letter-spacing: -.01em;
}

.studio-head p:not(.px-eyebrow) {
  margin: 10px 0 0;
  color: var(--ds-muted);
  font-size: 14px;
  line-height: 1.65;
}

.studio-head__actions,
.prompt-actions,
.table-actions,
.result-card__actions {
  display: flex;
  align-items: center;
  justify-content: end;
  flex-wrap: wrap;
  gap: 8px;
}

.credit-badge {
  min-height: 40px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface-2);
}

.credit-badge span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.credit-badge strong {
  color: var(--ds-heading);
  font-variant-numeric: tabular-nums;
}

.studio-grid {
  display: block;
  min-width: 0;
}

.studio-context,
.studio-panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 90%, transparent));
  box-shadow: var(--ds-shadow);
  backdrop-filter: blur(12px);
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.studio-panel:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 18%, var(--ds-border));
  box-shadow: 0 10px 28px rgba(28, 24, 18, 0.055);
}

.prompt-search {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
  padding: 0 10px;
  min-height: 40px;
}

.prompt-search input {
  width: 100%;
  border: 0;
  background: transparent;
  outline: 0;
  color: var(--ds-text);
  font-size: 13px;
  font-weight: 650;
}

.context-prompt strong,
.mini-task strong {
  display: block;
  color: var(--ds-heading);
  font-size: 13px;
}

.context-prompt span,
.context-muted,
.mini-task span {
  display: block;
  margin-top: 3px;
  color: var(--ds-muted);
  font-size: 11px;
  line-height: 1.35;
}

.studio-main {
  min-width: 0;
}

.studio-panel {
  padding: 18px;
}

.studio-panel__head,
.model-card__foot,
.model-card__top,
.context-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.studio-panel__head {
  margin-bottom: 16px;
}

.studio-panel h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 22px;
  line-height: 1.1;
}

.tool-workspace {
  display: grid;
  grid-template-columns: minmax(280px, 320px) minmax(0, 1fr);
  grid-template-areas:
    "input preview"
    "params preview";
  gap: 18px;
  min-width: 0;
}

.input-panel {
  grid-area: input;
}

.parameter-workbench {
  grid-area: params;
}

.preview-panel {
  grid-area: preview;
  min-width: 0;
  min-height: 700px;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  background:
    radial-gradient(circle at 50% 10%, color-mix(in srgb, var(--ds-accent) 7%, transparent), transparent 34%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-bg-soft) 72%, var(--ds-surface)));
}

.studio-label {
  display: grid;
  gap: 8px;
  margin-top: 12px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.studio-input,
.studio-select,
.studio-textarea {
  width: 100%;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
  color: var(--ds-text);
  outline: 0;
  font-weight: 650;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease);
}

.studio-input:focus,
.studio-select:focus,
.studio-textarea:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 42%, var(--ds-border));
  background: var(--ds-surface);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}

.studio-input,
.studio-select {
  min-height: 42px;
  padding: 0 12px;
}

.studio-textarea {
  min-height: 188px;
  padding: 13px 14px;
  line-height: 1.7;
  resize: vertical;
}

.upload-zone {
  min-height: 112px;
  display: grid;
  place-items: center;
  gap: 5px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-card);
  margin-top: 12px;
  padding: 18px;
  background: var(--ds-bg-soft);
  color: var(--ds-muted);
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.upload-zone:hover,
.upload-zone:focus-within {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 7%, var(--ds-bg-soft));
  color: var(--ds-heading);
  transform: translateY(-1px);
}

.upload-zone input {
  display: none;
}

.upload-zone.active {
  border-style: solid;
  color: var(--ds-accent);
  background: var(--ds-accent-soft);
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.control-group {
  display: grid;
  gap: 8px;
  margin-top: 14px;
}

.control-group > span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 820;
}

.segmented-control,
.model-picker {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px;
  background: var(--ds-bg-soft);
}

.segmented-control button,
.model-picker button {
  min-height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 0 12px;
  background: transparent;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 780;
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.segmented-control button.active,
.model-picker button.active {
  border-color: var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-heading);
  box-shadow: var(--ds-shadow);
}

.segmented-control button:hover,
.segmented-control button:focus-visible,
.model-picker button:hover,
.model-picker button:focus-visible {
  color: var(--ds-heading);
  outline: 0;
}

.segmented-control.compact {
  width: fit-content;
}

.cost-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  margin-top: 16px;
  padding: 12px;
  background: var(--ds-bg-soft);
}

.cost-summary span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.generate-button {
  width: 100%;
  min-height: 46px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 0;
  border-radius: var(--ds-radius-control);
  margin-top: 14px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-weight: 850;
  cursor: pointer;
  transition:
    background var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease),
    opacity var(--ds-motion-fast) var(--ds-ease);
}

.generate-button:hover:not(:disabled),
.generate-button:focus-visible:not(:disabled) {
  background: color-mix(in srgb, var(--ds-primary) 90%, black 10%);
  box-shadow: 0 16px 34px rgba(20, 24, 32, 0.14);
  outline: 0;
  transform: translateY(-1px);
}

.generate-button:active:not(:disabled) {
  transform: translateY(0);
}

.generate-button:disabled {
  opacity: 0.56;
  cursor: not-allowed;
}

.spin {
  animation: studio-spin 1s linear infinite;
}

@keyframes studio-spin {
  to { transform: rotate(360deg); }
}

.status-pill {
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 5px 9px;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  font-size: 11px;
  font-weight: 820;
}

.status-pill.sandbox {
  color: var(--ds-warning);
  background: var(--ds-warning-soft);
}

.result-grid,
.model-grid,
.prompt-grid {
  display: grid;
  gap: 12px;
}

.result-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-content: start;
}

.result-grid:has(.result-card:only-child) {
  max-width: 560px;
  grid-template-columns: minmax(0, 1fr);
  justify-self: center;
  width: 100%;
}

.result-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-bg-soft);
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.result-card:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 22%, var(--ds-border));
  box-shadow: 0 16px 38px rgba(28, 24, 18, 0.08);
  transform: translateY(-2px);
}

.result-card img {
  width: 100%;
  aspect-ratio: 4 / 3;
  object-fit: cover;
  display: block;
}

.result-card__actions {
  justify-content: center;
  padding: 9px;
}

.preview-empty {
  min-height: 560px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-card);
  color: var(--ds-muted);
  background: var(--ds-bg-soft);
}

.preview-empty strong {
  color: var(--ds-heading);
}

.task-progress {
  margin-top: 14px;
}

.task-progress__bar {
  height: 7px;
  overflow: hidden;
  border-radius: 999px;
  background: var(--ds-surface-2);
}

.task-progress__bar span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--ds-accent), var(--ds-accent-strong));
  transition: width var(--ds-motion-slow) var(--ds-ease);
}

.task-progress p {
  margin: 8px 0 0;
  color: var(--ds-muted);
  font-size: 12px;
}

.model-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.model-card,
.prompt-card,
.context-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-bg-soft);
  padding: 14px;
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    background var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.model-card:hover,
.prompt-card:hover,
.context-card:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 20%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg-soft));
  box-shadow: 0 12px 28px rgba(28, 24, 18, 0.055);
}

.model-card__top span {
  width: 34px;
  height: 34px;
  display: inline-grid;
  place-items: center;
  border-radius: 8px;
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
}

.model-card p,
.prompt-card p {
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.65;
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 10px 0;
}

.tag-row span {
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 4px 8px;
  color: var(--ds-muted);
  font-size: 11px;
  font-weight: 720;
}

.prompt-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.prompt-card {
  display: grid;
  align-content: space-between;
  min-height: 230px;
}

.prompt-card h3 {
  margin: 6px 0 0;
  color: var(--ds-heading);
}

.prompt-card > div > span {
  color: var(--ds-accent);
  font-size: 12px;
  font-weight: 820;
}

.studio-table {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  overflow: hidden;
  background: var(--ds-bg-soft);
}

.studio-table__row {
  display: grid;
  grid-template-columns: 1.2fr 0.7fr 0.7fr 0.8fr 0.7fr;
  gap: 12px;
  align-items: center;
  min-height: 52px;
  border-bottom: 1px solid var(--ds-border);
  padding: 12px 14px;
  color: var(--ds-muted);
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}

.studio-table__row:last-child {
  border-bottom: 0;
}

.studio-table__row.head {
  min-height: 42px;
  color: var(--ds-heading);
  font-size: 12px;
  font-weight: 820;
  background: var(--ds-surface);
}

.table-footnote {
  margin: 0;
  padding: 12px 14px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 650;
  background: var(--ds-surface);
}

.icon-btn,
.px-btn.mini,
.px-btn-ghost.mini {
  min-height: 32px;
  padding: 0 10px;
  border-radius: 8px;
  font-size: 12px;
}

.icon-btn {
  width: 32px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-text);
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.icon-btn:hover,
.icon-btn:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 34%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 8%, var(--ds-surface));
  color: var(--ds-heading);
  outline: 0;
}

.studio-context {
  position: sticky;
  top: 18px;
  display: grid;
  gap: 12px;
  border: 0;
  background: transparent;
  box-shadow: none;
}

.context-card {
  display: grid;
  gap: 10px;
}

.context-card__head {
  justify-content: start;
  color: var(--ds-heading);
}

.context-prompt,
.mini-task {
  display: grid;
  gap: 2px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 10px;
  background: var(--ds-surface);
  text-align: left;
}

.context-prompt {
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.context-prompt:hover,
.context-prompt:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
  background: var(--ds-surface);
  outline: 0;
  transform: translateX(2px);
}

.context-prompt.empty {
  color: var(--ds-muted);
}

.context-muted {
  margin: 0;
}

@media (max-width: 1320px) {
  .studio-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .studio-context {
    position: relative;
    top: auto;
    grid-column: auto;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .model-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .studio-head,
  .studio-grid,
  .tool-workspace,
  .prompt-grid,
  .model-grid,
  .field-grid,
  .studio-context {
    grid-template-columns: 1fr;
    grid-template-areas: none;
  }

  .input-panel,
  .parameter-workbench,
  .preview-panel {
    grid-area: auto;
  }
}

/* ===== 工作台 generate 视图（Figma 2 栏）===== */
.ws-studio {
  display: grid;
  grid-template-columns: minmax(320px, 360px) minmax(0, 1fr);
  gap: 20px;
  align-items: stretch;
  min-height: clamp(600px, calc(100vh - 220px), 940px);
  min-width: 0;
}

.ws-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  border: 1px solid color-mix(in srgb, var(--ds-border) 88%, var(--ds-surface));
  border-radius: var(--ds-radius-card);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 99%, transparent), color-mix(in srgb, var(--ds-surface) 88%, var(--ds-bg-soft)));
  box-shadow: 0 18px 42px color-mix(in srgb, var(--ds-heading) 6%, transparent);
  overflow: hidden;
}

.ws-controls__scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: grid;
  align-content: start;
  gap: 18px;
  padding: 20px;
}

.ws-field { display: grid; gap: 8px; }

.ws-flabel {
  color: var(--ds-muted);
  font-size: 11px;
  font-weight: 820;
  letter-spacing: .08em;
  text-transform: uppercase;
}

.ws-flabel-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.ws-charcount {
  justify-self: end;
  color: var(--ds-subtle);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.ws-charcount.is-warn { color: var(--ds-accent); font-weight: 600; }

.ws-textarea,
.ws-input,
.ws-select {
  width: 100%;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: color-mix(in srgb, var(--ds-surface) 76%, var(--ds-bg-soft));
  color: var(--ds-text);
  outline: 0;
  font: inherit;
  font-weight: 600;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), box-shadow var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease);
}

.ws-input,
.ws-select { min-height: 40px; padding: 0 12px; }

.ws-textarea {
  min-height: 156px;
  padding: 14px 15px;
  line-height: 1.7;
  resize: vertical;
}

:global(html body .ws-controls .ws-textarea) {
  min-height: 156px !important;
  padding: 14px 15px !important;
  line-height: 1.7 !important;
}

:global(html body .ws-controls .ws-input),
:global(html body .ws-controls .ws-select) {
  min-height: 40px !important;
  padding: 0 12px !important;
}

.ws-textarea:focus,
.ws-input:focus,
.ws-select:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border));
  background: var(--ds-surface);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}

.ws-textarea:hover,
.ws-input:hover,
.ws-select:hover {
  border-color: var(--ds-border-strong);
}

.ws-field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.ws-upload {
  display: grid;
  place-items: center;
  gap: 4px;
  min-height: 104px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-card);
  padding: 16px;
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 82%, var(--ds-bg-soft)), var(--ds-bg-soft));
  color: var(--ds-muted);
  text-align: center;
  cursor: pointer;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.ws-upload input { display: none; }
.ws-upload strong { color: var(--ds-heading); font-size: 13px; }
.ws-upload span { font-size: 11px; line-height: 1.4; }
.ws-upload:hover { border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); color: var(--ds-heading); }
.ws-upload.active { border-style: solid; color: var(--ds-accent); background: var(--ds-accent-soft); }

.ws-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.ws-chips button {
  min-height: 28px;
  padding: 0 10px;
  border: 0;
  border-radius: 8px;
  background: color-mix(in srgb, var(--ds-surface) 72%, var(--ds-bg-soft));
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease), box-shadow var(--ds-motion-fast) var(--ds-ease);
}
.ws-chips button:hover { color: var(--ds-heading); background: var(--ds-surface-2); }
.ws-chips button.active {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ds-accent) 22%, transparent);
}

.ws-models { display: grid; gap: 8px; }
.ws-model {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  text-align: left;
  padding: 10px 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  cursor: pointer;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease);
}
.ws-model:hover { border-color: var(--ds-border-strong); }
.ws-model.active { border-color: color-mix(in srgb, var(--ds-accent) 55%, var(--ds-border)); background: var(--ds-accent-soft); }
.ws-model__info { display: grid; gap: 2px; min-width: 0; }
.ws-model__info strong { color: var(--ds-heading); font-size: 13px; }
.ws-model.active .ws-model__info strong { color: var(--ds-accent-strong); }
.ws-model__info small { color: var(--ds-muted); font-size: 11px; }
.ws-model__credit {
  flex: 0 0 auto;
  font-size: 11px;
  font-weight: 700;
  color: var(--ds-muted);
  background: var(--ds-surface-2);
  border-radius: 999px;
  padding: 3px 9px;
}

.ws-segrow { display: flex; gap: 8px; flex-wrap: wrap; }
.ws-segrow button {
  flex: 1;
  min-width: 48px;
  min-height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: color-mix(in srgb, var(--ds-surface) 82%, var(--ds-bg-soft));
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 720;
  cursor: pointer;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.ws-segrow button:hover { color: var(--ds-heading); border-color: var(--ds-border-strong); }
.ws-segrow button.active {
  border-color: color-mix(in srgb, var(--ds-accent) 55%, var(--ds-border));
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ds-accent) 12%, transparent);
}

.ws-adv-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: transparent;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
  cursor: pointer;
  padding: 2px 0;
}
.ws-adv-toggle:hover { color: var(--ds-heading); }
.ws-adv-caret { transition: transform var(--ds-motion-slow) var(--ds-ease); }
.ws-adv-caret.open { transform: rotate(90deg); }
/* 「更多设置」折叠：grid-template-rows 0fr↔1fr 过渡，替代瞬时显隐 */
.ws-adv-reveal {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 200ms var(--ds-ease);
}
.ws-adv-reveal.is-open { grid-template-rows: 1fr; }
.ws-adv { display: grid; gap: 12px; overflow: hidden; min-height: 0; }
.ws-slider { display: grid; gap: 6px; }
.ws-slider__top { display: flex; justify-content: space-between; font-size: 12px; color: var(--ds-muted); }
.ws-slider__top strong { color: var(--ds-heading); }
.ws-slider input[type='range'] { width: 100%; accent-color: var(--ds-accent); }

.ws-muted { color: var(--ds-muted); font-size: 12px; }

.ws-controls__foot {
  border-top: 1px solid var(--ds-border);
  background: color-mix(in srgb, var(--ds-surface) 92%, transparent);
  padding: 14px 16px;
  display: grid;
  gap: 10px;
}
.ws-foot-row { display: flex; align-items: center; justify-content: space-between; font-size: 13px; }
.ws-foot-row span { color: var(--ds-muted); }
.ws-foot-row strong { color: var(--ds-accent-strong); font-size: 15px; font-variant-numeric: tabular-nums; }
.ws-generate {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 46px;
  border: 0;
  border-radius: var(--ds-radius-control);
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-size: 14px;
  font-weight: 820;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), box-shadow var(--ds-motion-fast) var(--ds-ease), opacity var(--ds-motion-fast) var(--ds-ease);
}
.ws-generate:hover:not(:disabled),
.ws-generate:focus-visible:not(:disabled) {
  background: var(--ds-primary-hover);
  box-shadow: var(--ds-shadow-lg);
  outline: 0;
}
.ws-generate:disabled { opacity: .55; cursor: not-allowed; }

/* 主操作闭环：提示词正下方的行业/数量 + 预计消耗 + 生成按钮 */
.ws-primary {
  display: grid;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-bg-soft);
}
.ws-primary .ws-foot-row { margin-top: 2px; }

/* 新手 / 专业模式分段控件 */
.ws-mode {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.ws-mode__seg {
  display: inline-flex;
  gap: 3px;
  padding: 3px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
}
.ws-mode__seg button {
  min-height: 28px;
  padding: 0 14px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 780;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.ws-mode__seg button.active {
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

/* 字段帮助图标（title 大白话提示） */
.ws-help { color: var(--ds-subtle); cursor: help; flex: 0 0 auto; }
.ws-help:hover { color: var(--ds-accent); }

/* 模型「适合场景」小标签 */
.ws-model__use {
  display: inline-block;
  width: fit-content;
  margin-top: 2px;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  font-size: 10px;
  font-weight: 760;
}

/* 空状态快速开始预设卡 */
.ws-presets {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
  max-width: 460px;
  margin-top: 14px;
}
.ws-preset {
  display: grid;
  gap: 3px;
  padding: 12px 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  text-align: center;
  cursor: pointer;
  transition: border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease), transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}
.ws-preset:hover,
.ws-preset:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 36%, var(--ds-border));
  background: var(--ds-surface);
  outline: 0;
  transform: translateY(-2px);
  box-shadow: var(--ds-shadow-lg);
}
.ws-preset strong { color: var(--ds-heading); font-size: 13px; }
.ws-preset small { color: var(--ds-muted); font-size: 11px; line-height: 1.4; }

@media (max-width: 1080px) {
  .ws-presets { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 560px) {
  .ws-presets { grid-template-columns: 1fr; }
}

.ws-results__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 56px;
  padding: 0 18px;
  border-bottom: 1px solid var(--ds-border);
  background: color-mix(in srgb, var(--ds-surface) 88%, var(--ds-bg-soft));
}
.ws-results__title { display: flex; align-items: baseline; gap: 6px; color: var(--ds-muted); font-size: 13px; }
.ws-results__title strong { color: var(--ds-heading); font-weight: 760; }
.ws-results__meta {
  flex: 1;
  min-width: 0;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.ws-results__meta span {
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 4px 9px;
  background: var(--ds-surface);
  color: var(--ds-muted);
  font-size: 11px;
  font-weight: 680;
}
.ws-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-muted);
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.ws-icon:hover:not(:disabled) { background: var(--ds-surface-2); color: var(--ds-heading); }
.ws-icon:disabled { opacity: .5; cursor: not-allowed; }

.ws-results__body {
  flex: 1;
  min-height: 320px;
  padding: 20px;
  overflow-y: auto;
  background:
    radial-gradient(circle at 50% 0%, color-mix(in srgb, var(--ds-accent) 5%, transparent), transparent 36%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-bg-soft) 74%, transparent), transparent 48%);
}

.ws-state {
  height: 100%;
  min-height: 300px;
  display: grid;
  align-content: center;
  justify-items: center;
  gap: 8px;
  text-align: center;
  padding: 22px;
}
.ws-state__icon {
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  border-radius: var(--ds-radius-card);
  background: color-mix(in srgb, var(--ds-surface) 72%, var(--ds-bg-soft));
  color: var(--ds-muted);
  border: 1px solid var(--ds-border);
}
.ws-state__icon.is-active { background: var(--ds-accent-soft); color: var(--ds-accent); }
.ws-state strong { color: var(--ds-heading); font-size: 15px; }
.ws-state span { color: var(--ds-muted); font-size: 13px; max-width: 280px; line-height: 1.6; }
.ws-progress {
  width: 200px;
  height: 6px;
  margin-top: 6px;
  border-radius: 999px;
  background: var(--ds-surface-2);
  overflow: hidden;
}
.ws-progress span { display: block; height: 100%; border-radius: 999px; background: var(--ds-accent); transition: width var(--ds-motion-slow) var(--ds-ease); }

/* 无真实进度时的不确定态：滑动光带（animation 实现，受全局 prefers-reduced-motion 毯子降级） */
.ws-progress.is-indeterminate span {
  width: 40%;
  animation: ws-indeterminate 1.4s var(--ds-ease) infinite;
}

@keyframes ws-indeterminate {
  from { transform: translateX(-110%); }
  to { transform: translateX(260%); }
}

/* 任务结局卡片：失败 / 已取消 / 超时 */
.ws-state__icon.is-failed {
  border-color: color-mix(in srgb, var(--ds-danger) 32%, var(--ds-border));
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.ws-state__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 10px;
}

.ws-state .ws-refund {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid color-mix(in srgb, var(--ds-success) 30%, var(--ds-border));
  border-radius: 999px;
  padding: 4px 10px;
  background: var(--ds-success-soft);
  color: var(--ds-success);
  font-size: 12px;
  font-weight: 720;
}

/* 文字工作台结果 */
.ws-textout { display: flex; flex-direction: column; gap: 12px; height: 100%; min-height: 300px; }
.ws-textout__body {
  flex: 1;
  margin: 0;
  padding: 16px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
  font: 14px/1.75 var(--ds-font-sans, inherit);
  white-space: pre-wrap;
  word-break: break-word;
  overflow-y: auto;
}
.ws-textout__foot, .ws-webout__foot { display: flex; gap: 10px; flex-wrap: wrap; }

/* 一句话建站结果 */
.ws-webout { display: flex; flex-direction: column; gap: 12px; height: 100%; min-height: 320px; }
.ws-webout__bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-2);
}
.ws-webout__url { flex: 1; min-width: 0; font-size: 12px; color: var(--ds-muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ws-webout__frame {
  flex: 1;
  width: 100%;
  min-height: 360px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: #fff;
}

/* 结果密度：单张全宽大图，多张最多 2 列且加大单图尺寸，避免挤成小图 */
.ws-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(min(100%, 340px), 1fr));
  gap: 18px;
  justify-content: center;
}

/* 375px 下 340px×2 会横向溢出，窄屏收为单列 */
@media (max-width: 760px) {
  .ws-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
.ws-grid.is-single {
  grid-template-columns: minmax(0, 1fr);
}
.ws-grid.is-single .ws-result {
  aspect-ratio: auto;
  max-height: 640px;
}
.ws-grid.is-single .ws-result img,
.ws-grid.is-single .ws-result__video {
  height: auto;
  max-height: 640px;
  object-fit: contain;
}
.ws-result {
  position: relative;
  aspect-ratio: 1 / 1;
  border: 1px solid color-mix(in srgb, var(--ds-border) 82%, var(--ds-surface));
  border-radius: var(--ds-radius-card);
  overflow: hidden;
  background: color-mix(in srgb, var(--ds-surface) 68%, var(--ds-bg-soft));
  box-shadow: 0 14px 34px color-mix(in srgb, var(--ds-heading) 7%, transparent);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.ws-result:hover {
  transform: translateY(-2px);
  box-shadow: var(--ds-shadow-lg);
}
.ws-result img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform var(--ds-motion) var(--ds-ease); }
.ws-result:hover img { transform: scale(1.012); }
.ws-result__video { width: 100%; height: 100%; object-fit: cover; display: block; background: #000; }
.ws-result__hover {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: rgba(0, 0, 0, .42);
  opacity: 0;
  transition: opacity var(--ds-motion-fast) var(--ds-ease);
}
.ws-result:hover .ws-result__hover { opacity: 1; }
.ws-rbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border: 0;
  border-radius: 10px;
  background: rgba(255, 255, 255, .2);
  color: #fff;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}
.ws-rbtn:hover { background: rgba(255, 255, 255, .32); }
.ws-result__idx {
  position: absolute;
  bottom: 8px;
  left: 8px;
  font-size: 11px;
  color: rgba(255, 255, 255, .85);
  background: rgba(0, 0, 0, .42);
  padding: 2px 8px;
  border-radius: 999px;
  backdrop-filter: blur(4px);
}

.ws-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 20px 18px;
  flex-wrap: wrap;
}
.ws-actions__end { margin-left: auto; }

.ws-recent {
  border-top: 1px solid var(--ds-border);
  background: color-mix(in srgb, var(--ds-surface) 84%, transparent);
}
.ws-recent__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 18px 6px;
}
.ws-recent__head span { color: var(--ds-muted); font-size: 11px; font-weight: 820; letter-spacing: .08em; text-transform: uppercase; }
.ws-recent__head a { color: var(--ds-accent); font-size: 12px; font-weight: 720; text-decoration: none; }
.ws-recent__head a:hover { text-decoration: underline; }
.ws-recent__list { padding: 0 18px 16px; display: grid; }
.ws-task {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid var(--ds-border);
}
.ws-task:last-child { border-bottom: 0; }
.ws-dot { flex: 0 0 auto; width: 8px; height: 8px; border-radius: 999px; background: var(--ds-muted); }
.ws-dot.is-done { background: var(--ds-success); }
.ws-dot.is-running { background: var(--ds-accent); animation: ws-pulse 1.6s ease-in-out infinite; }
.ws-dot.is-failed { background: var(--ds-danger); }
.ws-task__name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--ds-text); font-size: 13px; }
.ws-task__meta { flex: 0 0 auto; color: var(--ds-muted); font-size: 12px; }
@keyframes ws-pulse { 0%, 100% { opacity: 1; } 50% { opacity: .4; } }

@media (max-width: 1080px) {
  .ws-studio { grid-template-columns: 1fr; min-height: 0; }
}

/* 触屏设备（无 hover）：常显结果操作、放大图标按钮可点区域，保证手机端可用 */
@media (hover: none) {
  .ws-result__hover { opacity: 1; background: linear-gradient(180deg, transparent 45%, rgba(0, 0, 0, .6)); align-items: flex-end; padding-bottom: 10px; }
  .ws-icon, .icon-btn { min-width: 40px; min-height: 40px; }
}
</style>
