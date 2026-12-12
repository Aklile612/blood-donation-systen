// Shared builders for the red-blood-cell look. `THREE` and `ImprovedNoise`
// are passed in so three.js stays out of the server bundle.

interface CellOptions {
  radius?: number
  rings?: number
  segments?: number
}

/** Biconcave disc with a lumpy, mottled surface baked into vertex colours. */
export function createCellGeometry(THREE: any, ImprovedNoise: any, opts: CellOptions = {}) {
  const R = opts.radius ?? 1.5
  const N = opts.rings ?? 120
  const segments = opts.segments ?? 240

  // half-thickness: thin dimple at the centre, thick near the rim, zero at the edge
  const half = (rho: number) => {
    const s = Math.sqrt(Math.max(0, 1 - rho * rho))
    return s * (0.14 + 0.9 * rho * rho - 0.45 * rho ** 4) * (R / 1.5)
  }
  const profile: any[] = []
  for (let i = 0; i <= N; i++) { const rho = i / N; profile.push(new THREE.Vector2(rho * R, half(rho))) }
  for (let i = N; i >= 0; i--) { const rho = i / N; profile.push(new THREE.Vector2(rho * R, -half(rho))) }

  const geometry = new THREE.LatheGeometry(profile, segments)
  geometry.computeVertexNormals()

  const perlin = new ImprovedNoise()
  const fbm = (x: number, y: number, z: number) => {
    let v = 0, a = 0.5, f = 1
    for (let o = 0; o < 4; o++) { v += a * perlin.noise(x * f, y * f, z * f); f *= 2; a *= 0.5 }
    return v
  }

  const pos = geometry.attributes.position
  const nor = geometry.attributes.normal
  const colors: number[] = []
  const rim = new THREE.Color('#9c1324')
  const deep = new THREE.Color('#2e0409')
  const v = new THREE.Vector3()
  for (let i = 0; i < pos.count; i++) {
    v.set(pos.getX(i), pos.getY(i), pos.getZ(i))
    const k = 2.25 / R // keep noise scale constant relative to cell size
    const big = fbm(v.x * k, v.y * k, v.z * k)
    const fine = perlin.noise(v.x * k * 4.7, v.y * k * 4.7, v.z * k * 4.7)
    const disp = (big * 0.03 + fine * 0.008) * R
    pos.setXYZ(i, v.x + nor.getX(i) * disp, v.y + nor.getY(i) * disp, v.z + nor.getZ(i) * disp)

    const radial = Math.min(1, Math.sqrt(v.x * v.x + v.z * v.z) / R)
    const centre = THREE.MathUtils.smoothstep(radial, 0.0, 0.55)
    const mottle = 0.68 + 0.32 * (big * 0.5 + 0.5)
    const c = deep.clone().lerp(rim, 0.32 + 0.68 * centre)
    c.multiplyScalar(mottle)
    colors.push(c.r, c.g, c.b)
  }
  geometry.setAttribute('color', new THREE.Float32BufferAttribute(colors, 3))
  pos.needsUpdate = true
  geometry.computeVertexNormals()
  return geometry
}

export function createCellMaterial(THREE: any) {
  return new THREE.MeshPhysicalMaterial({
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
}

/** Key / rim / fill rig that makes the red read against black. */
export function addCellLights(THREE: any, scene: any) {
  scene.add(new THREE.AmbientLight(0x3a1017, 0.85))
  const key = new THREE.DirectionalLight(0xffe2e2, 2.5)
  key.position.set(-4, 5, 4)
  scene.add(key)
  const rim = new THREE.DirectionalLight(0xff2f45, 1.8)
  rim.position.set(5, -2, -3)
  scene.add(rim)
  const fill = new THREE.PointLight(0xff6a7a, 1.2, 60)
  fill.position.set(3, 2.5, 5)
  scene.add(fill)
}

export const rand = (a: number, b: number) => a + Math.random() * (b - a)
