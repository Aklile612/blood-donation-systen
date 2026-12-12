<template>
  <div ref="host" class="absolute inset-0"></div>
</template>

<script setup lang="ts">
// Background layer for the hero: small cells drifting at depth, drawn
// behind the headline so the type stays readable.
const host = ref<HTMLElement | null>(null)

useThreeCanvas(host, async ({ THREE, renderer, reduceMotion }) => {
  const { ImprovedNoise } = await import('three/examples/jsm/math/ImprovedNoise.js')

  const scene = new THREE.Scene()
  scene.fog = new THREE.Fog(0x000000, 9, 24)
  const camera = new THREE.PerspectiveCamera(42, 1, 0.1, 100)
  camera.position.set(0, 0, 8)
  addCellLights(THREE, scene)

  const geo = createCellGeometry(THREE, ImprovedNoise, { radius: 1, rings: 28, segments: 48 })
  const mat = createCellMaterial(THREE)
  const COUNT = window.innerWidth < 768 ? 22 : 44
  const field = new THREE.InstancedMesh(geo, mat, COUNT)
  field.frustumCulled = false
  scene.add(field)

  const tanHalf = Math.tan(THREE.MathUtils.degToRad(21))
  const aspect0 = window.innerWidth / window.innerHeight
  const drift = Array.from({ length: COUNT }, () => {
    const z = rand(-16, -2)
    const halfH = tanHalf * (8 - z)
    return {
      x: rand(-1, 1) * halfH * aspect0 * 1.05,
      y: rand(-1, 1) * halfH,
      z,
      lim: halfH * 1.15,
      s: rand(0.12, 0.32),
      rx: rand(0, Math.PI * 2),
      ry: rand(0, Math.PI * 2),
      vr: rand(-0.5, 0.5),
      vy: rand(0.06, 0.2),
    }
  })
  const dummy = new THREE.Object3D()

  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  return {
    resize(w: number, h: number) {
      camera.aspect = w / h
      camera.updateProjectionMatrix()
    },

    render(_t: number, dt: number) {
      const p = window.scrollY / window.innerHeight
      if (p > 1.2) return // fully covered by the sections below

      for (let i = 0; i < COUNT; i++) {
        const d = drift[i]!
        if (!reduceMotion) {
          d.y += d.vy * dt
          if (d.y > d.lim) d.y = -d.lim
          d.rx += d.vr * dt
          d.ry += d.vr * 0.7 * dt
        }
        dummy.position.set(d.x, d.y + p * 2.5, d.z) // rises as the main cell falls
        dummy.rotation.set(d.rx, d.ry, 0)
        dummy.scale.setScalar(d.s)
        dummy.updateMatrix()
        field.setMatrixAt(i, dummy.matrix)
      }
      field.instanceMatrix.needsUpdate = true

      ptr.x += (ptr.tx - ptr.x) * 0.05
      ptr.y += (ptr.ty - ptr.y) * 0.05
      field.position.set(-ptr.x * 0.6, ptr.y * 0.4, 0)

      renderer.render(scene, camera)
    },

    dispose() {
      window.removeEventListener('pointermove', onPointer)
      geo.dispose()
      mat.dispose()
      field.dispose()
    },
  }
}, { pauseOffscreen: false })
</script>
