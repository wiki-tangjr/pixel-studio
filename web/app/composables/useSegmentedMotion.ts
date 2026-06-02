import { nextTick, onBeforeUnmount, watch } from 'vue'
import { useRoute } from '#app'

const segmentSelector = [
  '.px-tabbar',
  '.auth-tabs',
  '.config-tabs',
  '.mode-tabs',
  '.status-tabs',
  '.home-generator__tabs',
  '.case-gallery__filters',
  '.case-gallery__ratio-filters',
  '.case-gallery__subfilters',
  '.home-scenes__controls',
  '.scene-pills'
].join(',')

const activeSelector = [
  'button.active',
  'a.active',
  '.status-tab.active',
  '[aria-selected="true"]'
].join(',')

function getDirectActive(segment: HTMLElement) {
  return Array.from(segment.children).find((child) => child.matches(activeSelector)) as HTMLElement | undefined
}

function updateSegment(segment: HTMLElement) {
  segment.classList.add('ds-segmented-motion')

  if (segment.classList.contains('home-scenes__controls')) {
    segment.classList.add('ds-segmented-motion--primary')
  }

  if (segment.classList.contains('case-gallery__subfilters')) {
    segment.classList.add('ds-segmented-motion--accent')
    segment.classList.add('ds-segmented-motion--free-y')
  }

  const active = getDirectActive(segment)
  const rootRect = segment.getBoundingClientRect()
  const activeRect = active?.getBoundingClientRect()

  if (!active || !activeRect || !rootRect.width || !rootRect.height || !activeRect.width || !activeRect.height) {
    segment.style.setProperty('--ds-segment-opacity', '0')
    return
  }

  const x = activeRect.left - rootRect.left + segment.scrollLeft
  const y = activeRect.top - rootRect.top + segment.scrollTop

  segment.style.setProperty('--ds-segment-x', `${x.toFixed(1)}px`)
  segment.style.setProperty('--ds-segment-y', `${y.toFixed(1)}px`)
  segment.style.setProperty('--ds-segment-w', `${activeRect.width.toFixed(1)}px`)
  segment.style.setProperty('--ds-segment-h', `${activeRect.height.toFixed(1)}px`)
  segment.style.setProperty('--ds-segment-opacity', '1')
  segment.classList.add('is-ready')
}

export function useSegmentedMotion() {
  const route = useRoute()
  let mutationObserver: MutationObserver | null = null
  let resizeObserver: ResizeObserver | null = null
  let frame = 0
  const observedSegments = new WeakSet<HTMLElement>()

  function segments() {
    return Array.from(document.querySelectorAll<HTMLElement>(segmentSelector))
  }

  function updateAll() {
    frame = 0
    segments().forEach((segment) => {
      updateSegment(segment)
      if (!observedSegments.has(segment)) {
        observedSegments.add(segment)
        resizeObserver?.observe(segment)
      }
    })
  }

  function scheduleUpdate() {
    if (frame) return
    frame = window.requestAnimationFrame(updateAll)
  }

  function scheduleSettledUpdates() {
    scheduleUpdate()
    window.setTimeout(scheduleUpdate, 80)
    window.setTimeout(scheduleUpdate, 240)
    window.setTimeout(scheduleUpdate, 640)
  }

  function initSegmentedMotion() {
    if (import.meta.server) return

    resizeObserver?.disconnect()
    mutationObserver?.disconnect()
    if (frame) window.cancelAnimationFrame(frame)
    frame = 0

    resizeObserver = new ResizeObserver(scheduleUpdate)
    mutationObserver = new MutationObserver(scheduleUpdate)
    mutationObserver.observe(document.body, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ['class', 'aria-selected', 'data-theme']
    })

    document.addEventListener('click', scheduleUpdate, true)
    window.addEventListener('resize', scheduleUpdate)

    void nextTick(() => scheduleSettledUpdates())
  }

  watch(
    () => route.fullPath,
    () => {
      void nextTick(() => scheduleSettledUpdates())
    }
  )

  onBeforeUnmount(() => {
    resizeObserver?.disconnect()
    mutationObserver?.disconnect()
    document.removeEventListener('click', scheduleUpdate, true)
    window.removeEventListener('resize', scheduleUpdate)
    if (frame) window.cancelAnimationFrame(frame)
  })

  return { initSegmentedMotion, refreshSegmentedMotion: scheduleUpdate }
}
