<template>
  <div ref="host" class="pointer-events-none fixed inset-0 z-20" aria-hidden="true"></div>
</template>

<script setup lang="ts">
// The hero's main cell. It sinks out of the hero as you scroll, then reappears
// from behind the top edge of the #journey section, glides to the mouth of the
// vessel and dives into it, so the same cell becomes the unit you follow.
const host = ref<HTMLElement | null>(null)

useThreeCanvas(host, async ({ THREE, renderer, reduceMotion }) => {
  const { ImprovedNoise } = await import('three/examples/jsm/math/ImprovedNoise.js')

  const scene = new THREE.Scene()
  const FOV = 42
  const CAM_Z = 8
  const camera = new THREE.PerspectiveCamera(FOV, 1, 0.1, 200)
  camera.position.set(0, 0, CAM_Z)
  addCellLights(THREE, scene)

  // ---- Main cell ----
  const geometry = createCellGeometry(THREE, ImprovedNoise, { radius: 1.5 })
  const material = createCellMaterial(THREE)
  material.transparent = true
  const cell = new THREE.Mesh(geometry, material)
  const group = new THREE.Group()
  group.add(cell)
  scene.add(group)

  // ---- Handoff effects: a spark trail and a flash where the cell enters the vessel ----
  const glowTex = createGlowTexture(THREE, 64)
  const TRAIL = 220
  const trailPos = new Float32Array(TRAIL * 3)
  const trailCol = new Float32Array(TRAIL * 3)
  const trail = Array.from({ length: TRAIL }, () => ({ p: new THREE.Vector3(), v: new THREE.Vector3(), life: 0, max: 1, c: new THREE.Color() }))
  const trailGeo = new THREE.BufferGeometry()
  trailGeo.setAttribute('position', new THREE.BufferAttribute(trailPos, 3))
  trailGeo.setAttribute('color', new THREE.BufferAttribute(trailCol, 3))
  const trailMat = new THREE.PointsMaterial({
    size: 0.09, map: glowTex, vertexColors: true, transparent: true,
    blending: THREE.AdditiveBlending, depthWrite: false,
  })
  const sparks = new THREE.Points(trailGeo, trailMat)
  sparks.frustumCulled = false
  scene.add(sparks)
  const SPARK_COLORS = ['#ff2f45', '#ff6b7a', '#ffb3bd'].map(c => new THREE.Color(c))
  let trailHead = 0

  const flash = new THREE.Sprite(new THREE.SpriteMaterial({
    map: glowTex, color: new THREE.Color('#ff3b4f'), transparent: true, opacity: 0,
    blending: THREE.AdditiveBlending, depthWrite: false,
  }))
  scene.add(flash)

  // a soft aura that marks this cell as the one you follow once it is in the vessel
  const aura = new THREE.Sprite(new THREE.SpriteMaterial({
    map: glowTex, color: new THREE.Color('#ff2f45'), transparent: true, opacity: 0,
    blending: THREE.AdditiveBlending, depthWrite: false,
  }))
  aura.renderOrder = -1
  scene.add(aura)

  // ---- Pointer ----
  let journeyEl: HTMLElement | null = null
  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  let baseX = 0, baseY = 0, baseScale = 1, aspect = 1
  const tanHalf = Math.tan(((FOV / 2) * Math.PI) / 180)
  // world position for a point on screen (0..1, top-left origin) at depth z
  const toWorld = (sx: number, sy: number, z: number, out: any) => {
    const halfH = (CAM_Z - z) * tanHalf
    return out.set((sx - 0.5) * 2 * halfH * aspect, (0.5 - sy) * 2 * halfH, z)
  }
  const clamp01 = (x: number) => Math.min(1, Math.max(0, x))
  const smooth = (x: number) => x * x * (3 - 2 * x)
  const lerp = (a: number, b: number, k: number) => a + (b - a) * k

  const layer = host.value!
  const canvas = renderer.domElement
  const prev = new THREE.Vector3()
  let mode: 'hero' | 'journey' | 'off' = 'hero'
  let spin = 0

  const setMode = (m: typeof mode, clipTop = 0) => {
    if (m !== mode) {
      mode = m
      // above the journey section (z-30) during the handoff, below the header (z-40)
      layer.style.zIndex = m === 'journey' ? '35' : ''
      canvas.style.visibility = m === 'off' ? 'hidden' : 'visible'
      if (m !== 'journey') layer.style.clipPath = ''
    }
    // during the handoff the cell only shows below the journey's top edge,
    // so it seems to slide out from behind the section above
    if (m === 'journey') layer.style.clipPath = `inset(${Math.max(0, clipTop)}px 0 0 0)`
  }

  const emit = (at: any, n: number, spread: number, speed: number) => {
    for (let i = 0; i < n; i++) {
      const s = trail[trailHead]!
      trailHead = (trailHead + 1) % TRAIL
      const a = Math.random() * Math.PI * 2
      s.p.set(at.x + Math.cos(a) * spread, at.y + Math.sin(a) * spread * 0.6, at.z + rand(-0.2, 0.2))
      s.v.set(Math.cos(a) * speed, Math.sin(a) * speed + rand(0.1, 0.4), rand(-0.3, 0.3))
      s.max = s.life = rand(0.6, 1.4)
      s.c.copy(SPARK_COLORS[(Math.random() * 3) | 0]!)
    }
  }

  return {
    resize(w: number, h: number) {
      aspect = w / h
      camera.aspect = aspect
      camera.updateProjectionMatrix()
      // phones: smaller and above the headline; tablets: centred; desktop: right of the type
      if (w < 768) { baseX = 0; baseY = 1.95; baseScale = 0.62 }
      else if (w < 1024) { baseX = 0; baseY = 1.6; baseScale = 0.82 }
      else { baseX = 1.25; baseY = 0.1; baseScale = 1 }
    },

    render(t: number, dt: number) {
      const H = window.innerHeight
      const p = window.scrollY / H
      journeyEl ??= document.getElementById('journey')
      const r = journeyEl?.getBoundingClientRect()
      const jt = r ? r.top : Infinity
      const enter = clamp01((H - jt) / H) // 0 as the section's top edge reaches the bottom, 1 once pinned
      const prog = r ? clamp01(-jt / Math.max(1, r.height - H)) : 0
      const DIVE = 0.07 // journey progress over which the cell dives into the vessel
      const dive = clamp01(prog / DIVE)

      ptr.x += (ptr.tx - ptr.x) * 0.05
      ptr.y += (ptr.ty - ptr.y) * 0.05
      if (!reduceMotion) spin += dt * (0.3 + dive * 3)
      cell.rotation.y = spin
      prev.copy(group.position)

      let opacity = 1
      if (r && jt < H && prog < DIVE * 1.6) {
        // ---- handoff into the journey ----
        setMode('journey', jt)
        const e = smooth(enter)
        const heroSx = 0.5 + baseX / (2 * CAM_Z * tanHalf * aspect)
        // rides just behind the rising edge, then settles at the mouth of the vessel
        const sx = lerp(heroSx, 0.5, e) + Math.sin(dive * Math.PI) * 0.04
        const sy = (1 - enter) + lerp(-0.16, 0.5, e)
        toWorld(sx, sy, -70 * dive * dive * dive, group.position)
        group.scale.setScalar(baseScale * lerp(1, 0.78, e))
        group.rotation.z = lerp(0.6, 0.2, e) + dive * 2.4
        group.rotation.x = lerp(-0.2, -0.9, e) + ptr.y * 0.1 - dive * 0.6
        group.rotation.y = ptr.x * 0.15
        opacity = 1 - smooth(clamp01((dive - 0.72) / 0.28))

        // sparks shed by the moving cell; more as it speeds up
        const moved = prev.distanceTo(group.position)
        if (!reduceMotion && opacity > 0.05 && moved > 0.002) {
          emit(group.position, Math.min(6, 1 + Math.floor(moved * 40)), 1.1 * group.scale.x, 0.25)
        }

        // a red flash where it disappears into the vessel
        const f = clamp01((dive - 0.7) / 0.3)
        flash.position.copy(group.position)
        flash.scale.setScalar(lerp(4, 26, f))
        flash.material.opacity = Math.sin(f * Math.PI) * 0.55

        aura.position.copy(group.position)
        aura.position.z -= 0.5
        aura.scale.setScalar(4.8 * group.scale.x)
        aura.material.opacity = (0.28 + Math.sin(t * 2.4) * 0.06) * e * opacity
      } else if (p < 1.4 && jt >= H) {
        // ---- hero: flows down with the scroll ----
        setMode('hero')
        group.position.set(baseX * (1 - p * 0.45), baseY - p * 4.2, 0)
        group.scale.setScalar(baseScale)
        if (!reduceMotion) group.rotation.z = 0.26 + Math.sin(t * 0.45) * 0.05 + p * 0.35
        group.rotation.x = -0.5 + ptr.y * 0.16
        group.rotation.y = ptr.x * 0.2
        flash.material.opacity = 0
        aura.material.opacity = 0
      } else {
        setMode('off')
        return
      }

      material.opacity = opacity
      cell.visible = opacity > 0.01

      // advance sparks
      let alive = 0
      for (let i = 0; i < TRAIL; i++) {
        const s = trail[i]!
        if (s.life > 0) {
          s.life -= dt
          s.v.multiplyScalar(0.96)
          s.p.addScaledVector(s.v, dt)
          alive++
        }
        const k = Math.max(0, s.life / s.max)
        trailPos[i * 3] = s.p.x; trailPos[i * 3 + 1] = s.p.y; trailPos[i * 3 + 2] = s.p.z
        trailCol[i * 3] = s.c.r * k; trailCol[i * 3 + 1] = s.c.g * k; trailCol[i * 3 + 2] = s.c.b * k
      }
      trailGeo.attributes.position.needsUpdate = true
      trailGeo.attributes.color.needsUpdate = true
      sparks.visible = alive > 0

      renderer.render(scene, camera)
    },

    dispose() {
      window.removeEventListener('pointermove', onPointer)
      geometry.dispose()
      material.dispose()
      glowTex.dispose(); trailGeo.dispose(); trailMat.dispose(); flash.material.dispose(); aura.material.dispose()
    },
  }
}, { pauseOffscreen: false })
</script>
