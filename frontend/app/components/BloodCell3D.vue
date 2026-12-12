<template>
  <div ref="host" class="absolute inset-0"></div>
</template>

<script setup lang="ts">
const host = ref<HTMLElement | null>(null)

useThreeCanvas(host, async ({ THREE, renderer, reduceMotion }) => {
  const { ImprovedNoise } = await import('three/examples/jsm/math/ImprovedNoise.js')

  const scene = new THREE.Scene()
  const camera = new THREE.PerspectiveCamera(42, 1, 0.1, 100)
  camera.position.set(0, 0, 8)
  addCellLights(THREE, scene)

  // ---- Main cell ----
  const geometry = createCellGeometry(THREE, ImprovedNoise, { radius: 1.5 })
  const material = createCellMaterial(THREE)
  const cell = new THREE.Mesh(geometry, material)
  const group = new THREE.Group()
  group.add(cell)
  scene.add(group)

  // ---- Scroll + pointer ----
  let scrollP = 0
  const onScroll = () => { scrollP = Math.min(2, window.scrollY / window.innerHeight) }
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })

  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  let baseX = 0, baseY = 0

  return {
    resize(w: number, h: number) {
      camera.aspect = w / h
      camera.updateProjectionMatrix()
      // phones: smaller and above the headline; tablets: centred; desktop: right of the type
      if (w < 768) { baseX = 0; baseY = 1.95; group.scale.setScalar(0.62) }
      else if (w < 1024) { baseX = 0; baseY = 1.6; group.scale.setScalar(0.82) }
      else { baseX = 1.25; baseY = 0.1; group.scale.setScalar(1) }
    },

    render(t: number) {
      const p = scrollP

      // fade out once the content has scrolled over it; skip the GPU work when hidden
      const op = p < 1.05 ? 1 : Math.max(0, 1 - (p - 1.05) / 0.55)
      renderer.domElement.style.opacity = String(op)
      if (op === 0) return

      if (!reduceMotion) {
        cell.rotation.y = t * 0.3
        group.rotation.z = 0.26 + Math.sin(t * 0.45) * 0.05 + p * 0.35
      }
      // main cell flows down with the scroll
      group.position.x = baseX * (1 - p * 0.45)
      group.position.y = baseY - p * 4.2

      ptr.x += (ptr.tx - ptr.x) * 0.05
      ptr.y += (ptr.ty - ptr.y) * 0.05
      group.rotation.x = -0.5 + ptr.y * 0.16
      group.rotation.y = ptr.x * 0.2

      renderer.render(scene, camera)
    },

    dispose() {
      window.removeEventListener('scroll', onScroll)
      window.removeEventListener('pointermove', onPointer)
      geometry.dispose()
      material.dispose()
    },
  }
}, { pauseOffscreen: false })
</script>

<style scoped>
div :deep(canvas) {
  transition: opacity 0.25s linear;
}
</style>
