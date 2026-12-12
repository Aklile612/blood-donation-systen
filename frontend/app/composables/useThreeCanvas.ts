import type { Ref } from 'vue'

export interface ThreeCtx {
  THREE: any
  renderer: any
  reduceMotion: boolean
}

export interface ThreeScene {
  render: (t: number, dt: number) => void
  resize: (w: number, h: number) => void
  dispose?: () => void
}

/**
 * Mounts a transparent WebGL canvas inside `host` and drives it.
 * Handles resize, pausing while off-screen, and full cleanup on unmount.
 * three.js is imported lazily so it never runs during SSR.
 */
export function useThreeCanvas(
  host: Ref<HTMLElement | null>,
  setup: (ctx: ThreeCtx) => Promise<ThreeScene> | ThreeScene,
  opts: { pauseOffscreen?: boolean } = {},
) {
  let cleanup: (() => void) | null = null
  let unmounted = false

  onMounted(async () => {
    const el = host.value
    if (!el) return
    const THREE: any = await import('three')
    if (unmounted) return

    const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: 'high-performance' })
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
    renderer.domElement.style.display = 'block'
    el.appendChild(renderer.domElement)

    const scene = await setup({ THREE, renderer, reduceMotion })
    if (unmounted) {
      scene.dispose?.()
      renderer.dispose()
      renderer.domElement.remove()
      return
    }

    const fit = () => {
      const w = el.clientWidth
      const h = el.clientHeight
      if (!w || !h) return
      renderer.setSize(w, h)
      scene.resize(w, h)
    }
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)

    let visible = true
    let io: IntersectionObserver | null = null
    if (opts.pauseOffscreen !== false) {
      io = new IntersectionObserver(([entry]) => { visible = !!entry?.isIntersecting }, { rootMargin: '120px' })
      io.observe(el)
    }

    const start = performance.now()
    let last = start
    let raf = 0
    const loop = (now: number) => {
      raf = requestAnimationFrame(loop)
      if (!visible) { last = now; return }
      // rAF timestamps can precede the performance.now() taken at setup,
      // so clamp: a negative dt would run animations backwards
      const dt = Math.max(0, Math.min(0.05, (now - last) / 1000))
      last = now
      scene.render(Math.max(0, (now - start) / 1000), dt)
    }
    raf = requestAnimationFrame(loop)

    cleanup = () => {
      cancelAnimationFrame(raf)
      ro.disconnect()
      io?.disconnect()
      scene.dispose?.()
      renderer.dispose()
      renderer.domElement.remove()
    }
  })

  // registered synchronously so Vue actually runs it
  onBeforeUnmount(() => {
    unmounted = true
    cleanup?.()
  })
}
