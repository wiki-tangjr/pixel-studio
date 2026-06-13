/**
 * 人机校验（本地数学题）：对接后端
 *   GET  /api/auth/captcha/config  -> { enabled, type, challenge_id, prompt, hint }
 *   POST /api/auth/captcha/verify  -> { verified, captcha_token }
 * 替代原先的 window.prompt 原生弹窗（2026-06 审查整改）。
 */
export function useCaptchaChallenge() {
  const { apiFetch } = useApiClient()

  const captchaToken = ref('')
  const captchaLoading = ref(false)
  const captchaChallenge = ref<{ challenge_id: string; prompt: string; hint?: string } | null>(null)
  const captchaAnswer = ref('')
  const captchaError = ref('')

  async function loadCaptcha() {
    captchaLoading.value = true
    captchaError.value = ''
    try {
      const config = await apiFetch<any>('/api/auth/captcha/config', { toast: false })
      captchaChallenge.value = config.data || null
      captchaAnswer.value = ''
    } catch (error: any) {
      // 网络层错误的 error.message 是原始 fetch 文本，不适合展示给用户
      captchaError.value = error?.data?.message || '校验题加载失败，请稍后重试'
    } finally {
      captchaLoading.value = false
    }
  }

  async function submitCaptcha() {
    if (!captchaChallenge.value || !captchaAnswer.value.trim()) return
    captchaLoading.value = true
    captchaError.value = ''
    try {
      const result = await apiFetch<any>('/api/auth/captcha/verify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: { challenge_id: captchaChallenge.value.challenge_id, answer: captchaAnswer.value.trim() },
        toast: false
      })
      captchaToken.value = result.data?.captcha_token || ''
      if (captchaToken.value) {
        captchaChallenge.value = null
        captchaAnswer.value = ''
      } else {
        captchaError.value = '校验未通过，请重试'
        await loadCaptcha()
      }
    } catch (error: any) {
      captchaError.value = error?.data?.message || '校验失败，请重试'
      // challenge 可能已被消费，换一题
      await loadCaptcha()
    } finally {
      captchaLoading.value = false
    }
  }

  function resetCaptcha() {
    captchaToken.value = ''
    captchaChallenge.value = null
    captchaAnswer.value = ''
    captchaError.value = ''
  }

  return { captchaToken, captchaLoading, captchaChallenge, captchaAnswer, captchaError, loadCaptcha, submitCaptcha, resetCaptcha }
}
