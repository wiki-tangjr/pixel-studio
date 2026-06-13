/** 全站唯一品牌名。运营后台 app_name 可覆盖；历史库值「像素工坊」一律归一为新名。 */
export const BRAND_NAME = '像素群岛'

export function normalizeBrandName(name?: string | null): string {
  const trimmed = (name || '').trim()
  if (!trimmed || trimmed === '像素工坊') return BRAND_NAME
  return trimmed
}
