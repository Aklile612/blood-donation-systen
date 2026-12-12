<template>
  <div class="absolute inset-0">
    <div ref="host" class="drop-host absolute inset-0"></div>
    <div
      v-for="(label, i) in LABELS"
      :key="label.text"
      :ref="(el) => { if (el) labelEls[i] = el as HTMLElement }"
      class="pointer-events-none absolute left-0 top-0 flex items-center gap-2 whitespace-nowrap text-[10px] font-light uppercase tracking-[0.25em] text-white/80 opacity-0 md:text-[11px]"
      style="will-change: transform, opacity"
    >
      <span class="h-1.5 w-1.5 rounded-full" :style="{ background: label.color, boxShadow: `0 0 10px ${label.color}` }"></span>
      {{ label.text }}
    </div>
  </div>
</template>

<script setup lang="ts">
// One drop falls into a pool and separates into the three parts of a
// donation (red cells, plasma, platelets), which drift off to three patients.
const LABELS = [
  { text: 'Red cells', color: '#ff3b4f' },
  { text: 'Plasma', color: '#f5c26b' },
  { text: 'Platelets', color: '#ffd9e0' },
]
const labelEls: HTMLElement[] = []
const host = ref<HTMLElement | null>(null)

const POOL_VERT = /* glsl */ `
  varying vec2 vP;
  void main() {
    vec4 wp = modelMatrix * vec4(position, 1.0);
    vP = wp.xz;
    gl_Position = projectionMatrix * viewMatrix * wp;
  }
`
const POOL_FRAG = /* glsl */ `
  uniform float uImpact;
  uniform float uGlow;
  uniform vec3 uTint;
  varying vec2 vP;
  void main() {
    float d = length(vP);
    // dark glossy surface; fully black toward the rim so the reflection fades out
    float alpha = mix(0.62, 1.0, smoothstep(1.2, 5.0, d));
    float rip = 0.0;
    for (int k = 0; k < 4; k++) {
      float tk = uImpact - float(k) * 0.22;
      if (tk > 0.0) rip += exp(-pow((d - tk * 1.5) * 12.0, 2.0)) * exp(-tk * 1.2);
    }
    // rings soften as they spread and vanish before the canvas edge
    rip *= smoothstep(4.2, 1.6, d);
    vec3 col = uTint * rip * 0.9 + uTint * 0.3 * exp(-d * d * 0.9) * uGlow;
    gl_FragColor = vec4(col, alpha);
  }
`

useThreeCanvas(host, async ({ THREE, renderer, reduceMotion }) => {
  const W0 = host.value?.clientWidth ?? 800
  const [{ RoomEnvironment }, { ImprovedNoise }] = await Promise.all([
    import('three/examples/jsm/environments/RoomEnvironment.js'),
    import('three/examples/jsm/math/ImprovedNoise.js'),
  ])
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 0.9

  const scene = new THREE.Scene()
  const pmrem = new THREE.PMREMGenerator(renderer)
  const envTex = pmrem.fromScene(new RoomEnvironment(), 0.04).texture
  scene.environment = envTex
  const camera = new THREE.PerspectiveCamera(35, 1, 0.1, 60)
  const fx = await createBloom(THREE, renderer, scene, camera, { strength: 0.6, radius: 0.55, threshold: 0.32 })

  const POOL_Y = -1.3
  const TOP_Y = 2.0
  const timeU = { value: 0 }
  const wobbleU = { value: 1 }

  // liquid surface: gentle travelling waves along the normals
  const addWobble = (mat: any, amount: number) => {
    mat.onBeforeCompile = (shader: any) => {
      shader.uniforms.uTime = timeU
      shader.uniforms.uWobble = wobbleU
      shader.vertexShader = 'uniform float uTime;\nuniform float uWobble;\n' + shader.vertexShader.replace(
        '#include <begin_vertex>',
        `#include <begin_vertex>
        float w = sin(position.y * 7.0 + uTime * 6.0) * 0.6 + sin(position.x * 9.0 - uTime * 4.0) * 0.4 + sin(position.z * 8.0 + uTime * 5.0) * 0.4;
        transformed += normal * w * ${amount.toFixed(3)} * uWobble;`,
      )
    }
  }

  // ---- the drop ----
  const profile: any[] = []
  for (let i = 0; i <= 96; i++) {
    const t = (i / 96) * Math.PI
    const x = Math.sin(t) * Math.pow(Math.sin(t / 2), 1.3) * 1.35 * 0.55
    profile.push(new THREE.Vector2(x, Math.cos(t) * 1.35 * 0.55))
  }
  const HALF = 1.35 * 0.55
  const dropGeo = new THREE.LatheGeometry(profile, 128)
  dropGeo.computeVertexNormals()
  const dropMat = new THREE.MeshPhysicalMaterial({
    color: new THREE.Color('#8a0a18'),
    roughness: 0.04,
    metalness: 0,
    transmission: 0.55,
    thickness: 1.2,
    ior: 1.36,
    attenuationColor: new THREE.Color('#4a0010'),
    attenuationDistance: 0.5,
    clearcoat: 1,
    clearcoatRoughness: 0.03,
    envMapIntensity: 0.55,
    emissive: new THREE.Color('#3a0208'),
    emissiveIntensity: 0.35,
  })
  addWobble(dropMat, 0.018)
  const drop = new THREE.Mesh(dropGeo, dropMat)
  scene.add(drop)

  // ---- splash droplets ----
  const SPL = 34
  const dropletGeo = new THREE.SphereGeometry(0.045, 12, 8)
  const dropletMat = new THREE.MeshPhysicalMaterial({
    color: new THREE.Color('#9e0f1d'), roughness: 0.1, clearcoat: 1, envMapIntensity: 0.7,
    emissive: new THREE.Color('#5a0010'), emissiveIntensity: 0.4,
  })
  const splash = new THREE.InstancedMesh(dropletGeo, dropletMat, SPL)
  splash.frustumCulled = false
  scene.add(splash)
  const splashData = Array.from({ length: SPL }, () => ({ p: new THREE.Vector3(), v: new THREE.Vector3(), s: 1, alive: false }))

  // ---- the three parts of a donation ----
  const cellGeo = createCellGeometry(THREE, ImprovedNoise, { radius: 0.24, rings: 28, segments: 48 })
  const redMat = new THREE.MeshPhysicalMaterial({
    vertexColors: true, roughness: 0.5, clearcoat: 0.3, sheen: 0.5, sheenColor: new THREE.Color('#ff4d5e'),
    emissive: new THREE.Color('#8a0c1c'), emissiveIntensity: 0.25,
  })
  const red = new THREE.Group()
  ;[[0, 0.17, 0], [-0.21, -0.11, 0.07], [0.21, -0.11, -0.07]].forEach(([x, y, z], i) => {
    const c = new THREE.Mesh(cellGeo, redMat)
    c.position.set(x!, y!, z!)
    c.rotation.set(0.6 + i, i * 1.3, 0.3 * i)
    red.add(c)
  })

  const plasmaGeo = new THREE.SphereGeometry(0.32, 64, 40)
  const plasmaMat = new THREE.MeshPhysicalMaterial({
    color: new THREE.Color('#f5b041'), roughness: 0.08, clearcoat: 1, envMapIntensity: 0.8,
    transmission: 0.35, thickness: 0.6, ior: 1.33,
    emissive: new THREE.Color('#9a5a0c'), emissiveIntensity: 0.18,
  })
  addWobble(plasmaMat, 0.012)
  const plasma = new THREE.Group()
  plasma.add(new THREE.Mesh(plasmaGeo, plasmaMat))

  const plateletGeo = new THREE.IcosahedronGeometry(0.1, 1)
  const plateletMat = new THREE.MeshPhysicalMaterial({
    color: new THREE.Color('#ffd0d8'), roughness: 0.35, clearcoat: 0.5,
    emissive: new THREE.Color('#9a4456'), emissiveIntensity: 0.2,
  })
  const platelets = new THREE.Group()
  for (let i = 0; i < 7; i++) {
    const m = new THREE.Mesh(plateletGeo, plateletMat)
    const a = (i / 7) * Math.PI * 2
    m.position.set(Math.cos(a) * rand(0.1, 0.26), rand(-0.13, 0.13), Math.sin(a) * rand(0.1, 0.26))
    m.scale.set(1, 0.45, 0.85) // platelets are small flat fragments
    m.rotation.set(rand(0, 3), rand(0, 3), rand(0, 3))
    platelets.add(m)
  }

  const orbs = [
    { group: red, home: new THREE.Vector3(-1.35, 0.7, 0.2), out: new THREE.Vector3(-3.4, 1.5, 0.5) },
    { group: plasma, home: new THREE.Vector3(0, 1.25, -0.3), out: new THREE.Vector3(0, 2.8, -1.8) },
    { group: platelets, home: new THREE.Vector3(1.35, 0.6, 0.25), out: new THREE.Vector3(3.4, 1.4, 0.6) },
  ]
  orbs.forEach(o => scene.add(o.group))

  // a soft halo and a thin orbit ring around each part
  const glowTex = createGlowTexture(THREE, 128)
  const ORB_COLORS = ['#ff2f45', '#f5a623', '#ff9db0']
  const ringGeo = new THREE.TorusGeometry(0.56, 0.006, 6, 160)
  const halos: any[] = []
  const rings: any[] = []
  orbs.forEach((o, k) => {
    const halo = new THREE.Sprite(new THREE.SpriteMaterial({
      map: glowTex, color: new THREE.Color(ORB_COLORS[k]), transparent: true, opacity: 0.16,
      blending: THREE.AdditiveBlending, depthWrite: false,
    }))
    halo.scale.setScalar(1.9)
    halo.renderOrder = 20 // after the pool, so its dark surface never cuts the halo
    o.group.add(halo)
    halos.push(halo)
    const ring = new THREE.Mesh(ringGeo, new THREE.MeshBasicMaterial({
      color: new THREE.Color(ORB_COLORS[k]), transparent: true, opacity: 0.55,
      blending: THREE.AdditiveBlending, depthWrite: false,
    }))
    ring.renderOrder = 20
    ring.rotation.set(1.2 + k * 0.25, 0, 0.4 - k * 0.4)
    o.group.add(ring)
    rings.push(ring)
  })

  // motes of light drifting up from the pool
  const MOTES = W0 < 700 ? 90 : 170
  const moteGeo = new THREE.BufferGeometry()
  const motePos = new Float32Array(MOTES * 3)
  const moteCol = new Float32Array(MOTES * 3)
  const moteSeed = Array.from({ length: MOTES }, () => ({ a: rand(0, Math.PI * 2), r: rand(0.2, 3.2), y: rand(0, 4), sp: rand(0.12, 0.4), ph: rand(0, 6) }))
  const palette = ORB_COLORS.map(c => new THREE.Color(c))
  for (let i = 0; i < MOTES; i++) {
    const c = palette[i % 3]!
    const b = rand(0.4, 1)
    moteCol.set([c.r * b, c.g * b, c.b * b], i * 3)
  }
  moteGeo.setAttribute('position', new THREE.BufferAttribute(motePos, 3))
  moteGeo.setAttribute('color', new THREE.BufferAttribute(moteCol, 3))
  const moteMat = new THREE.PointsMaterial({
    size: 0.07, map: glowTex, vertexColors: true, transparent: true, opacity: 0.85,
    blending: THREE.AdditiveBlending, depthWrite: false, sizeAttenuation: true,
  })
  const motes = new THREE.Points(moteGeo, moteMat)
  motes.frustumCulled = false
  motes.renderOrder = 20
  scene.add(motes)

  // ---- pool + mirrored copies for the reflection ----
  const poolGeo = new THREE.PlaneGeometry(14, 14)
  const poolMat = new THREE.ShaderMaterial({
    vertexShader: POOL_VERT,
    fragmentShader: POOL_FRAG,
    uniforms: { uImpact: { value: -1 }, uGlow: { value: 0.4 }, uTint: { value: new THREE.Color('#e53847') } },
    transparent: true,
    depthWrite: false,
  })
  const pool = new THREE.Mesh(poolGeo, poolMat)
  pool.rotation.x = -Math.PI / 2
  pool.position.y = POOL_Y
  pool.renderOrder = 10
  scene.add(pool)

  const mirror = new THREE.Group()
  mirror.position.y = 2 * POOL_Y
  mirror.scale.y = -1
  scene.add(mirror)
  const dropM = new THREE.Mesh(dropGeo, dropMat)
  const splashM = new THREE.InstancedMesh(dropletGeo, dropletMat, SPL)
  splashM.frustumCulled = false
  mirror.add(dropM, splashM)
  const pairs: [any, any][] = [[drop, dropM]]
  orbs.forEach((o) => {
    const copy = o.group.clone()
    mirror.add(copy)
    pairs.push([o.group, copy])
  })

  const key = new THREE.DirectionalLight(0xffffff, 1.2)
  key.position.set(-3, 4, 3)
  scene.add(key)
  const rim = new THREE.DirectionalLight(0xff2f45, 2.0)
  rim.position.set(3, 1, -4)
  scene.add(rim)

  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  // ---- timeline ----
  const LOOP = 7.5
  const FORM = 1.2
  const G = 7
  const IMPACT = FORM + Math.sqrt((2 * (TOP_Y - POOL_Y - HALF)) / G)
  const LEAVE0 = 6.3
  const LEAVE1 = 7.2
  const STILL = 4.6 // the moment shown when motion is reduced
  const easeOutBack = (x: number) => 1 + 2.70158 * (x - 1) ** 3 + 1.70158 * (x - 1) ** 2
  const easeOutCubic = (x: number) => 1 - (1 - x) ** 3
  const easeInCubic = (x: number) => x ** 3
  const clamp01 = (x: number) => Math.min(1, Math.max(0, x))
  const origin = new THREE.Vector3(0, POOL_Y, 0)
  const dummy = new THREE.Object3D()
  const tmp = new THREE.Vector3()
  let T = 0
  let lastSplash = -1
  let W = 1, H = 1, camZ = 7.8, lookY = 0.35

  const spawnSplash = () => {
    splashData.forEach((d, i) => {
      d.alive = true
      d.p.set(0, POOL_Y + 0.02, 0)
      if (i === 0) { d.v.set(0, 3.4, 0); d.s = 2.4 } // the central jet
      else {
        const a = rand(0, Math.PI * 2)
        const sp = rand(0.5, 1.7)
        d.v.set(Math.cos(a) * sp, rand(1.6, 3.4), Math.sin(a) * sp)
        d.s = rand(0.5, 1.3)
      }
    })
  }

  return {
    resize(w: number, h: number) {
      W = w; H = h
      camera.aspect = w / h
      const narrow = w / h < 1.25
      camZ = narrow ? 9.4 : 7.8
      lookY = narrow ? 0.55 : 0.35
      camera.updateProjectionMatrix()
      fx.setSize(w, h)
    },

    render(t: number, dt: number) {
      if (!reduceMotion) T += dt
      const ph = reduceMotion ? STILL : T % LOOP
      const loop = Math.floor(T / LOOP)
      timeU.value = t

      // drop: forms, falls, stretches, vanishes into the pool
      if (reduceMotion) {
        drop.visible = true
        drop.position.set(0, TOP_Y - 0.1, 0)
        drop.scale.setScalar(1)
      } else if (ph < FORM) {
        const k = ph / FORM
        drop.visible = true
        drop.position.set(0, TOP_Y + (1 - k) * 0.3, 0)
        drop.scale.setScalar(Math.max(0.001, easeOutBack(k)))
      } else if (ph < IMPACT) {
        const tf = ph - FORM
        const v = G * tf
        drop.visible = true
        drop.position.set(0, TOP_Y - 0.5 * G * tf * tf, 0)
        drop.scale.set(1 - v * 0.025, 1 + v * 0.06, 1 - v * 0.025)
      } else {
        drop.visible = false
      }
      drop.rotation.y = t * 0.6
      wobbleU.value = ph < FORM ? 1.4 : 0.8

      // splash
      if (!reduceMotion && ph >= IMPACT && lastSplash !== loop) { lastSplash = loop; spawnSplash() }
      for (let i = 0; i < SPL; i++) {
        const d = splashData[i]!
        if (d.alive) {
          d.v.y -= 9 * dt
          d.p.addScaledVector(d.v, dt)
          if (d.p.y < POOL_Y) d.alive = false
        }
        dummy.position.copy(d.p)
        dummy.scale.setScalar(d.alive ? d.s : 0)
        dummy.updateMatrix()
        splash.setMatrixAt(i, dummy.matrix)
        splashM.setMatrixAt(i, dummy.matrix)
      }
      splash.instanceMatrix.needsUpdate = true
      splashM.instanceMatrix.needsUpdate = true

      poolMat.uniforms.uImpact.value = reduceMotion ? -1 : ph - IMPACT

      // camera
      ptr.x += (ptr.tx - ptr.x) * 0.05
      ptr.y += (ptr.ty - ptr.y) * 0.05
      camera.position.set(ptr.x * 0.35, 1.3 - ptr.y * 0.18, camZ)
      camera.lookAt(0, lookY, 0)
      camera.updateMatrixWorld()

      // the three parts rise, hover, then leave for three patients
      let present = 0
      orbs.forEach((o, k) => {
        const rise0 = IMPACT + 0.15 + k * 0.12
        const rise1 = rise0 + 1.1
        let s = 1
        if (reduceMotion) o.group.position.copy(o.home)
        else if (ph < rise0) s = 0
        else if (ph < rise1) {
          const e = easeOutCubic((ph - rise0) / (rise1 - rise0))
          o.group.position.lerpVectors(origin, o.home, e)
          s = e
        } else if (ph < LEAVE0) o.group.position.copy(o.home)
        else if (ph < LEAVE1) {
          const e = easeInCubic((ph - LEAVE0) / (LEAVE1 - LEAVE0))
          o.group.position.lerpVectors(o.home, o.out, e)
          s = 1 - e
        } else s = 0
        o.group.position.y += Math.sin(t * 1.3 + k * 2) * 0.07
        o.group.scale.setScalar(Math.max(0.0001, s))
        o.group.visible = s > 0.001
        o.group.rotation.set(Math.sin(t * 0.7 + k) * 0.3, t * (0.5 + k * 0.2), 0)
        rings[k].rotation.z += dt * (0.6 + k * 0.25)
        halos[k].material.opacity = 0.13 + Math.sin(t * 2.2 + k * 2) * 0.04
        present = Math.max(present, s)

        const label = labelEls[k]
        if (label) {
          const op = reduceMotion ? 1 : clamp01((ph - (rise1 - 0.2)) / 0.5) * (1 - clamp01((ph - LEAVE0) / 0.4))
          tmp.copy(o.group.position)
          tmp.y += 0.45
          tmp.project(camera)
          const x = (tmp.x * 0.5 + 0.5) * W
          const y = (-tmp.y * 0.5 + 0.5) * H
          label.style.transform = `translate(${x}px, ${y}px) translate(-50%, -100%)`
          label.style.opacity = String(op)
        }
      })
      poolMat.uniforms.uGlow.value = 0.4 + present * 0.6

      for (let i = 0; i < MOTES; i++) {
        const m = moteSeed[i]!
        const y = (m.y + t * m.sp) % 4
        const a = m.a + t * 0.15 + y * 0.35
        const r = m.r * (1 - y * 0.12)
        motePos[i * 3] = Math.cos(a) * r + Math.sin(t + m.ph) * 0.05
        motePos[i * 3 + 1] = POOL_Y + 0.05 + y
        motePos[i * 3 + 2] = Math.sin(a) * r
      }
      moteGeo.attributes.position.needsUpdate = true
      moteMat.opacity = 0.55 + present * 0.35

      for (const [a, m] of pairs) {
        m.position.copy(a.position)
        m.quaternion.copy(a.quaternion)
        m.scale.copy(a.scale)
        m.visible = a.visible
      }

      fx.render()
    },

    dispose() {
      window.removeEventListener('pointermove', onPointer)
      fx.dispose()
      pmrem.dispose(); envTex.dispose()
      dropGeo.dispose(); dropMat.dispose()
      dropletGeo.dispose(); dropletMat.dispose(); splash.dispose(); splashM.dispose()
      cellGeo.dispose(); redMat.dispose()
      plasmaGeo.dispose(); plasmaMat.dispose()
      plateletGeo.dispose(); plateletMat.dispose()
      poolGeo.dispose(); poolMat.dispose()
      glowTex.dispose(); ringGeo.dispose(); moteGeo.dispose(); moteMat.dispose()
      halos.forEach(h => h.material.dispose()); rings.forEach(r => r.material.dispose())
    },
  }
})
</script>

<style scoped>
/* feather the canvas so the glow never shows a hard rectangle */
.drop-host {
  -webkit-mask-image: radial-gradient(ellipse 50% 50% at 50% 50%, #000 55%, transparent 100%);
  mask-image: radial-gradient(ellipse 50% 50% at 50% 50%, #000 55%, transparent 100%);
}
</style>
