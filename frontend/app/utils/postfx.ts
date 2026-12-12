// Bloom post-processing shared by the 3D scenes. Renders on an opaque
// black background (bloom needs it), so only use it in black sections.

interface BloomOptions {
  strength?: number
  radius?: number
  threshold?: number
}

export async function createBloom(THREE: any, renderer: any, scene: any, camera: any, opts: BloomOptions = {}) {
  const [{ EffectComposer }, { RenderPass }, { UnrealBloomPass }, { OutputPass }] = await Promise.all([
    import('three/examples/jsm/postprocessing/EffectComposer.js'),
    import('three/examples/jsm/postprocessing/RenderPass.js'),
    import('three/examples/jsm/postprocessing/UnrealBloomPass.js'),
    import('three/examples/jsm/postprocessing/OutputPass.js'),
  ])

  renderer.setClearColor(0x000000, 1)
  const composer = new EffectComposer(renderer)
  composer.addPass(new RenderPass(scene, camera))
  const bloom = new UnrealBloomPass(new THREE.Vector2(256, 256), opts.strength ?? 1, opts.radius ?? 0.6, opts.threshold ?? 0.15)
  composer.addPass(bloom)
  composer.addPass(new OutputPass()) // tone mapping + colour space

  return {
    setSize(w: number, h: number) {
      // bloom is soft by nature; capping the ratio saves a lot of GPU on retina
      composer.setPixelRatio(Math.min(renderer.getPixelRatio(), 1.5))
      composer.setSize(w, h)
    },
    render() {
      composer.render()
    },
    dispose() {
      bloom.dispose()
      composer.dispose()
    },
  }
}

/** Soft round sprite used for glows and sparks. */
export function createGlowTexture(THREE: any, size = 128) {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = size
  const g = canvas.getContext('2d')!
  const r = size / 2
  const grad = g.createRadialGradient(r, r, 0, r, r, r)
  grad.addColorStop(0, 'rgba(255,255,255,1)')
  grad.addColorStop(0.25, 'rgba(255,255,255,0.55)')
  grad.addColorStop(1, 'rgba(255,255,255,0)')
  g.fillStyle = grad
  g.fillRect(0, 0, size, size)
  return new THREE.CanvasTexture(canvas)
}
