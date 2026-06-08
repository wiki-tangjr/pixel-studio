<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="充值购买"
    :title="siteTitle"
    variant="user"
  >
    <div class="bl">
      <!-- Header -->
      <div class="bl-head">
        <div>
          <h1>充值购买</h1>
          <p>选择适合你的套餐，或按需购买{{ planUnit }}</p>
        </div>
        <button class="bl-ghost" type="button" @click="load">
          <RefreshCw :size="15" aria-hidden="true" />刷新账单
        </button>
      </div>

      <!-- Current balance -->
      <div class="bl-balance">
        <div>
          <div class="bl-balance__label">当前余额</div>
          <div class="bl-balance__value">{{ formatPoints(wallet.balance) }} <span>{{ planUnit }}</span></div>
          <p>可用于创作、修复和放大。</p>
        </div>
        <div class="bl-balance__meta">
          <div><strong>{{ orders.length }}</strong><span>累计订单</span></div>
          <div><strong>{{ transactions.length }}</strong><span>积分流水</span></div>
        </div>
        <NuxtLink to="/orders" class="bl-balance__link">
          <Wallet :size="16" aria-hidden="true" />查看订单
        </NuxtLink>
      </div>

      <!-- Tabs -->
      <div class="bl-tabs">
        <button v-for="t in billingTabs" :key="t.key" type="button" :class="{ active: billingTab === t.key }" @click="billingTab = t.key">{{ t.label }}</button>
      </div>

      <!-- 订阅套餐 -->
      <template v-if="billingTab === 'plan'">
        <div class="bl-plans" role="radiogroup" aria-label="订阅套餐">
          <div
            v-for="plan in subscriptionTiers"
            :key="plan.id"
            class="bl-plan"
            role="radio"
            :aria-checked="selectedTier === plan.id"
            :aria-label="plan.name"
            tabindex="0"
            :class="{ recommended: plan.recommended, active: selectedTier === plan.id }"
            @click="selectedTier = plan.id"
            @keydown.enter.prevent="selectedTier = plan.id"
            @keydown.space.prevent="selectedTier = plan.id"
          >
            <span v-if="plan.recommended" class="bl-plan__badge">最受欢迎</span>
            <div class="bl-plan__top">
              <div>
                <div class="bl-plan__name">{{ plan.name }}</div>
                <div class="bl-plan__price"><strong>¥{{ plan.price }}</strong><small>/月</small></div>
                <div v-if="plan.originalPrice" class="bl-plan__original">¥{{ plan.originalPrice }}/月</div>
              </div>
              <span class="bl-radio" :class="{ on: selectedTier === plan.id || plan.recommended }">
                <span v-if="selectedTier === plan.id" />
              </span>
            </div>
            <div class="bl-plan__credits">{{ plan.credits.toLocaleString() }} {{ planUnit }}/月</div>
            <ul>
              <li v-for="f in plan.features" :key="f"><Check :size="15" class="bl-ok" aria-hidden="true" />{{ f }}</li>
              <li v-for="f in plan.notIncluded" :key="f" class="muted"><span class="bl-dash">—</span>{{ f }}</li>
            </ul>
          </div>
        </div>

        <div class="bl-pay">
          <h3>支付方式</h3>
          <div class="bl-methods">
            <button
              v-for="provider in payMethods"
              :key="provider.id"
              type="button"
              :class="{ active: form.provider_id === provider.id }"
              @click="form.provider_id = provider.id"
            >
              <CreditCard :size="16" aria-hidden="true" />{{ provider.name }}
            </button>
            <p v-if="!payMethods.length" class="bl-muted">暂无可用支付渠道，请联系管理员开启。</p>
          </div>
          <div class="bl-pay__foot">
            <div>
              <div class="bl-muted">{{ currentTier?.name }} · 充值 {{ currentTier?.price }} 元</div>
              <div class="bl-pay__total">¥{{ currentTier?.price }}</div>
            </div>
            <button class="bl-primary" type="button" :disabled="submitting" @click="subscribe">
              <LoaderCircle v-if="submitting" :size="16" class="spin" aria-hidden="true" />
              <CreditCard v-else :size="16" aria-hidden="true" />
              {{ submitting ? '创建中…' : '立即订阅' }}
            </button>
          </div>
        </div>

        <div class="bl-compare">
          <h3>套餐权益对比</h3>
          <div class="bl-compare__table">
            <table>
              <thead>
                <tr><th>权益</th><th v-for="p in subscriptionTiers" :key="p.id">{{ p.name }}</th></tr>
              </thead>
              <tbody>
                <tr v-for="row in comparisonRows" :key="row[0]">
                  <td class="bl-muted">{{ row[0] }}</td>
                  <td v-for="(val, i) in row.slice(1)" :key="i" :class="cellClass(val)">{{ val }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>

      <!-- 购买积分 -->
      <template v-else>
        <div class="bl-packs">
          <button
            v-for="plan in plans"
            :key="plan.amount"
            type="button"
            class="bl-pack"
            :class="{ active: form.amount === plan.amount, recommended: isRecommended(plan) }"
            @click="selectPlan(plan)"
          >
            <span v-if="isRecommended(plan)" class="bl-pack__tag">推荐</span>
            <div class="bl-pack__credits">{{ Number(plan.credits).toLocaleString() }}</div>
            <div class="bl-pack__unit">{{ planUnit }}</div>
            <div class="bl-pack__price">¥{{ plan.amount }}</div>
            <div class="bl-pack__per">{{ plan.label }}</div>
          </button>
          <p v-if="!plans.length" class="bl-muted">暂无积分套餐。</p>
        </div>

        <div class="bl-pay">
          <h3>支付方式</h3>
          <div class="bl-methods">
            <button
              v-for="provider in payMethods"
              :key="provider.id"
              type="button"
              :class="{ active: form.provider_id === provider.id }"
              @click="form.provider_id = provider.id"
            >
              <CreditCard :size="16" aria-hidden="true" />{{ provider.name }}
            </button>
            <p v-if="!payMethods.length" class="bl-muted">暂无可用支付渠道，请联系管理员开启。</p>
          </div>

          <div class="bl-amount">
            <label>自定义金额</label>
            <input v-model.number="form.amount" type="number" step="1" min="1" aria-label="自定义充值金额" />
            <span class="bl-muted">元</span>
          </div>

          <div class="bl-pay__foot">
            <div>
              <div class="bl-muted">{{ statusText }}</div>
              <div class="bl-pay__total">¥{{ form.amount || 0 }}</div>
            </div>
            <button class="bl-primary" type="button" :disabled="submitting" @click="createOrder">
              <LoaderCircle v-if="submitting" :size="16" class="spin" aria-hidden="true" />
              <CreditCard v-else :size="16" aria-hidden="true" />
              {{ submitting ? '创建中…' : '立即购买' }}
            </button>
          </div>
          <p class="bl-note">积分充值后立即到账，永不过期。创建订单后可在「订单」页完成沙箱支付。</p>
        </div>
      </template>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { LoaderCircle, RefreshCw, CreditCard, Wallet, Check } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const router = useRouter()

const siteLogo = computed(() => operations.value.logo_url || '/brand/pixel-workshop-logo.svg')
const siteTitle = computed(() => operations.value.app_name || '像素工坊')
const wallet = ref<any>({ balance: 0, currency: 'CNY' })
const operations = ref<any>({ app_name: '像素工坊', logo_url: '/brand/pixel-workshop-logo.svg', payment: { providers: [] }, billing: { min_recharge_amount: 10 } })
const orders = ref<any[]>([])
const plans = ref<any[]>([])
const transactions = ref<any[]>([])
const statusText = ref('选择套餐或填写金额后创建订单。')
const submitting = ref(false)

// 推荐套餐：优先用后台标记的 popular，否则默认推荐中间档（引导转化）
const recommendedAmount = computed(() => {
  const list = plans.value
  if (!list.length) return null
  const flagged = list.find((p: any) => p.popular)
  if (flagged) return flagged.amount
  return list[Math.floor(list.length / 2)].amount
})
const isRecommended = (plan: any) => Boolean(plan.popular) || plan.amount === recommendedAmount.value

const billingTab = ref<'plan' | 'credits'>('credits')
const billingTabs = [
  { key: 'plan' as const, label: '订阅套餐' },
  { key: 'credits' as const, label: '购买积分' }
]
const selectedTier = ref('pro')

const form = reactive({ provider_id: 'yipay', amount: 10 })

const enabledProviders = computed(() => (operations.value.payment?.providers || []).filter((p: any) => p.enabled))
const payMethods = computed(() => enabledProviders.value.length ? enabledProviders.value : [{ id: 'yipay', name: '在线支付' }])
const planUnit = computed(() => operations.value.billing?.credit_unit_name || '积分')

const subscriptionTiers = [
  { id: 'starter', name: '入门版', price: 99, originalPrice: null as number | null, credits: 500, recommended: false, features: ['500 积分/月', '基础模型', '标清生成（1024px）', '个人使用授权', '邮件支持', '3 个项目空间'], notIncluded: ['高清模型', '商业授权', 'API 接入', '优先支持'] },
  { id: 'pro', name: '专业版', price: 299, originalPrice: 399, credits: 2000, recommended: true, features: ['2,000 积分/月', '全部模型', '高清生成（2048px）', '商业授权', '优先客服支持', '无限项目空间', 'API 接入', '批量生成'], notIncluded: ['专属客服', '私有部署'] },
  { id: 'enterprise', name: '企业版', price: 999, originalPrice: null as number | null, credits: 10000, recommended: false, features: ['10,000 积分/月', '专属定制模型', '超高清生成（4K）', '完整商业授权', '专属客服经理', 'API 接入（无限）', '私有部署选项', 'SLA 99.9% 保障'], notIncluded: [] }
]
const currentTier = computed(() => subscriptionTiers.find((t) => t.id === selectedTier.value) || subscriptionTiers[1])

const comparisonRows: string[][] = [
  ['月积分', '500', '2,000', '10,000'],
  ['支持模型', '基础', '全部', '专属'],
  ['最大分辨率', '1024px', '2048px', '4096px'],
  ['商业授权', '×', '✓', '✓'],
  ['API 接入', '×', '✓', '✓'],
  ['私有部署', '×', '×', '✓'],
  ['客服支持', '邮件', '优先', '专属']
]

function cellClass(val: string) {
  if (val === '×') return 'bl-x'
  if (val === '✓') return 'bl-ok-cell'
  return ''
}

function formatPoints(value: number | string) {
  const n = Number(value) || 0
  return n.toLocaleString('zh-CN', { maximumFractionDigits: 1 })
}

onMounted(load)

watch(enabledProviders, (providers) => {
  if (providers.length > 0 && !providers.some((item: any) => item.id === form.provider_id)) form.provider_id = providers[0].id
})

async function load() {
  const [walletResponse, configResponse, ordersResponse, plansResponse, txnResponse] = await Promise.all([
    apiFetch<any>('/api/me/wallet'),
    apiFetch<any>('/api/public/config'),
    apiFetch<any>('/api/me/recharge-orders'),
    apiFetch<any>('/api/payment/plans'),
    apiFetch<any>('/api/wallet/transactions')
  ])
  wallet.value = walletResponse.data || wallet.value
  operations.value = {
    app_name: configResponse.data?.app_name || '像素工坊',
    logo_url: configResponse.data?.logo_url || '/brand/pixel-workshop-logo.svg',
    ...(configResponse.data?.operations_settings || operations.value)
  }
  orders.value = ordersResponse.data || []
  plans.value = plansResponse.data?.plans || []
  transactions.value = txnResponse.data || []
  form.amount = operations.value.billing?.min_recharge_amount || 10
  if (enabledProviders.value.length > 0) form.provider_id = enabledProviders.value[0].id
}

async function createOrder() {
  const minAmount = Number(operations.value.billing?.min_recharge_amount || 1)
  if (!enabledProviders.value.length) { notifyWarning('暂无可用支付渠道', '请联系管理员开启支付方式。'); return }
  if (!form.amount || form.amount < minAmount) { notifyWarning('金额过低', `最低充值金额为 ${minAmount} 元。`); return }
  submitting.value = true
  try {
    const response = await apiFetch<any>('/api/me/recharge-orders', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form })
    statusText.value = `订单已创建：${response.data?.order_no || ''}`
    notifySuccess('订单已创建', '请到「订单」页完成支付。')
    await load()
    router.push('/orders')
  } finally {
    submitting.value = false
  }
}

function subscribe() {
  form.amount = currentTier.value?.price || form.amount
  createOrder()
}

function selectPlan(plan: any) {
  form.amount = plan.amount
}
</script>

<style scoped>
.bl { max-width: 1040px; }

.bl-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.bl-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.bl-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.bl-ghost {
  display: inline-flex; align-items: center; gap: 7px; min-height: 38px; padding: 0 14px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease;
}
.bl-ghost:hover { background: var(--ds-surface-2); border-color: var(--ds-border-strong); }

/* Balance */
.bl-balance {
  display: flex; align-items: center; gap: 28px; flex-wrap: wrap;
  padding: 22px 24px; margin-bottom: 22px;
  border: 1px solid color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
  border-radius: var(--ds-radius-card);
  background: var(--ds-accent-soft);
}
.bl-balance__label { color: var(--ds-muted); font-size: 13px; margin-bottom: 4px; }
.bl-balance__value { color: var(--ds-accent-strong); font-size: 34px; font-weight: 800; line-height: 1; font-variant-numeric: tabular-nums; }
.bl-pack__credits, .bl-pack__price, .bl-pay__total { font-variant-numeric: tabular-nums; }
.bl-balance__value span { font-size: 16px; font-weight: 500; color: var(--ds-muted); }
.bl-balance > div:first-child p { margin: 8px 0 0; color: var(--ds-muted); font-size: 12px; }
.bl-balance__meta { display: flex; gap: 28px; margin-left: auto; }
.bl-balance__meta strong { display: block; color: var(--ds-heading); font-size: 22px; font-weight: 800; }
.bl-balance__meta span { color: var(--ds-muted); font-size: 12px; }
.bl-balance__link {
  display: inline-flex; align-items: center; gap: 6px; color: var(--ds-accent); font-size: 13px; font-weight: 720; text-decoration: none;
}
.bl-balance__link:hover { text-decoration: underline; }

/* Tabs */
.bl-tabs { display: flex; gap: 2px; border-bottom: 1px solid var(--ds-border); margin-bottom: 24px; }
.bl-tabs button {
  position: relative; padding: 10px 16px; border: 0; background: transparent;
  color: var(--ds-muted); font-size: 14px; font-weight: 720; cursor: pointer; transition: color 160ms ease;
}
.bl-tabs button::after { content: ''; position: absolute; left: 0; right: 0; bottom: -1px; height: 2px; background: transparent; transition: background 160ms ease; }
.bl-tabs button:hover { color: var(--ds-heading); }
.bl-tabs button.active { color: var(--ds-accent-strong); }
.bl-tabs button.active::after { background: var(--ds-accent); }

/* Subscription plans */
.bl-plans { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; margin-bottom: 24px; }
.bl-plan {
  position: relative; padding: 22px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card);
  background: var(--ds-surface); cursor: pointer; transition: border-color 180ms ease, box-shadow 180ms ease, transform 180ms ease;
}
.bl-plan:hover { transform: translateY(-2px); border-color: var(--ds-border-strong); }
.bl-plan.active { border-color: color-mix(in srgb, var(--ds-accent) 55%, var(--ds-border)); }
.bl-plan.recommended { border-color: color-mix(in srgb, var(--ds-accent) 55%, var(--ds-border)); box-shadow: 0 16px 40px color-mix(in srgb, var(--ds-accent) 16%, transparent); }
.bl-plan__badge { position: absolute; top: -12px; left: 50%; transform: translateX(-50%); background: var(--ds-accent); color: #fff; font-size: 12px; font-weight: 600; padding: 3px 14px; border-radius: 999px; white-space: nowrap; }
.bl-plan__top { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 14px; }
.bl-plan__name { color: var(--ds-muted); font-size: 13px; font-weight: 600; margin-bottom: 4px; }
.bl-plan__price { display: flex; align-items: flex-end; gap: 3px; }
.bl-plan__price strong { color: var(--ds-heading); font-size: 26px; font-weight: 800; }
.bl-plan__price small { color: var(--ds-muted); font-size: 13px; margin-bottom: 3px; }
.bl-plan__original { color: var(--ds-subtle); font-size: 12px; text-decoration: line-through; margin-top: 2px; }
.bl-radio { display: inline-flex; align-items: center; justify-content: center; width: 20px; height: 20px; border: 2px solid var(--ds-border); border-radius: 999px; flex: 0 0 auto; margin-top: 3px; }
.bl-radio.on { border-color: var(--ds-accent); background: var(--ds-accent); }
.bl-radio span { width: 9px; height: 9px; border-radius: 999px; background: #fff; }
.bl-plan__credits { color: var(--ds-accent-strong); font-size: 13px; font-weight: 700; margin-bottom: 14px; }
.bl-plan ul { display: grid; gap: 9px; }
.bl-plan li { display: flex; align-items: flex-start; gap: 8px; color: var(--ds-text); font-size: 13px; line-height: 1.4; }
.bl-plan li.muted { color: var(--ds-subtle); }
.bl-ok { color: #16A34A; flex: 0 0 auto; margin-top: 1px; }
.bl-dash { width: 15px; text-align: center; color: var(--ds-subtle); flex: 0 0 auto; }

/* Credit packs */
.bl-packs { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 14px; margin-bottom: 24px; }
.bl-pack {
  position: relative; text-align: center; padding: 18px 12px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card); background: var(--ds-surface); cursor: pointer;
  transition: border-color 160ms ease, transform 160ms ease, background 160ms ease;
}
.bl-pack:hover { transform: translateY(-2px); border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); }
.bl-pack.active { border-color: color-mix(in srgb, var(--ds-accent) 55%, var(--ds-border)); background: var(--ds-accent-soft); }
.bl-pack.recommended { border-color: var(--ds-accent); box-shadow: 0 8px 22px color-mix(in srgb, var(--ds-accent) 18%, transparent); }
.bl-pack.recommended:not(.active) { background: color-mix(in srgb, var(--ds-accent-soft) 55%, var(--ds-surface)); }
.bl-pack__tag { position: absolute; top: -10px; left: 50%; transform: translateX(-50%); background: var(--ds-accent); color: #fff; font-size: 10px; padding: 2px 8px; border-radius: 999px; white-space: nowrap; }
.bl-pack__credits { color: var(--ds-heading); font-size: 24px; font-weight: 800; }
.bl-pack__unit { color: var(--ds-muted); font-size: 12px; margin-bottom: 10px; }
.bl-pack__price { color: var(--ds-heading); font-size: 17px; font-weight: 800; }
.bl-pack__per { color: var(--ds-muted); font-size: 12px; margin-top: 2px; }

/* Payment */
.bl-pay { padding: 22px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.bl-pay h3 { margin: 0 0 16px; color: var(--ds-heading); font-size: 15px; font-weight: 760; }
.bl-methods { display: flex; gap: 12px; margin-bottom: 18px; flex-wrap: wrap; }
.bl-methods button {
  flex: 1; min-width: 120px; display: inline-flex; align-items: center; justify-content: center; gap: 8px;
  min-height: 46px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  background: var(--ds-surface); color: var(--ds-muted); font-size: 14px; font-weight: 700; cursor: pointer;
  transition: border-color 160ms ease, background 160ms ease, color 160ms ease;
}
.bl-methods button:hover { color: var(--ds-heading); border-color: var(--ds-border-strong); }
.bl-methods button.active { border-color: color-mix(in srgb, var(--ds-accent) 50%, var(--ds-border)); background: var(--ds-accent-soft); color: var(--ds-heading); }
.bl-amount { display: flex; align-items: center; gap: 10px; margin-bottom: 18px; }
.bl-amount label { color: var(--ds-muted); font-size: 13px; font-weight: 700; }
.bl-amount input {
  width: 160px; min-height: 42px; padding: 0 12px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-heading); font-weight: 700; outline: 0;
}
.bl-amount input:focus { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.bl-pay__foot { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding-top: 16px; border-top: 1px solid var(--ds-border); }
.bl-pay__total { color: var(--ds-heading); font-size: 20px; font-weight: 800; margin-top: 2px; }
.bl-primary {
  display: inline-flex; align-items: center; gap: 8px; min-height: 44px; padding: 0 22px;
  border: 0; border-radius: var(--ds-radius-control); background: var(--ds-accent); color: #fff;
  font-size: 14px; font-weight: 800; cursor: pointer; transition: background 160ms ease, transform 160ms ease, box-shadow 160ms ease;
}
.bl-primary:hover:not(:disabled) { background: var(--ds-accent-strong); transform: translateY(-1px); box-shadow: 0 12px 26px color-mix(in srgb, var(--ds-accent) 36%, transparent); }
.bl-primary:disabled { opacity: .55; cursor: not-allowed; }
.bl-note { margin: 14px 0 0; color: var(--ds-subtle); font-size: 12px; }
.bl-muted { color: var(--ds-muted); font-size: 13px; }

/* Comparison */
.bl-compare { margin-top: 28px; }
.bl-compare h3 { margin: 0 0 16px; color: var(--ds-heading); font-size: 15px; font-weight: 760; }
.bl-compare__table { overflow: hidden; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.bl-compare table { width: 100%; border-collapse: collapse; font-size: 13px; }
.bl-compare thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.bl-compare th { padding: 12px 16px; text-align: center; color: var(--ds-heading); font-weight: 700; }
.bl-compare th:first-child { text-align: left; color: var(--ds-muted); }
.bl-compare td { padding: 11px 16px; text-align: center; color: var(--ds-text); border-bottom: 1px solid var(--ds-border); }
.bl-compare tbody tr:last-child td { border-bottom: 0; }
.bl-compare td:first-child { text-align: left; color: var(--ds-muted); }
.bl-x { color: var(--ds-subtle); }
.bl-ok-cell { color: #16A34A; }

.spin { animation: bl-spin 820ms linear infinite; }
@keyframes bl-spin { to { transform: rotate(360deg); } }

@media (max-width: 1040px) {
  .bl-plans { grid-template-columns: 1fr; }
  .bl-packs { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .bl-balance { gap: 16px; }
  .bl-balance__meta { margin-left: 0; }
}
</style>
