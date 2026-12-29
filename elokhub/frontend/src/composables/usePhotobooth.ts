import type { PhotoboothTemplateItem } from '../types/elok'

export type PhotoboothLayout = 'strip3' | 'strip4' | 'grid2x2' | 'story1'

export interface PhotoboothOptions {
  imageUrls: string[]
  layout: PhotoboothLayout
  template?: PhotoboothTemplateItem | null
  customLabel: string
  venueLabel?: string
}

export const OFFICIAL_STRIP3_URL = '/photobooth/xpansion-strip3.png'
export const OFFICIAL_STRIP4_URL = '/photobooth/xpansion-strip4.png'
export const OFFICIAL_GRID2X2_URL = '/photobooth/xpansion-grid2x2.png'
export const OFFICIAL_IG_STORY_URL = '/photobooth/xpansion-ig-story.png'

export const DEFAULT_STRIP3_TEMPLATE: PhotoboothTemplateItem = {
  id: 0,
  slug: 'xpansion_strip3',
  name: 'Xpansion 2027 — Strip 3',
  subtitle: 'Bingkai Resmi ASTON Jambi (3 Foto)',
  kind: 'CUSTOM_OVERLAY',
  layout_scope: 'strip3',
  image_url: OFFICIAL_STRIP3_URL,
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_active: true,
  is_default: true,
  sort_order: 1,
}

export const DEFAULT_STRIP4_TEMPLATE: PhotoboothTemplateItem = {
  id: 0,
  slug: 'xpansion_strip4',
  name: 'Xpansion 2027 — Strip 4',
  subtitle: 'Bingkai Resmi ASTON Jambi (4 Foto)',
  kind: 'CUSTOM_OVERLAY',
  layout_scope: 'strip4',
  image_url: OFFICIAL_STRIP4_URL,
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_active: true,
  is_default: false,
  sort_order: 2,
}

export const DEFAULT_GRID_TEMPLATE: PhotoboothTemplateItem = {
  id: 0,
  slug: 'xpansion_grid2x2',
  name: 'Xpansion 2027 — Grid 2×2',
  subtitle: 'Bingkai Resmi ASTON Jambi (Grid 4 Foto)',
  kind: 'CUSTOM_OVERLAY',
  layout_scope: 'grid2x2',
  image_url: OFFICIAL_GRID2X2_URL,
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_active: true,
  is_default: false,
  sort_order: 3,
}

export const DEFAULT_IG_STORY_TEMPLATE: PhotoboothTemplateItem = {
  id: 0,
  slug: 'xpansion_ig_story',
  name: 'Xpansion 2027 — IG Story',
  subtitle: 'Bingkai Resmi IG Story 9:16 (1 Foto)',
  kind: 'CUSTOM_OVERLAY',
  layout_scope: 'story1',
  image_url: OFFICIAL_IG_STORY_URL,
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_active: true,
  is_default: false,
  sort_order: 4,
}

export const DEFAULT_PHOTOBOOTH_TEMPLATE = DEFAULT_STRIP3_TEMPLATE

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

// Exact pixel geometry calibrated to the 3 official XPANSION 2027 PNG frames:
// - Strip 3  : 666×2000
// - Strip 4  : 666×2000
// - Grid 2×2 : 1333×2000
function getCanvasGeometry(layout: PhotoboothLayout) {
  if (layout === 'strip3') {
    // Official Strip 3 (666×2000): border bands x=52..60 & 608..615, y=152..576, 609..1033, 1064..1490
    return {
      isGrid: false,
      W: 666,
      H: 2000,
      slotRadius: 22,
      slots: [
        { x: 55, y: 155, w: 556, h: 418 },
        { x: 55, y: 612, w: 556, h: 418 },
        { x: 55, y: 1068, w: 556, h: 418 },
      ],
      slotsBottomY: 1486,
    }
  }
  if (layout === 'strip4') {
    // Official Strip 4 (666×2000): border bands x=52..59 & 608..616, y=151..487, 515..851, 878..1215, 1242..1576
    return {
      isGrid: false,
      W: 666,
      H: 2000,
      slotRadius: 22,
      slots: [
        { x: 55, y: 154, w: 556, h: 330 },
        { x: 55, y: 518, w: 556, h: 330 },
        { x: 55, y: 881, w: 556, h: 331 },
        { x: 55, y: 1245, w: 556, h: 329 },
      ],
      slotsBottomY: 1574,
    }
  }
  if (layout === 'story1') {
    // Official IG Story 9:16 (1125×2000): 1 full-bleed photo behind transparent PNG overlay
    return {
      isGrid: true,
      W: 1125,
      H: 2000,
      slotRadius: 0,
      slots: [{ x: 0, y: 0, w: 1125, h: 2000 }],
      slotsBottomY: 1465,
    }
  }
  // Official Grid 2×2 (1333×2000):
  // border bands x=33..43..649..657 & 675..685..1292..1300; y=430..439..857..866 & 907..917..1332..1342
  return {
    isGrid: true,
    W: 1333,
    H: 2000,
    slotRadius: 34,
    slots: [
      { x: 38, y: 434, w: 616, h: 428 },
      { x: 680, y: 434, w: 616, h: 428 },
      { x: 38, y: 911, w: 616, h: 427 },
      { x: 680, y: 911, w: 616, h: 427 },
    ],
    slotsBottomY: 1338,
  }
}

async function renderImageTemplateFrame(
  canvas: HTMLCanvasElement,
  imgs: HTMLImageElement[],
  opts: PhotoboothOptions,
  tpl: PhotoboothTemplateItem
) {
  const { isGrid, W, H, slots, slotsBottomY, slotRadius } = getCanvasGeometry(opts.layout)
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')!
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'

  const frameImg = await loadImageCORS(tpl.image_url)
  const borderStart = tpl.border_start || '#B51ED8'
  const borderEnd = tpl.border_end || '#38BDF8'

  if (tpl.kind === 'CUSTOM_OVERLAY') {
    ctx.fillStyle = '#FFFFFF'
    ctx.fillRect(0, 0, W, H)

    // Draw participant photos (or clean numbered slot placeholder if not yet filled) behind transparent windows
    slots.forEach((s, idx) => {
      const img = imgs[idx]
      if (img) {
        drawCoverImage(ctx, img, s.x, s.y, s.w, s.h, slotRadius)
      } else {
        ctx.save()
        const phGrad = ctx.createLinearGradient(s.x, s.y, s.x + s.w, s.y + s.h)
        phGrad.addColorStop(0, '#F5EEFF')
        phGrad.addColorStop(1, '#E8F4FF')
        ctx.fillStyle = phGrad
        drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
        ctx.fill()
        ctx.fillStyle = 'rgba(102, 17, 144, 0.42)'
        ctx.textAlign = 'center'
        ctx.textBaseline = 'middle'
        ctx.font = `800 ${isGrid ? 34 : 26}px system-ui, -apple-system, sans-serif`
        ctx.fillText(`+ FOTO ${idx + 1}`, s.x + s.w / 2, s.y + s.h / 2)
        ctx.restore()
      }
    })

    // Draw official or uploaded transparent PNG overlay cleanly on top
    ctx.drawImage(frameImg, 0, 0, W, H)

    const noteText = opts.customLabel.trim().slice(0, 36)
    if (noteText) {
      ctx.save()
      const fontSize = isGrid ? 28 : 18
      const pillH = isGrid ? 48 : 32
      ctx.font = `800 ${fontSize}px system-ui, -apple-system, sans-serif`
      const nw = Math.min(W - 96, ctx.measureText(noteText).width + (isGrid ? 52 : 36))
      const ny = slotsBottomY + (isGrid ? 44 : 26)
      ctx.fillStyle = 'rgba(255, 255, 255, 0.9)'
      drawRoundedRect(ctx, W / 2 - nw / 2, ny - pillH / 2, nw, pillH, pillH / 2)
      ctx.fill()
      ctx.strokeStyle = 'rgba(147, 51, 234, 0.28)'
      ctx.lineWidth = isGrid ? 2 : 1.5
      ctx.stroke()
      ctx.fillStyle = '#581C87'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText(noteText, W / 2, ny)
      ctx.restore()
    }
    return
  }

  // CUSTOM_BG: uploaded image is full backdrop; rounded gradient-bordered slots render on top
  drawCoverImage(ctx, frameImg, 0, 0, W, H, 0)

  slots.forEach((s, idx) => {
    const img = imgs[idx]
    ctx.save()
    ctx.shadowColor = 'rgba(15, 23, 42, 0.22)'
    ctx.shadowBlur = 18
    ctx.shadowOffsetY = 6
    ctx.fillStyle = '#FFFFFF'
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.fill()
    ctx.restore()

    if (img) {
      drawCoverImage(ctx, img, s.x, s.y, s.w, s.h, slotRadius)
    } else {
      ctx.save()
      const phGrad = ctx.createLinearGradient(s.x, s.y, s.x + s.w, s.y + s.h)
      phGrad.addColorStop(0, '#F5EEFF')
      phGrad.addColorStop(1, '#E8F4FF')
      ctx.fillStyle = phGrad
      drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
      ctx.fill()
      ctx.fillStyle = 'rgba(102, 17, 144, 0.42)'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.font = `800 ${isGrid ? 34 : 26}px system-ui, -apple-system, sans-serif`
      ctx.fillText(`+ FOTO ${idx + 1}`, s.x + s.w / 2, s.y + s.h / 2)
      ctx.restore()
    }

    const borderGrad = ctx.createLinearGradient(s.x, s.y, s.x + s.w, s.y)
    borderGrad.addColorStop(0, borderStart)
    borderGrad.addColorStop(1, borderEnd)
    ctx.strokeStyle = borderGrad
    ctx.lineWidth = isGrid ? 8 : 6
    drawRoundedRect(ctx, s.x, s.y, s.w, s.h, slotRadius)
    ctx.stroke()
  })

  const noteText = opts.customLabel.trim().slice(0, 36)
  if (noteText) {
    const ny = slotsBottomY + (H - slotsBottomY) / 2
    ctx.save()
    ctx.font = `800 ${isGrid ? 28 : 22}px system-ui, -apple-system, sans-serif`
    const nw = Math.min(W - 100, ctx.measureText(noteText).width + 44)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.88)'
    drawRoundedRect(ctx, W / 2 - nw / 2, ny - 24, nw, 48, 24)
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
  const imgs = await Promise.all(
    opts.imageUrls.slice(0, needed).map((u) => loadImageCORS(u).catch(() => null as unknown as HTMLImageElement))
  )

  const officialForLayout =
    opts.layout === 'strip3'
      ? DEFAULT_STRIP3_TEMPLATE
      : opts.layout === 'strip4'
        ? DEFAULT_STRIP4_TEMPLATE
        : DEFAULT_GRID_TEMPLATE

  let tpl = opts.template || officialForLayout

  // When previewing an official XPANSION template under another layout tab, automatically use its matching official PNG
  if (
    (tpl.slug === 'xpansion_strip3' || tpl.slug === 'xpansion_strip4' || tpl.slug === 'xpansion_grid2x2') &&
    tpl.layout_scope !== opts.layout
  ) {
    tpl = officialForLayout
  }

  if (!tpl.image_url) {
    tpl = officialForLayout
  }

  await renderImageTemplateFrame(canvas, imgs, opts, tpl)
}
