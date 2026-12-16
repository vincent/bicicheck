// Generates the PWA icons (simple white bike on Bicing red) with no dependencies.
// Run: node scripts/gen-icons.mjs
import { deflateSync, crc32 } from 'node:zlib'
import { writeFileSync } from 'node:fs'

const RED = [215, 25, 32]
const WHITE = [255, 255, 255]

const wheel = (cx, cy) => ({ ring: [cx, cy, 0.17, 0.035] })
const lines = [
  [0.3, 0.62, 0.45, 0.4], [0.45, 0.4, 0.63, 0.4], [0.63, 0.4, 0.7, 0.62],
  [0.45, 0.4, 0.52, 0.62], [0.52, 0.62, 0.63, 0.4], [0.3, 0.62, 0.52, 0.62],
  [0.63, 0.4, 0.67, 0.28], [0.6, 0.28, 0.72, 0.28], [0.42, 0.34, 0.5, 0.34],
]
const rings = [wheel(0.3, 0.62), wheel(0.7, 0.62)].map((w) => w.ring)

function segDist(px, py, [x1, y1, x2, y2]) {
  const dx = x2 - x1, dy = y2 - y1
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / (dx * dx + dy * dy)))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

// Coverage of the white glyph at a point (0..1 space).
function ink(x, y) {
  for (const [cx, cy, r, w] of rings) if (Math.abs(Math.hypot(x - cx, y - cy) - r) < w) return 1
  for (const l of lines) if (segDist(x, y, l) < 0.028) return 1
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

for (const [name, size] of [['icon-192.png', 192], ['icon-512.png', 512], ['apple-touch-icon.png', 180]])
  writeFileSync(new URL(`../public/${name}`, import.meta.url), png(size))
console.log('icons written')
