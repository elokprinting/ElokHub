import type { PhotoboothTemplateItem } from '../types/elok'

export type PhotoboothLayout = 'strip3' | 'strip4' | 'grid2x2'

export interface PhotoboothOptions {
  imageUrls: string[]
  layout: PhotoboothLayout
  template?: PhotoboothTemplateItem | null
  customLabel: string
  venueLabel?: string
}

export const DEFAULT_PHOTOBOOTH_TEMPLATE: PhotoboothTemplateItem = {
  id: 0,
  slug: 'xpansion_official',
  name: 'Xpansion Resmi 2027',
  subtitle: 'Bingkai Resmi ASTON Jambi',
  kind: 'BUILTIN_XPANSION',
  layout_scope: 'ALL',
  image_url: '',
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_active: true,
  is_default: true,
  sort_order: 1,
}

function loadImageCORS(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    if (!src.startsWith('blob:') && !src.startsWith('data:')) {
      img.crossOrigin = 'anonymous'
    }
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('Gagal memuat gambar untuk Photobooth'))
    img.src = src
  })
}

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

function drawCoverImage(
  ctx: CanvasRenderingContext2D,
  img: HTMLImageElement,
  dx: number,
  dy: number,
  dw: number,
  dh: number,
  radius: number
) {
  ctx.save()
  if (radius > 0) {
    drawRoundedRect(ctx, dx, dy, dw, dh, radius)
    ctx.clip()
  }

  const imgRatio = img.width / img.height
  const boxRatio = dw / dh
  let sx = 0
  let sy = 0
  let sw = img.width
  let sh = img.height

  if (imgRatio > boxRatio) {
    sw = img.height * boxRatio
    sx = (img.width - sw) / 2
  } else {
    sh = img.width / boxRatio
    sy = (img.height - sh) / 2
  }

  ctx.drawImage(img, sx, sy, sw, sh, dx, dy, dw, dh)
  ctx.restore()
}

function drawDiamondBrandMark(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  size: number,
  colorA: string,
  colorB: string,
  variant: 'creative' | 'printing'
) {
  ctx.save()
  ctx.translate(cx, cy)
  ctx.rotate(Math.PI / 4)
  const half = size / 2
  const g = ctx.createLinearGradient(-half, -half, half, half)
  g.addColorStop(0, colorA)
  g.addColorStop(1, colorB)
  ctx.fillStyle = g
  drawRoundedRect(ctx, -half, -half, size, size, size * 0.2)
  ctx.fill()

  ctx.strokeStyle = '#FFFFFF'
  ctx.lineWidth = Math.max(2.5, size * 0.13)
  ctx.lineCap = 'round'
  if (variant === 'creative') {
    ctx.beginPath()
    ctx.moveTo(-half * 0.48, -half * 0.42)
    ctx.lineTo(half * 0.48, -half * 0.42)
    ctx.moveTo(-half * 0.48, 0)
    ctx.lineTo(half * 0.26, 0)
    ctx.moveTo(-half * 0.48, half * 0.42)
    ctx.lineTo(half * 0.48, half * 0.42)
    ctx.moveTo(-half * 0.48, -half * 0.42)
    ctx.lineTo(-half * 0.48, half * 0.42)
    ctx.stroke()
  } else {
    ctx.beginPath()
    ctx.moveTo(-half * 0.46, -half * 0.44)
    ctx.lineTo(half * 0.44, -half * 0.44)
    ctx.lineTo(half * 0.44, half * 0.04)
    ctx.lineTo(-half * 0.46, half * 0.04)
    ctx.moveTo(-half * 0.46, -half * 0.44)
    ctx.lineTo(-half * 0.46, half * 0.46)
    ctx.moveTo(0, half * 0.44)
    ctx.lineTo(half * 0.44, half * 0.44)
    ctx.stroke()
  }
  ctx.restore()
}

function drawTrackedText(
  ctx: CanvasRenderingContext2D,
  text: string,
  cx: number,
  y: number,
  spacing: number
) {
  const chars = Array.from(text)
  const widths = chars.map((ch) => ctx.measureText(ch).width)
  const totalW = widths.reduce((a, b) => a + b, 0) + Math.max(0, chars.length - 1) * spacing
  let x = cx - totalW / 2
  ctx.save()
  ctx.textAlign = 'left'
  chars.forEach((ch, idx) => {
    ctx.fillText(ch, x, y)
    x += widths[idx] + spacing
  })
  ctx.restore()
}

function getCanvasGeometry(layout: PhotoboothLayout) {
  const isGrid = layout === 'grid2x2'
  const W = isGrid ? 1200 : 720
  const H = isGrid ? 1500 : layout === 'strip3' ? 2060 : 2520
  const padX = isGrid ? 64 : 56
  const startY = 152
  const gap = isGrid ? 30 : layout === 'strip3' ? 34 : 26
  const slotW = isGrid ? (W - padX * 2 - gap) / 2 : W - padX * 2
  const slotH = isGrid ? 420 : layout === 'strip3' ? 446 : 440
  const slots: { x: number; y: number; w: number; h: number }[] = []
  if (isGrid) {
    for (let idx = 0; idx < 4; idx++) {
      const col = idx % 2
      const row = Math.floor(idx / 2)
      slots.push({ x: padX + col * (slotW + gap), y: startY + row * (slotH + gap), w: slotW, h: slotH })
    }
  } else {
    const count = layout === 'strip3' ? 3 : 4
    for (let idx = 0; idx < count; idx++) {
      slots.push({ x: padX, y: startY + idx * (slotH + gap), w: slotW, h: slotH })
    }
  }
  const last = slots[slots.length - 1]
  const slotsBottomY = last ? last.y + last.h : startY
  return { isGrid, W, H, slots, slotsBottomY }
}

function renderOfficialXpansionFrame(
  canvas: HTMLCanvasElement,
  imgs: HTMLImageElement[],
  opts: PhotoboothOptions,
  tpl: PhotoboothTemplateItem
) {
  const { isGrid, W, H, slots, slotsBottomY } = getCanvasGeometry(opts.layout)
  const borderStart = tpl.border_start || '#B51ED8'
  const borderEnd = tpl.border_end || '#38BDF8'

  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')!

  // 1. Soft pastel lavender -> white -> sky-blue diagonal backdrop
  const baseGrad = ctx.createLinearGradient(0, 0, W, H)
  baseGrad.addColorStop(0, '#EFE0FF')
  baseGrad.addColorStop(0.24, '#F7F5FF')
  baseGrad.addColorStop(0.52, '#EDF6FF')
  baseGrad.addColorStop(0.78, '#D7ECFF')
  baseGrad.addColorStop(1, '#E2D4FF')
  ctx.fillStyle = baseGrad
  ctx.fillRect(0, 0, W, H)

  // Soft pastel color blooms matching the official print gradient
  const drawBloom = (bx: number, by: number, br: number, inner: string, outer: string) => {
    const rg = ctx.createRadialGradient(bx, by, 0, bx, by, br)
    rg.addColorStop(0, inner)
    rg.addColorStop(1, outer)
    ctx.fillStyle = rg
    ctx.fillRect(0, 0, W, H)
  }
  drawBloom(W * 0.92, H * 0.06, W * 0.55, 'rgba(192, 132, 252, 0.28)', 'rgba(192, 132, 252, 0)')
  drawBloom(W * 0.08, H * 0.28, W * 0.55, 'rgba(216, 180, 254, 0.25)', 'rgba(216, 180, 254, 0)')
  drawBloom(W * 0.96, H * 0.44, W * 0.62, 'rgba(96, 165, 250, 0.24)', 'rgba(96, 165, 250, 0)')
  drawBloom(W * 0.06, H * 0.88, W * 0.64, 'rgba(56, 189, 248, 0.28)', 'rgba(56, 189, 248, 0)')
  drawBloom(W * 0.94, H * 0.86, W * 0.58, 'rgba(168, 85, 247, 0.28)', 'rgba(168, 85, 247, 0)')

  // Subtle geometric chevron edge lines along margins
  ctx.save()
  ctx.strokeStyle = 'rgba(147, 51, 234, 0.085)'
  ctx.lineWidth = 10
  ctx.lineJoin = 'miter'
  ;[H * 0.14, H * 0.42, H * 0.72].forEach((ey) => {
    ctx.beginPath()
    ctx.moveTo(-24, ey - 70)
    ctx.lineTo(42, ey)
    ctx.lineTo(-24, ey + 70)
    ctx.stroke()

    ctx.strokeStyle = 'rgba(56, 189, 248, 0.11)'
    ctx.beginPath()
    ctx.moveTo(W + 24, ey - 85)
    ctx.lineTo(W - 44, ey - 10)
    ctx.lineTo(W + 24, ey + 65)
    ctx.stroke()
    ctx.strokeStyle = 'rgba(147, 51, 234, 0.085)'
  })
  ctx.restore()

  // Bottom-right vibrant purple/blue geometric corner ribbons
  ctx.save()
  const ribGrad1 = ctx.createLinearGradient(W * 0.42, H, W, H - 150)
  ribGrad1.addColorStop(0, 'rgba(147, 51, 234, 0.35)')
  ribGrad1.addColorStop(0.5, 'rgba(192, 38, 211, 0.68)')
  ribGrad1.addColorStop(1, 'rgba(168, 30, 212, 0.9)')
  ctx.fillStyle = ribGrad1
  ctx.beginPath()
  ctx.moveTo(W * 0.42, H)
  ctx.lineTo(W * 0.78, H - 56)
  ctx.lineTo(W, H - 152)
  ctx.lineTo(W, H - 106)
  ctx.lineTo(W * 0.84, H - 36)
  ctx.lineTo(W * 0.64, H)
  ctx.closePath()
  ctx.fill()

  const ribGrad2 = ctx.createLinearGradient(W * 0.72, H - 72, W, H)
  ribGrad2.addColorStop(0, 'rgba(168, 30, 212, 0.82)')
  ribGrad2.addColorStop(1, 'rgba(124, 58, 237, 0.52)')
  ctx.fillStyle = ribGrad2
  ctx.beginPath()
  ctx.moveTo(W * 0.72, H - 72)
  ctx.lineTo(W * 0.82, H - 72)
  ctx.lineTo(W * 0.94, H)
  ctx.lineTo(W * 0.84, H)
  ctx.closePath()
  ctx.fill()

  const blGrad = ctx.createLinearGradient(0, H - 130, W * 0.32, H)
  blGrad.addColorStop(0, 'rgba(56, 189, 248, 0.24)')
  blGrad.addColorStop(1, 'rgba(56, 189, 248, 0)')
  ctx.fillStyle = blGrad
  ctx.beginPath()
  ctx.moveTo(0, H - 120)
  ctx.lineTo(W * 0.28, H)
  ctx.lineTo(0, H)
  ctx.closePath()
  ctx.fill()
  ctx.restore()

  // 2. Top Official Brand Lockup: ELOK CREATIVE INDONESIA | ELOK PRINTING | ASTON JAMBI
  ctx.save()
  const hdrScale = isGrid ? 1.24 : 1.0
  ctx.translate(W / 2, 86)
  ctx.scale(hdrScale, hdrScale)
  ctx.textBaseline = 'middle'

  drawDiamondBrandMark(ctx, -258, 0, 34, '#B01FD5', '#6B21A8', 'creative')
  ctx.textAlign = 'left'
  ctx.fillStyle = '#581C87'
  ctx.font = '800 12.5px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK CREATIVE', -226, -10)
  ctx.fillStyle = '#4C1D95'
  ctx.font = '900 18.5px system-ui, -apple-system, sans-serif'
  ctx.fillText('INDONESIA', -226, 9)

  ctx.strokeStyle = 'rgba(148, 163, 184, 0.45)'
  ctx.lineWidth = 1.5
  ctx.beginPath()
  ctx.moveTo(-98, -20)
  ctx.lineTo(-98, 20)
  ctx.stroke()

  drawDiamondBrandMark(ctx, -64, 0, 34, '#38BDF8', '#0284C7', 'printing')
  ctx.fillStyle = '#0284C7'
  ctx.font = '900 22px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK', -32, -8)
  ctx.fillStyle = '#0369A1'
  ctx.font = '800 11px system-ui, -apple-system, sans-serif'
  ctx.fillText('PRINTING', -31, 11)

  ctx.beginPath()
  ctx.moveTo(82, -20)
  ctx.lineTo(82, 20)
  ctx.stroke()

  ctx.textAlign = 'center'
  ctx.fillStyle = '#1E3A5F'
  ctx.font = '800 21px Georgia, "Times New Roman", serif'
  drawTrackedText(ctx, 'ASTON', 168, -9, 2.5)
  ctx.fillStyle = '#334155'
  ctx.font = '700 13.5px system-ui, -apple-system, sans-serif'
  drawTrackedText(ctx, 'JAMBI', 168, 11, 3.8)
  ctx.restore()

  // 3. Photo Slots with purple -> sky-blue horizontal gradient border
  const slotRadius = 26
  slots.forEach((s, idx) => {
    const img = imgs[idx]
    if (!img) return
    ctx.save()
    ctx.shadowColor = 'rgba(88, 28, 135, 0.12)'
    ctx.shadowBlur = 18
    ctx.shadowOffsetY = 6
    ctx.fillStyle = '#FFFFFF'
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.fill()
    ctx.restore()

    drawCoverImage(ctx, img, s.x, s.y, s.w, s.h, slotRadius)

    const borderGrad = ctx.createLinearGradient(s.x, s.y, s.x + s.w, s.y)
    borderGrad.addColorStop(0, borderStart)
    borderGrad.addColorStop(0.5, '#7C3AED')
    borderGrad.addColorStop(1, borderEnd)
    ctx.strokeStyle = borderGrad
    ctx.lineWidth = 6
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.stroke()
  })

  // 4. Bottom Official XPANSION Hero Artwork
  const footerCenterY = slotsBottomY + (H - slotsBottomY) / 2
  const heroScale = isGrid ? 1.12 : 1.0
  ctx.save()
  ctx.translate(W / 2, footerCenterY - 22)
  ctx.scale(heroScale, heroScale)

  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  const elokGrad = ctx.createLinearGradient(0, -145, 220, -110)
  elokGrad.addColorStop(0, '#1E3A8A')
  elokGrad.addColorStop(1, '#0284C7')
  ctx.fillStyle = elokGrad
  ctx.font = 'italic 900 32px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK 2027', 12, -110)

  ctx.save()
  ctx.shadowColor = 'rgba(162, 28, 175, 0.22)'
  ctx.shadowBlur = 14
  ctx.shadowOffsetY = 5
  const xGrad = ctx.createLinearGradient(-252, -125, -42, 48)
  xGrad.addColorStop(0, '#A21CAF')
  xGrad.addColorStop(0.52, '#C026D3')
  xGrad.addColorStop(1, '#7C3AED')
  ctx.beginPath()
  ctx.moveTo(-212, -104)
  ctx.lineTo(-148, -104)
  ctx.lineTo(-124, -68)
  ctx.lineTo(-68, -126)
  ctx.lineTo(-10, -126)
  ctx.lineTo(-96, -34)
  ctx.lineTo(-44, 42)
  ctx.lineTo(-108, 42)
  ctx.lineTo(-136, 0)
  ctx.lineTo(-190, 56)
  ctx.lineTo(-248, 56)
  ctx.lineTo(-162, -32)
  ctx.closePath()
  ctx.fillStyle = '#FFFFFF'
  ctx.fill()
  ctx.lineWidth = 10
  ctx.lineJoin = 'miter'
  ctx.strokeStyle = xGrad
  ctx.stroke()
  ctx.restore()

  const panGrad = ctx.createLinearGradient(-30, -100, 240, 12)
  panGrad.addColorStop(0, '#1D4ED8')
  panGrad.addColorStop(0.55, '#0284C7')
  panGrad.addColorStop(1, '#38BDF8')
  ctx.fillStyle = panGrad
  ctx.font = 'italic 900 94px system-ui, -apple-system, sans-serif'
  ctx.fillText('PAN', -16, -24)

  const sionGrad = ctx.createLinearGradient(-72, 10, 235, 96)
  sionGrad.addColorStop(0, '#1E3A8A')
  sionGrad.addColorStop(0.5, '#1D4ED8')
  sionGrad.addColorStop(1, '#0EA5E9')
  ctx.fillStyle = sionGrad
  ctx.font = 'italic 900 92px system-ui, -apple-system, sans-serif'
  ctx.fillText('SION', -72, 62)

  const noteText = opts.customLabel.trim().slice(0, 36)
  const ruleY = noteText ? 116 : 104
  if (noteText) {
    ctx.font = '700 17px system-ui, -apple-system, sans-serif'
    const nw = Math.min(480, ctx.measureText(noteText).width + 32)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.78)'
    drawRoundedRect(ctx, -nw / 2, 74, nw, 28, 14)
    ctx.fill()
    ctx.strokeStyle = 'rgba(147, 51, 234, 0.25)'
    ctx.lineWidth = 1.5
    ctx.stroke()
    ctx.fillStyle = '#6B21A8'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(noteText, 0, 88)
  }

  ctx.textBaseline = 'middle'
  ctx.strokeStyle = 'rgba(100, 116, 139, 0.55)'
  ctx.lineWidth = 2
  ctx.beginPath()
  ctx.moveTo(-244, ruleY)
  ctx.lineTo(-144, ruleY)
  ctx.moveTo(144, ruleY)
  ctx.lineTo(244, ruleY)
  ctx.stroke()

  ctx.fillStyle = '#1E3A8A'
  ctx.font = '800 20px system-ui, -apple-system, sans-serif'
  drawTrackedText(ctx, 'ANNUAL MEETING', 0, ruleY, 3.2)

  ctx.fillStyle = '#334155'
  ctx.font = '800 18.5px system-ui, -apple-system, sans-serif'
  drawTrackedText(ctx, '2-3 JANUARI 2027  •  ASTON HOTEL JAMBI', 0, ruleY + 34, 1.4)

  ctx.restore()
}

async function renderCustomTemplateFrame(
  canvas: HTMLCanvasElement,
  imgs: HTMLImageElement[],
  opts: PhotoboothOptions,
  tpl: PhotoboothTemplateItem
) {
  const { W, H, slots, slotsBottomY } = getCanvasGeometry(opts.layout)
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')!

  const frameImg = await loadImageCORS(tpl.image_url)
  const borderStart = tpl.border_start || '#B51ED8'
  const borderEnd = tpl.border_end || '#38BDF8'

  if (tpl.kind === 'CUSTOM_OVERLAY') {
    // White clean base behind transparent PNG slots
    ctx.fillStyle = '#FFFFFF'
    ctx.fillRect(0, 0, W, H)

    // Draw participant photos in slots underneath the PNG overlay
    slots.forEach((s, idx) => {
      const img = imgs[idx]
      if (!img) return
      drawCoverImage(ctx, img, s.x, s.y, s.w, s.h, 20)
    })

    // Draw uploaded PNG frame on top
    ctx.drawImage(frameImg, 0, 0, W, H)

    // Optional participant note pill cleanly tucked near bottom
    const noteText = opts.customLabel.trim().slice(0, 36)
    if (noteText) {
      ctx.save()
      ctx.font = '700 20px system-ui, -apple-system, sans-serif'
      const nw = Math.min(W - 100, ctx.measureText(noteText).width + 40)
      const ny = H - 64
      ctx.fillStyle = 'rgba(255, 255, 255, 0.88)'
      drawRoundedRect(ctx, W / 2 - nw / 2, ny - 20, nw, 40, 20)
      ctx.fill()
      ctx.fillStyle = '#2B0942'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText(noteText, W / 2, ny)
      ctx.restore()
    }
    return
  }

  // CUSTOM_BG: uploaded image is the full backdrop; photo slots render cleanly on top
  drawCoverImage(ctx, frameImg, 0, 0, W, H, 0)

  const slotRadius = 26
  slots.forEach((s, idx) => {
    const img = imgs[idx]
    if (!img) return
    ctx.save()
    ctx.shadowColor = 'rgba(15, 23, 42, 0.22)'
    ctx.shadowBlur = 18
    ctx.shadowOffsetY = 6
    ctx.fillStyle = '#FFFFFF'
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.fill()
    ctx.restore()

    drawCoverImage(ctx, img, s.x, s.y, s.w, s.h, slotRadius)

    const borderGrad = ctx.createLinearGradient(s.x, s.y, s.x + s.w, s.y)
    borderGrad.addColorStop(0, borderStart)
    borderGrad.addColorStop(1, borderEnd)
    ctx.strokeStyle = borderGrad
    ctx.lineWidth = 6
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.stroke()
  })

  const noteText = opts.customLabel.trim().slice(0, 36)
  if (noteText) {
    const ny = slotsBottomY + (H - slotsBottomY) / 2
    ctx.save()
    ctx.font = '800 22px system-ui, -apple-system, sans-serif'
    const nw = Math.min(W - 100, ctx.measureText(noteText).width + 44)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.88)'
    drawRoundedRect(ctx, W / 2 - nw / 2, ny - 22, nw, 44, 22)
    ctx.fill()
    ctx.fillStyle = '#2B0942'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(noteText, W / 2, ny)
    ctx.restore()
  }
}

export function createSampleBoothImages(): string[] {
  const palettes: [string, string, string][] = [
    ['#661190', '#38BDF8', 'MOMEN 1'],
    ['#7C3AED', '#F472B6', 'MOMEN 2'],
    ['#0284C7', '#A855F7', 'MOMEN 3'],
    ['#4F46E5', '#22D3EE', 'MOMEN 4'],
  ]
  return palettes.map(([c1, c2, label]) => {
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="480" viewBox="0 0 640 480">
      <defs>
        <linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="${c1}"/>
          <stop offset="100%" stop-color="${c2}"/>
        </linearGradient>
      </defs>
      <rect width="640" height="480" fill="url(#g)"/>
      <circle cx="520" cy="110" r="120" fill="rgba(255,255,255,0.14)"/>
      <circle cx="130" cy="390" r="140" fill="rgba(255,255,255,0.12)"/>
      <text x="320" y="252" text-anchor="middle" fill="#FFFFFF" font-family="system-ui,sans-serif" font-size="38" font-weight="800" letter-spacing="4">${label}</text>
    </svg>`
    return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
  })
}

export async function renderPhotoboothCanvas(
  canvas: HTMLCanvasElement,
  opts: PhotoboothOptions
): Promise<void> {
  const needed = opts.layout === 'strip3' ? 3 : 4
  const imgs = await Promise.all(opts.imageUrls.slice(0, needed).map(loadImageCORS))
  const tpl = opts.template || DEFAULT_PHOTOBOOTH_TEMPLATE

  if (tpl.kind !== 'BUILTIN_XPANSION' && tpl.image_url) {
    await renderCustomTemplateFrame(canvas, imgs, opts, tpl)
    return
  }

  renderOfficialXpansionFrame(canvas, imgs, opts, tpl)
}
