export type PhotoboothLayout = 'strip3' | 'strip4' | 'grid2x2'
export type PhotoboothTheme = 'elok_purple' | 'xpansion_starlight' | 'lavender_grid' | 'exciting_night'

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

export async function renderPhotoboothCanvas(
  canvas: HTMLCanvasElement,
  opts: PhotoboothOptions
): Promise<void> {
  const needed = opts.layout === 'strip3' ? 3 : 4
  const imgs = await Promise.all(opts.imageUrls.slice(0, needed).map(loadImageCORS))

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
  const venue = opts.venueLabel?.trim() || 'ASTON Jambi'
  ctx.fillText(`2–3 Jan 2027  ·  ${venue}`, W / 2, footerY + 72)
}
