export type PhotoboothLayout = 'strip3' | 'strip4' | 'grid2x2'
export type PhotoboothTheme =
  | 'xpansion_official'
  | 'elok_purple'
  | 'xpansion_starlight'
  | 'lavender_grid'
  | 'exciting_night'

export interface PhotoboothOptions {
  imageUrls: string[]
  layout: PhotoboothLayout
  theme: PhotoboothTheme
  customLabel: string
  venueLabel?: string
}

export const PHOTOBOOTH_THEMES: {
  id: PhotoboothTheme
  name: string
  subtitle: string
  previewBg: string
  previewAccent: string
  isLight?: boolean
}[] = [
  {
    id: 'xpansion_official',
    name: 'Xpansion Resmi',
    subtitle: 'Bingkai Resmi 2027',
    previewBg: 'linear-gradient(145deg, #F0DEFF 0%, #F7FAFF 48%, #CBE5FF 100%)',
    previewAccent: '#9D1FD6',
    isLight: true,
  },
  {
    id: 'elok_purple',
    name: 'Royal Purple',
    subtitle: 'Ungu Elok & Emas',
    previewBg: 'linear-gradient(145deg, #2B0942 0%, #661190 65%, #911CCB 100%)',
    previewAccent: '#FDE68A',
  },
  {
    id: 'xpansion_starlight',
    name: 'Starlight Navy',
    subtitle: 'Tema Resmi PPT',
    previewBg: 'linear-gradient(145deg, #090D30 0%, #192260 65%, #2B1E6E 100%)',
    previewAccent: '#F5CB5C',
  },
  {
    id: 'lavender_grid',
    name: 'Lavender Grid',
    subtitle: 'Creative Blueprint',
    previewBg: 'linear-gradient(145deg, #F4F2FA 0%, #E6E2F1 100%)',
    previewAccent: '#661190',
    isLight: true,
  },
  {
    id: 'exciting_night',
    name: 'Exciting Night',
    subtitle: 'Edisi Malam & Wisuda',
    previewBg: 'linear-gradient(145deg, #0B0910 0%, #261046 60%, #661190 100%)',
    previewAccent: '#AF6CDA',
  },
]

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

function drawDiamond(ctx: CanvasRenderingContext2D, cx: number, cy: number, size: number, fill: string) {
  ctx.save()
  ctx.fillStyle = fill
  ctx.beginPath()
  ctx.moveTo(cx, cy - size)
  ctx.lineTo(cx + size, cy)
  ctx.lineTo(cx, cy + size)
  ctx.lineTo(cx - size, cy)
  ctx.closePath()
  ctx.fill()
  ctx.restore()
}

function drawSparkleStar(ctx: CanvasRenderingContext2D, cx: number, cy: number, r: number, color: string) {
  ctx.save()
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.moveTo(cx, cy - r)
  ctx.quadraticCurveTo(cx, cy, cx + r, cy)
  ctx.quadraticCurveTo(cx, cy, cx, cy + r)
  ctx.quadraticCurveTo(cx, cy, cx - r, cy)
  ctx.quadraticCurveTo(cx, cy, cx, cy - r)
  ctx.closePath()
  ctx.fill()
  ctx.restore()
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
  drawRoundedRect(ctx, dx, dy, dw, dh, radius)
  ctx.clip()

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

  // Crisp inner geometric stripe bars (stylized E / P diamond mark)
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

function renderOfficialXpansionFrame(
  canvas: HTMLCanvasElement,
  imgs: HTMLImageElement[],
  opts: PhotoboothOptions
) {
  const isGrid = opts.layout === 'grid2x2'
  const W = isGrid ? 1200 : 720
  const H = isGrid ? 1500 : opts.layout === 'strip3' ? 2060 : 2520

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

  // Subtle geometric chevron/diamond edge lines along margins
  ctx.save()
  ctx.strokeStyle = 'rgba(147, 51, 234, 0.085)'
  ctx.lineWidth = 10
  ctx.lineJoin = 'miter'
  const edgeYs = [H * 0.14, H * 0.42, H * 0.72]
  edgeYs.forEach((ey) => {
    // Left margin chevron
    ctx.beginPath()
    ctx.moveTo(-24, ey - 70)
    ctx.lineTo(42, ey)
    ctx.lineTo(-24, ey + 70)
    ctx.stroke()
    // Right margin chevron
    ctx.strokeStyle = 'rgba(56, 189, 248, 0.11)'
    ctx.beginPath()
    ctx.moveTo(W + 24, ey - 85)
    ctx.lineTo(W - 44, ey - 10)
    ctx.lineTo(W + 24, ey + 65)
    ctx.stroke()
    ctx.strokeStyle = 'rgba(147, 51, 234, 0.085)'
  })
  ctx.restore()

  // Bottom-right vibrant purple/blue geometric corner ribbons (iconic motif from official frame)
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

  // Subtle bottom-left sky-blue diagonal sweep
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

  // Left: ELOK CREATIVE INDONESIA
  drawDiamondBrandMark(ctx, -258, 0, 34, '#B01FD5', '#6B21A8', 'creative')
  ctx.textAlign = 'left'
  ctx.fillStyle = '#581C87'
  ctx.font = '800 12.5px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK CREATIVE', -226, -10)
  ctx.fillStyle = '#4C1D95'
  ctx.font = '900 18.5px system-ui, -apple-system, sans-serif'
  ctx.fillText('INDONESIA', -226, 9)

  // Divider 1
  ctx.strokeStyle = 'rgba(148, 163, 184, 0.45)'
  ctx.lineWidth = 1.5
  ctx.beginPath()
  ctx.moveTo(-98, -20)
  ctx.lineTo(-98, 20)
  ctx.stroke()

  // Center: ELOK PRINTING
  drawDiamondBrandMark(ctx, -64, 0, 34, '#38BDF8', '#0284C7', 'printing')
  ctx.fillStyle = '#0284C7'
  ctx.font = '900 22px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK', -32, -8)
  ctx.fillStyle = '#0369A1'
  ctx.font = '800 11px system-ui, -apple-system, sans-serif'
  ctx.fillText('PRINTING', -31, 11)

  // Divider 2
  ctx.beginPath()
  ctx.moveTo(82, -20)
  ctx.lineTo(82, 20)
  ctx.stroke()

  // Right: ASTON JAMBI
  ctx.textAlign = 'center'
  ctx.fillStyle = '#1E3A5F'
  ctx.font = '800 21px Georgia, "Times New Roman", serif'
  drawTrackedText(ctx, 'ASTON', 168, -9, 2.5)
  ctx.fillStyle = '#334155'
  ctx.font = '700 13.5px system-ui, -apple-system, sans-serif'
  drawTrackedText(ctx, 'JAMBI', 168, 11, 3.8)
  ctx.restore()

  // 3. Photo Slots with purple -> sky-blue horizontal gradient border
  const padX = isGrid ? 64 : 56
  const startY = 152
  const gap = isGrid ? 30 : opts.layout === 'strip3' ? 34 : 26
  const slotRadius = 26

  const drawOfficialSlot = (img: HTMLImageElement, x: number, y: number, sw: number, sh: number) => {
    // Soft ambient shadow
    ctx.save()
    ctx.shadowColor = 'rgba(88, 28, 135, 0.12)'
    ctx.shadowBlur = 18
    ctx.shadowOffsetY = 6
    ctx.fillStyle = '#FFFFFF'
    drawRoundedRect(ctx, x, y, sw, sh, slotRadius)
    ctx.fill()
    ctx.restore()

    // Photo clipped inside rounded rectangle
    drawCoverImage(ctx, img, x, y, sw, sh, slotRadius)

    // Signature horizontal purple -> violet -> sky-blue border
    const borderGrad = ctx.createLinearGradient(x, y, x + sw, y)
    borderGrad.addColorStop(0, '#B51ED8')
    borderGrad.addColorStop(0.46, '#7C3AED')
    borderGrad.addColorStop(1, '#38BDF8')
    ctx.strokeStyle = borderGrad
    ctx.lineWidth = 6
    drawRoundedRect(ctx, x, y, sw, sh, slotRadius)
    ctx.stroke()
  }

  let slotsBottomY = startY
  if (isGrid) {
    const slotW = (W - padX * 2 - gap) / 2
    const slotH = 420
    imgs.forEach((img, idx) => {
      const col = idx % 2
      const row = Math.floor(idx / 2)
      const x = padX + col * (slotW + gap)
      const y = startY + row * (slotH + gap)
      drawOfficialSlot(img, x, y, slotW, slotH)
    })
    slotsBottomY = startY + 2 * slotH + gap
  } else {
    const slotW = W - padX * 2
    const slotH = opts.layout === 'strip3' ? 446 : 440
    imgs.forEach((img, idx) => {
      const x = padX
      const y = startY + idx * (slotH + gap)
      drawOfficialSlot(img, x, y, slotW, slotH)
    })
    slotsBottomY = startY + imgs.length * slotH + (imgs.length - 1) * gap
  }

  // 4. Bottom Official XPANSION Hero Artwork
  const footerCenterY = slotsBottomY + (H - slotsBottomY) / 2
  const heroScale = isGrid ? 1.12 : 1.0
  ctx.save()
  ctx.translate(W / 2, footerCenterY - 22)
  ctx.scale(heroScale, heroScale)

  // "ELOK 2027" italic bold above "PAN"
  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  const elokGrad = ctx.createLinearGradient(0, -145, 220, -110)
  elokGrad.addColorStop(0, '#1E3A8A')
  elokGrad.addColorStop(1, '#0284C7')
  ctx.fillStyle = elokGrad
  ctx.font = 'italic 900 32px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK 2027', 12, -110)

  // Stylized geometric outlined "X" (vector polygon matching official XPANSION mark)
  ctx.save()
  ctx.shadowColor = 'rgba(162, 28, 175, 0.22)'
  ctx.shadowBlur = 14
  ctx.shadowOffsetY = 5
  const xGrad = ctx.createLinearGradient(-252, -125, -42, 48)
  xGrad.addColorStop(0, '#A21CAF')
  xGrad.addColorStop(0.52, '#C026D3')
  xGrad.addColorStop(1, '#7C3AED')
  ctx.beginPath()
  // Dynamic slanted bold X polygon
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

  // Stacked heavy italic "PAN" / "SION"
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

  // Optional custom note pill (if participant typed one)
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

  // "———  ANNUAL MEETING  ———"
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

  // "2–3 JANUARI 2027 • ASTON HOTEL JAMBI"
  ctx.fillStyle = '#334155'
  ctx.font = '800 18.5px system-ui, -apple-system, sans-serif'
  drawTrackedText(ctx, '2-3 JANUARI 2027  •  ASTON HOTEL JAMBI', 0, ruleY + 34, 1.4)

  ctx.restore()
}

export async function renderPhotoboothCanvas(
  canvas: HTMLCanvasElement,
  opts: PhotoboothOptions
): Promise<void> {
  const needed = opts.layout === 'strip3' ? 3 : 4
  const imgs = await Promise.all(opts.imageUrls.slice(0, needed).map(loadImageCORS))

  if (opts.theme === 'xpansion_official') {
    renderOfficialXpansionFrame(canvas, imgs, opts)
    return
  }

  const isGrid = opts.layout === 'grid2x2'
  const W = isGrid ? 1200 : 720
  const H = isGrid ? 1420 : opts.layout === 'strip3' ? 1980 : 2460

  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')!

  const bgGrad = ctx.createLinearGradient(0, 0, W, H)
  let textPrimary = '#FFFFFF'
  let textMuted = '#E9D5FF'
  let textAccent = '#FDE68A'
  let frameBorder = '#FDE68A'
  let slotBorder = 'rgba(253, 230, 138, 0.55)'

  if (opts.theme === 'elok_purple') {
    bgGrad.addColorStop(0, '#2B0942')
    bgGrad.addColorStop(0.55, '#661190')
    bgGrad.addColorStop(1, '#911CCB')
  } else if (opts.theme === 'xpansion_starlight') {
    bgGrad.addColorStop(0, '#090D30')
    bgGrad.addColorStop(0.5, '#192260')
    bgGrad.addColorStop(1, '#261758')
    textMuted = '#B6C0EA'
    textAccent = '#F5CB5C'
    frameBorder = '#F5CB5C'
    slotBorder = 'rgba(245, 203, 92, 0.7)'
  } else if (opts.theme === 'lavender_grid') {
    bgGrad.addColorStop(0, '#F4F2FA')
    bgGrad.addColorStop(1, '#E6E2F1')
    textPrimary = '#2B0942'
    textMuted = '#6B5B7B'
    textAccent = '#661190'
    frameBorder = '#911CCB'
    slotBorder = 'rgba(102, 17, 144, 0.25)'
  } else {
    bgGrad.addColorStop(0, '#0B0910')
    bgGrad.addColorStop(0.55, '#261046')
    bgGrad.addColorStop(1, '#661190')
    textMuted = '#E9D5FF'
    textAccent = '#FDE68A'
    frameBorder = '#AF6CDA'
    slotBorder = 'rgba(175, 108, 218, 0.6)'
  }

  ctx.fillStyle = bgGrad
  ctx.fillRect(0, 0, W, H)

  // Subtle architectural grid for Lavender & Royal Purple
  if (opts.theme === 'lavender_grid' || opts.theme === 'elok_purple') {
    ctx.strokeStyle = opts.theme === 'lavender_grid' ? 'rgba(102, 17, 144, 0.065)' : 'rgba(255, 255, 255, 0.05)'
    ctx.lineWidth = 1
    for (let x = 0; x < W; x += 36) {
      ctx.beginPath()
      ctx.moveTo(x, 0)
      ctx.lineTo(x, H)
      ctx.stroke()
    }
    for (let y = 0; y < H; y += 36) {
      ctx.beginPath()
      ctx.moveTo(0, y)
      ctx.lineTo(W, y)
      ctx.stroke()
    }
  }

  // Starlight ornaments for Xpansion Starlight & Exciting Night
  if (opts.theme === 'xpansion_starlight' || opts.theme === 'exciting_night') {
    const stars = [
      [88, 90, 12],
      [W - 92, 110, 10],
      [64, H / 2 - 140, 9],
      [W - 68, H / 2 + 180, 11],
      [96, H - 150, 10],
      [W - 102, H - 120, 13],
    ]
    stars.forEach(([sx, sy, sr]) => drawSparkleStar(ctx, sx, sy, sr, 'rgba(253, 230, 138, 0.55)'))
  }

  // Outer Frame Border (+ inner double border for Starlight PPT feel)
  ctx.strokeStyle = frameBorder
  ctx.lineWidth = 4
  drawRoundedRect(ctx, 22, 22, W - 44, H - 44, 30)
  ctx.stroke()

  if (opts.theme === 'xpansion_starlight') {
    ctx.strokeStyle = 'rgba(182, 192, 234, 0.4)'
    ctx.lineWidth = 2
    drawRoundedRect(ctx, 34, 34, W - 68, H - 68, 24)
    ctx.stroke()
    drawDiamond(ctx, 26, 26, 10, '#F5CB5C')
    drawDiamond(ctx, W - 26, 26, 10, '#F5CB5C')
    drawDiamond(ctx, 26, H - 26, 10, '#F5CB5C')
    drawDiamond(ctx, W - 26, H - 26, 10, '#F5CB5C')
  }

  // Top Header
  ctx.textAlign = 'center'
  ctx.fillStyle = textAccent
  ctx.font = 'bold 26px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK 2027  ·  XPANSION', W / 2, 82)

  ctx.fillStyle = textPrimary
  ctx.font = '600 17px system-ui, -apple-system, sans-serif'
  ctx.fillText('ANNUAL MEETING PHOTOBOOTH', W / 2, 114)

  // Photo Slots
  const padX = 56
  const startY = 148
  const gap = 26

  if (isGrid) {
    const slotW = (W - padX * 2 - gap) / 2
    const slotH = 510
    imgs.forEach((img, idx) => {
      const col = idx % 2
      const row = Math.floor(idx / 2)
      const x = padX + col * (slotW + gap)
      const y = startY + row * (slotH + gap)
      drawCoverImage(ctx, img, x, y, slotW, slotH, 24)
      ctx.strokeStyle = slotBorder
      ctx.lineWidth = 3
      drawRoundedRect(ctx, x, y, slotW, slotH, 24)
      ctx.stroke()
    })
  } else {
    const slotW = W - padX * 2
    const slotH = opts.layout === 'strip3' ? 500 : 480
    imgs.forEach((img, idx) => {
      const x = padX
      const y = startY + idx * (slotH + gap)
      drawCoverImage(ctx, img, x, y, slotW, slotH, 26)
      ctx.strokeStyle = slotBorder
      ctx.lineWidth = 3
      drawRoundedRect(ctx, x, y, slotW, slotH, 26)
      ctx.stroke()
    })
  }

  // Footer Brand & Custom Note
  const footerY = H - 124
  if (opts.customLabel.trim()) {
    ctx.fillStyle = textAccent
    ctx.font = 'bold 24px system-ui, -apple-system, sans-serif'
    ctx.fillText(opts.customLabel.trim().slice(0, 36), W / 2, footerY)
  }
  ctx.fillStyle = textPrimary
  ctx.font = 'bold 20px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK CREATIVE INDONESIA', W / 2, footerY + 42)
  ctx.fillStyle = textMuted
  ctx.font = '500 16px system-ui, -apple-system, sans-serif'
  const venue = opts.venueLabel?.trim() || 'Jambi'
  ctx.fillText(`2–3 Jan 2027  ·  ${venue}`, W / 2, footerY + 72)
}
