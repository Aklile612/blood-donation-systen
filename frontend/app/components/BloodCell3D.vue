<template>
  <div ref="host" class="blood-cell-host"></div>
</template>

<script setup lang="ts">
const host = ref<HTMLElement | null>(null)

onMounted(async () => {
  if (!import.meta.client || !host.value) return
  const THREE: any = await import('three')
  const { ImprovedNoise } = await import('three/examples/jsm/math/ImprovedNoise.js')

  const container = host.value
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches

  // ---- Renderer ----
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: 'high-performance' })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  renderer.setSize(container.clientWidth, container.clientHeight)
  container.appendChild(renderer.domElement)

  const scene = new THREE.Scene()
  const camera = new THREE.PerspectiveCamera(42, container.clientWidth / container.clientHeight, 0.1, 100)
  camera.position.set(0, 0, 8)

  // ---- Biconcave red-blood-cell profile (lathed) ----
  const R = 1.5
  const N = 120
  const half = (rho: number) => {
    const s = Math.sqrt(Math.max(0, 1 - rho * rho))
    const g = 0.14 + 0.9 * rho * rho - 0.45 * rho * rho * rho * rho
    return s * g
  }
  const profile: any[] = []
  for (let i = 0; i <= N; i++) { const rho = i / N; profile.push(new THREE.Vector2(rho * R, half(rho))) }
  for (let i = N; i >= 0; i--) { const rho = i / N; profile.push(new THREE.Vector2(rho * R, -half(rho))) }
  const geometry = new THREE.LatheGeometry(profile, 240)
  geometry.computeVertexNormals()

  // ---- Organic surface: displace along normals + bake mottled colour ----
  const perlin = new ImprovedNoise()
  const fbm = (x: number, y: number, z: number) => {
    let v = 0, a = 0.5, f = 1
    for (let o = 0; o < 4; o++) { v += a * perlin.noise(x * f, y * f, z * f); f *= 2; a *= 0.5 }
    return v
  }

  const pos = geometry.attributes.position
  const nor = geometry.attributes.normal
  const colors: number[] = []
  const rim = new THREE.Color('#9c1324')   // outer flesh
  const deep = new THREE.Color('#2e0409')  // dark dimple / crevices
  const v = new THREE.Vector3()
  for (let i = 0; i < pos.count; i++) {
    v.set(pos.getX(i), pos.getY(i), pos.getZ(i))
    const big = fbm(v.x * 1.5, v.y * 1.5, v.z * 1.5)          // broad lumps  [-1,1]
    const fine = perlin.noise(v.x * 7, v.y * 7, v.z * 7)       // fine grain
    const disp = big * 0.045 + fine * 0.012
    pos.setXYZ(i, v.x + nor.getX(i) * disp, v.y + nor.getY(i) * disp, v.z + nor.getZ(i) * disp)

    const radial = Math.min(1, Math.sqrt(v.x * v.x + v.z * v.z) / R) // 0 centre -> 1 rim
    const centre = THREE.MathUtils.smoothstep(radial, 0.0, 0.55)     // darker toward dimple
    const mottle = 0.68 + 0.32 * (big * 0.5 + 0.5)
    const c = deep.clone().lerp(rim, 0.32 + 0.68 * centre)
    c.multiplyScalar(mottle)
    colors.push(c.r, c.g, c.b)
  }
  geometry.setAttribute('color', new THREE.Float32BufferAttribute(colors, 3))
  pos.needsUpdate = true
  geometry.computeVertexNormals() // re-derive normals so the lumps catch light

  const material = new THREE.MeshPhysicalMaterial({
    vertexColors: true,
    color: new THREE.Color('#ffffff'),
    roughness: 0.64,
    metalness: 0.0,
    clearcoat: 0.3,
    clearcoatRoughness: 0.75,
    sheen: 0.6,
    sheenColor: new THREE.Color('#ff4d5e'),
    sheenRoughness: 0.5,
    emissive: new THREE.Color('#1a0205'),
    emissiveIntensity: 0.85,
  })

  const cell = new THREE.Mesh(geometry, material)
  const group = new THREE.Group()
  group.add(cell)
  scene.add(group)
  group.rotation.x = -0.5
  group.rotation.z = 0.26

  // ---- Lighting ----
  scene.add(new THREE.AmbientLight(0x3a1017, 0.85))
  const key = new THREE.DirectionalLight(0xffe2e2, 2.5); key.position.set(-4, 5, 4); scene.add(key)
  const rimLight = new THREE.DirectionalLight(0xff2f45, 1.8); rimLight.position.set(5, -2, -3); scene.add(rimLight)
  const fill = new THREE.PointLight(0xff6a7a, 1.2, 60); fill.position.set(3, 2.5, 5); scene.add(fill)

  // ---- Responsive placement ----
  let baseX = 0, baseY = 0
  const place = () => {
    const w = container.clientWidth, h = container.clientHeight
    renderer.setSize(w, h)
    camera.aspect = w / h
    camera.updateProjectionMatrix()
    const desktop = w >= 1024
    baseX = desktop ? 1.25 : 0
    baseY = desktop ? 0.1 : 0.8
  }
  place()

  // ---- Scroll + pointer ----
  let scrollP = 0
  const onScroll = () => { scrollP = Math.min(2, window.scrollY / window.innerHeight) }
  window.addEventListener('scroll', onScroll, { passive: true })

  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  const onResize = () => place()
  window.addEventListener('resize', onResize)

  // ---- Animate ----
  const clock = new THREE.Clock()
  let raf = 0
  const tick = () => {
    const t = clock.getElapsedTime()
    const p = scrollP

    if (!reduceMotion) {
      cell.rotation.y = t * 0.3
      group.rotation.z = 0.26 + Math.sin(t * 0.45) * 0.05 + p * 0.35
    }

    // natural downward flow, tied to scroll (travels ~1.5 screens before it's gone)
    group.position.x = baseX * (1 - p * 0.45)
    group.position.y = baseY - p * 4.2

    // gentle pointer parallax
    ptr.x += (ptr.tx - ptr.x) * 0.05
    ptr.y += (ptr.ty - ptr.y) * 0.05
    group.rotation.x = -0.5 + ptr.y * 0.16 + (reduceMotion ? 0 : 0)
    group.rotation.y = ptr.x * 0.2

    // keep it visible while it flows, fade only near the end
    const op = p < 1.05 ? 1 : Math.max(0, 1 - (p - 1.05) / 0.55)
    renderer.domElement.style.opacity = String(op)

    renderer.render(scene, camera)
    raf = requestAnimationFrame(tick)
  }
  tick()

  onBeforeUnmount(() => {
    cancelAnimationFrame(raf)
    window.removeEventListener('scroll', onScroll)
    window.removeEventListener('pointermove', onPointer)
    window.removeEventListener('resize', onResize)
    geometry.dispose()
    material.dispose()
    renderer.dispose()
    renderer.domElement.remove()
  })
})
</script>

<style scoped>
.blood-cell-host {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}
.blood-cell-host :deep(canvas) {
  display: block;
  transition: opacity 0.25s linear;
}
</style>
