<template>
  <div ref="host" class="absolute inset-0"></div>
</template>

<script setup lang="ts">
// Scroll-driven flight through a blood vessel. `progress` (0..1) moves the
// camera along the vessel and blends the mood of each stage of a unit's journey.
const props = defineProps<{ progress: number }>()
const host = ref<HTMLElement | null>(null)

const STAGES = [
  { color: '#e53847', deep: '#2a0207', pulse: 1.0, speed: 1.0, scan: 0, end: 0.12 },  // donate: warm, beating
  { color: '#ff8a8a', deep: '#2a0610', pulse: 0.7, speed: 0.8, scan: 1, end: 0.08 },  // screen: scanner rings
  { color: '#7aa2ff', deep: '#030921', pulse: 0.1, speed: 0.2, scan: 0, end: 0.05 },  // store: cold, nearly still
  { color: '#f2b84b', deep: '#1f1203', pulse: 0.6, speed: 0.85, scan: 0, end: 0.25 }, // match: gold
  { color: '#ff3b4f', deep: '#2a0207', pulse: 1.25, speed: 1.35, scan: 0, end: 1.0 }, // transfuse: light ahead
]

const WALL_VERT = /* glsl */ `
  varying vec3 vW;
  varying vec3 vN;
  varying vec2 vUv;
  void main() {
    vUv = uv;
    vec4 wp = modelMatrix * vec4(position, 1.0);
    vW = wp.xyz;
    vN = normalize(mat3(modelMatrix) * normal);
    gl_Position = projectionMatrix * viewMatrix * wp;
  }
`

const WALL_FRAG = /* glsl */ `
  uniform float uTime;
  uniform vec3 uColor;
  uniform vec3 uDeep;
  uniform float uPulse;
  uniform float uScan;
  varying vec3 vW;
  varying vec3 vN;
  varying vec2 vUv;

  float hash(vec3 p) {
    p = fract(p * 0.3183099 + 0.1);
    p *= 17.0;
    return fract(p.x * p.y * p.z * (p.x + p.y + p.z));
  }
  float noise(vec3 x) {
    vec3 i = floor(x);
    vec3 f = fract(x);
    f = f * f * (3.0 - 2.0 * f);
    return mix(
      mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
      mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y),
      f.z);
  }
  float fbm(vec3 p) {
    float v = 0.0;
    float a = 0.5;
    for (int i = 0; i < 4; i++) { v += a * noise(p); p *= 2.03; a *= 0.5; }
    return v;
  }
  // lub-dub
  float heartbeat(float t) {
    float c = mod(t, 1.1);
    return exp(-pow(c * 9.0, 2.0)) + 0.55 * exp(-pow((c - 0.24) * 9.0, 2.0));
  }

  void main() {
    vec3 toCam = cameraPosition - vW;
    float d = length(toCam);
    float fres = pow(1.0 - abs(dot(normalize(vN), toCam / d)), 2.0);

    float n = fbm(vW * 0.45 + vec3(0.0, 0.0, uTime * 0.15));
    float veins = pow(1.0 - abs(fbm(vW * 0.8 + 3.1) * 2.0 - 1.0), 10.0);
    float hb = heartbeat(uTime) * uPulse;

    vec3 col = mix(uDeep, uColor, n) * (0.03 + fres * 0.85) * (0.75 + hb * 0.6);
    col += uColor * veins * (0.25 + fres) * 0.45;

    // scanner rings sweeping toward the viewer
    float band = exp(-pow((fract(vUv.x * 16.0 + uTime * 0.5) - 0.5) * 40.0, 2.0));
    col += vec3(1.0) * band * uScan * 0.7;

    // the wall beside the camera stays dim; far wall sinks into the dark
    col *= smoothstep(48.0, 6.0, d) * smoothstep(0.5, 2.5, d);
    gl_FragColor = vec4(col, 1.0);
  }
`

useThreeCanvas(host, async ({ THREE, renderer, reduceMotion }) => {
  const { ImprovedNoise } = await import('three/examples/jsm/math/ImprovedNoise.js')
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 0.85

  const mobile = window.innerWidth < 768
  const scene = new THREE.Scene()
  scene.fog = new THREE.FogExp2(0x000000, 0.05)
  const camera = new THREE.PerspectiveCamera(70, 1, 0.05, 200)
  scene.add(camera)
  const fx = await createBloom(THREE, renderer, scene, camera, { strength: 0.75, radius: 0.65, threshold: 0.18 })

  // ---- stage moods ----
  const palette = STAGES.map(s => ({ ...s, c: new THREE.Color(s.color), d: new THREE.Color(s.deep) }))
  const mood = { c: new THREE.Color(), d: new THREE.Color(), pulse: 1, speed: 1, scan: 0, end: 0 }
  const blendMood = (p: number) => {
    const s = Math.min(4, Math.max(0, p * 5 - 0.5)) // middle of each stage is its pure mood
    const i = Math.floor(s)
    const j = Math.min(4, i + 1)
    const f = THREE.MathUtils.smoothstep(s - i, 0, 1)
    const A = palette[i]!
    const B = palette[j]!
    mood.c.lerpColors(A.c, B.c, f)
    mood.d.lerpColors(A.d, B.d, f)
    mood.pulse = A.pulse + (B.pulse - A.pulse) * f
    mood.speed = A.speed + (B.speed - A.speed) * f
    mood.scan = A.scan + (B.scan - A.scan) * f
    mood.end = A.end + (B.end - A.end) * f
  }
  const heartbeat = (t: number) => {
    const c = t % 1.1
    return Math.exp(-((c * 9) ** 2)) + 0.55 * Math.exp(-(((c - 0.24) * 9) ** 2))
  }

  // ---- the vessel path, sampled into a lookup table ----
  const pts: any[] = []
  for (let i = 0; i < 16; i++) pts.push(new THREE.Vector3(Math.sin(i * 0.85) * 7, Math.cos(i * 0.6) * 4.5, -i * 13))
  const curve = new THREE.CatmullRomCurve3(pts, false, 'centripetal')
  const S = 2400
  const frames = curve.computeFrenetFrames(S, false)
  const lut = Array.from({ length: S + 1 }, (_, i) => curve.getPointAt(i / S))
  const sample = (u: number, out: any, n?: any, b?: any) => {
    const f = Math.min(S, Math.max(0, u * S))
    const i = Math.floor(f)
    const j = Math.min(S, i + 1)
    const k = f - i
    out.lerpVectors(lut[i], lut[j], k)
    if (n) n.lerpVectors(frames.normals[i], frames.normals[j], k)
    if (b) b.lerpVectors(frames.binormals[i], frames.binormals[j], k)
    return out
  }

  // ---- glowing vessel wall ----
  const TUBE_R = 2.7
  const wallGeo = new THREE.TubeGeometry(curve, 1600, TUBE_R, 72, false)
  const wallMat = new THREE.ShaderMaterial({
    vertexShader: WALL_VERT,
    fragmentShader: WALL_FRAG,
    uniforms: {
      uTime: { value: 0 },
      uColor: { value: new THREE.Color() },
      uDeep: { value: new THREE.Color() },
      uPulse: { value: 1 },
      uScan: { value: 0 },
    },
    transparent: true,
    depthWrite: false,
    side: THREE.DoubleSide,
    blending: THREE.AdditiveBlending,
  })
  scene.add(new THREE.Mesh(wallGeo, wallMat))

  // ---- lighting follows the mood ----
  const ambient = new THREE.AmbientLight(0xffffff, 0.25)
  scene.add(ambient)
  const head = new THREE.DirectionalLight(0xffffff, 1.6)
  head.position.set(-1, 1.2, 0)
  head.target.position.set(0, 0, -6)
  camera.add(head, head.target)
  const ahead = new THREE.PointLight(0xffffff, 40, 40, 2)
  scene.add(ahead)

  // ---- red cells streaming toward the viewer ----
  const AHEAD = 0.2
  const BEHIND = 0.004
  const cellGeo = createCellGeometry(THREE, ImprovedNoise, { radius: 1, rings: 24, segments: 40 })
  const cellMat = createCellMaterial(THREE)
  const COUNT = mobile ? 80 : 150
  const cells = new THREE.InstancedMesh(cellGeo, cellMat, COUNT)
  cells.frustumCulled = false
  scene.add(cells)

  type Mover = { u: number, r: number, a: number, speed: number, s: number, rx: number, ry: number, vr: number }
  const spawn = (d: Mover, camU: number, anywhere: boolean, rMin = 0.75, rMax = 2.1) => {
    d.u = Math.min(0.999, camU + (anywhere ? rand(-BEHIND, AHEAD) : rand(AHEAD * 0.75, AHEAD)))
    d.r = rand(rMin, rMax)
    d.a = rand(0, Math.PI * 2)
  }
  const cellData: Mover[] = Array.from({ length: COUNT }, () => {
    const d = { u: 0, r: 0, a: 0, speed: rand(0.006, 0.012), s: rand(0.22, 0.4), rx: rand(0, 6.3), ry: rand(0, 6.3), vr: rand(-1.2, 1.2) }
    spawn(d, 0.03, true)
    return d
  })

  // ---- plasma sparks ----
  const SP = mobile ? 350 : 900
  const spPos = new Float32Array(SP * 3)
  const spCol = new Float32Array(SP * 3)
  const spGeo = new THREE.BufferGeometry()
  spGeo.setAttribute('position', new THREE.BufferAttribute(spPos, 3))
  spGeo.setAttribute('color', new THREE.BufferAttribute(spCol, 3))
  const glowTex = createGlowTexture(THREE)
  const spMat = new THREE.PointsMaterial({
    size: 0.06, map: glowTex, vertexColors: true, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending,
  })
  const sparks = new THREE.Points(spGeo, spMat)
  sparks.frustumCulled = false
  scene.add(sparks)
  const sparkData: (Mover & { glow: number })[] = Array.from({ length: SP }, () => {
    const d = { u: 0, r: 0, a: 0, speed: rand(0.012, 0.03), s: 1, rx: 0, ry: 0, vr: 0, glow: rand(0.3, 1.0) }
    spawn(d, 0.03, true, 0.6, 2.4)
    return d
  })

  // ---- light at the end of the vessel ----
  const endGlow = new THREE.Sprite(new THREE.SpriteMaterial({
    map: glowTex, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, fog: false,
  }))
  endGlow.scale.setScalar(16)
  scene.add(endGlow)

  const ptr = { x: 0, y: 0, tx: 0, ty: 0 }
  const onPointer = (e: PointerEvent) => {
    ptr.tx = (e.clientX / window.innerWidth - 0.5) * 2
    ptr.ty = (e.clientY / window.innerHeight - 0.5) * 2
  }
  window.addEventListener('pointermove', onPointer, { passive: true })

  const v = new THREE.Vector3()
  const n = new THREE.Vector3()
  const b = new THREE.Vector3()
  const look = new THREE.Vector3()
  const dummy = new THREE.Object3D()
  const sparkTint = new THREE.Color()
  const white = new THREE.Color(1, 1, 1)
  let camU = -1

  const place = (d: Mover, out: any) => {
    sample(d.u, out, n, b)
    const ox = Math.cos(d.a) * d.r
    const oy = Math.sin(d.a) * d.r
    out.x += n.x * ox + b.x * oy
    out.y += n.y * ox + b.y * oy
    out.z += n.z * ox + b.z * oy
    return out
  }
  const recycle = (d: Mover, rMin?: number, rMax?: number) => {
    if (d.u < camU - BEHIND) spawn(d, camU, camU - d.u > 0.02, rMin, rMax) // passed us (or we jumped ahead)
    else if (d.u > camU + AHEAD + 0.03) spawn(d, camU, true, rMin, rMax) // we jumped back
  }

  return {
    resize(w: number, h: number) {
      camera.aspect = w / h
      camera.fov = w / h < 1 ? 82 : 70
      camera.updateProjectionMatrix()
      fx.setSize(w, h)
    },

    render(t: number, dt: number) {
      const p = props.progress
      blendMood(p)
      const hb = heartbeat(t) * mood.pulse

      const u = wallMat.uniforms
      u.uTime.value = t
      u.uColor.value.copy(mood.c)
      u.uDeep.value.copy(mood.d)
      u.uPulse.value = mood.pulse
      u.uScan.value = mood.scan

      // camera glides toward the scroll position
      const target = 0.03 + p * 0.72 + (reduceMotion ? 0 : Math.sin(t * 0.15) * 0.003)
      camU = camU < 0 ? target : camU + (target - camU) * (1 - Math.exp(-dt * 3.5))
      sample(camU, v, n, b)
      ptr.x += (ptr.tx - ptr.x) * 0.05
      ptr.y += (ptr.ty - ptr.y) * 0.05
      v.addScaledVector(n, ptr.y * 0.35).addScaledVector(b, ptr.x * 0.5)
      camera.position.copy(v)
      camera.lookAt(sample(camU + 0.015, look))
      if (!reduceMotion) camera.rotateZ(Math.sin(t * 0.25) * 0.06)

      ambient.color.copy(mood.c)
      ahead.color.copy(mood.c)
      sample(camU + 0.05, ahead.position)

      // pulsatile flow: blood surges with each beat
      const flow = reduceMotion ? 0 : dt * mood.speed * (0.75 + hb * 0.5)

      for (let i = 0; i < COUNT; i++) {
        const d = cellData[i]!
        d.u -= d.speed * flow
        d.rx += d.vr * flow * 8
        d.ry += d.vr * flow * 5
        recycle(d)
        place(d, dummy.position)
        dummy.rotation.set(d.rx, d.ry, 0)
        dummy.scale.setScalar(d.s)
        dummy.updateMatrix()
        cells.setMatrixAt(i, dummy.matrix)
      }
      cells.instanceMatrix.needsUpdate = true

      sparkTint.copy(mood.c).lerp(white, 0.45)
      for (let i = 0; i < SP; i++) {
        const d = sparkData[i]!
        d.u -= d.speed * flow
        recycle(d, 0.6, 2.4)
        place(d, v)
        spPos[i * 3] = v.x
        spPos[i * 3 + 1] = v.y
        spPos[i * 3 + 2] = v.z
        spCol[i * 3] = sparkTint.r * d.glow
        spCol[i * 3 + 1] = sparkTint.g * d.glow
        spCol[i * 3 + 2] = sparkTint.b * d.glow
      }
      spGeo.attributes.position.needsUpdate = true
      spGeo.attributes.color.needsUpdate = true

      sample(Math.min(0.999, camU + 0.09), endGlow.position)
      endGlow.material.color.copy(mood.c)
      endGlow.material.opacity = mood.end * 0.8

      fx.render()
    },

    dispose() {
      window.removeEventListener('pointermove', onPointer)
      fx.dispose()
      wallGeo.dispose(); wallMat.dispose()
      cellGeo.dispose(); cellMat.dispose(); cells.dispose()
      spGeo.dispose(); spMat.dispose()
      glowTex.dispose(); endGlow.material.dispose()
    },
  }
})
</script>
