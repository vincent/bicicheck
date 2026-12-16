// Generates the PWA icons (bike-with-check mark on brand red) with no dependencies.
// Run: node scripts/gen-icons.mjs
import { deflateSync, crc32 } from 'node:zlib'
import { writeFileSync } from 'node:fs'

const RED = [224, 35, 26]
const WHITE = [255, 252, 246]

// Same geometry as public/favicon.svg (64-unit box): [cx, cy, r] rings and line segments.
const rings = [[17, 40, 9.5], [47, 40, 9.5]]
const lines = [
  [17, 40, 27, 27], [27, 27, 41, 27], [41, 27, 43, 31.4], [27, 27, 33, 40], [33, 40, 41, 27],
  [17, 40, 33, 40], [27, 27, 27, 22.5], [23.5, 22.5, 30.5, 22.5], [41, 27, 40, 22], [40, 22, 45.5, 22],
]
const check = [[42.8, 40.5, 46, 43.8], [46, 43.8, 51.8, 36.4]]
const SCALE = 0.7 // glyph fills 70% of the canvas: inside the maskable safe zone

function segDist(px, py, [x1, y1, x2, y2]) {
  const dx = x2 - x1, dy = y2 - y1
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / (dx * dx + dy * dy)))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

// Coverage of the white glyph at a point (0..1 canvas space).
function ink(x, y) {
  const u = ((x - 0.5) / SCALE) * 64 + 32, v = ((y - 0.5) / SCALE) * 64 + 32
  for (const [cx, cy, r] of rings) if (Math.abs(Math.hypot(u - cx, v - cy) - r) < 1.8) return 1
  for (const l of lines) if (segDist(u, v, l) < 1.8) return 1
  for (const l of check) if (segDist(u, v, l) < 1.5) return 1
  return 0
}

function png(size) {
  const SS = 3 // supersampling for smooth edges
  const raw = Buffer.alloc((size * 3 + 1) * size)
  for (let y = 0; y < size; y++) {
    raw[y * (size * 3 + 1)] = 0 // filter: none
    for (let x = 0; x < size; x++) {
      let c = 0
      for (let sy = 0; sy < SS; sy++)
        for (let sx = 0; sx < SS; sx++) c += ink((x + (sx + 0.5) / SS) / size, (y + (sy + 0.5) / SS) / size)
      const a = c / (SS * SS)
      for (let k = 0; k < 3; k++) raw[y * (size * 3 + 1) + 1 + x * 3 + k] = Math.round(RED[k] * (1 - a) + WHITE[k] * a)
    }
  }
  const chunk = (type, data) => {
    const len = Buffer.alloc(4); len.writeUInt32BE(data.length)
    const body = Buffer.concat([Buffer.from(type), data])
    const crc = Buffer.alloc(4); crc.writeUInt32BE(crc32(body))
    return Buffer.concat([len, body, crc])
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(size, 0); ihdr.writeUInt32BE(size, 4)
  ihdr[8] = 8; ihdr[9] = 2 // 8-bit RGB
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', ihdr), chunk('IDAT', deflateSync(raw)), chunk('IEND', Buffer.alloc(0)),
  ])
}

for (const [name, size] of [['icon-192.png', 192], ['icon-512.png', 512], ['icon-maskable-512.png', 512], ['apple-touch-icon.png', 180]])
  writeFileSync(new URL(`../public/${name}`, import.meta.url), png(size))
console.log('icons written')
