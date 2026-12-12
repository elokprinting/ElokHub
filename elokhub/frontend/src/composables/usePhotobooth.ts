export type PhotoboothLayout = 'strip3' | 'strip4' | 'grid2x2'
export type PhotoboothTheme = 'elok_purple' | 'lavender_gold' | 'midnight_xpansion'

export interface PhotoboothOptions {
  imageUrls: string[]
  layout: PhotoboothLayout
  theme: PhotoboothTheme
  customLabel: string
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

  // Theme Colors
  let bgGrad = ctx.createLinearGradient(0, 0, W, H)
  let textPrimary = '#FFFFFF'
  let textAccent = '#FDE68A'
  let slotBorder = 'rgba(253, 230, 138, 0.55)'

  if (opts.theme === 'elok_purple') {
    bgGrad.addColorStop(0, '#2B0942')
    bgGrad.addColorStop(0.55, '#661190')
    bgGrad.addColorStop(1, '#911CCB')
  } else if (opts.theme === 'lavender_gold') {
    bgGrad.addColorStop(0, '#F4F2FA')
    bgGrad.addColorStop(1, '#E6E2F1')
    textPrimary = '#2B0942'
    textAccent = '#661190'
    slotBorder = 'rgba(102, 17, 144, 0.25)'
  } else {
    bgGrad.addColorStop(0, '#0B0910')
    bgGrad.addColorStop(0.6, '#1D1138')
    bgGrad.addColorStop(1, '#4C0D6B')
  }

  ctx.fillStyle = bgGrad
  ctx.fillRect(0, 0, W, H)

  // Subtle architectural grid for Lavender theme
  if (opts.theme === 'lavender_gold') {
    ctx.strokeStyle = 'rgba(102, 17, 144, 0.06)'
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

  // Outer Frame Border
  ctx.strokeStyle = textAccent
  ctx.lineWidth = 4
  drawRoundedRect(ctx, 22, 22, W - 44, H - 44, 30)
  ctx.stroke()

  // Top Header
  ctx.textAlign = 'center'
  ctx.fillStyle = textAccent
  ctx.font = 'bold 24px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK 2027  ·  XPANSION', W / 2, 82)

  ctx.fillStyle = textPrimary
  ctx.font = '600 18px system-ui, -apple-system, sans-serif'
  ctx.fillText('ANNUAL MEETING PHOTOBOOTH', W / 2, 114)

  // Draw Photo Slots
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
  const footerY = H - 120
  if (opts.customLabel.trim()) {
    ctx.fillStyle = textPrimary
    ctx.font = 'bold 26px system-ui, -apple-system, sans-serif'
    ctx.fillText(opts.customLabel.trim().slice(0, 36), W / 2, footerY)
  }
  ctx.fillStyle = textAccent
  ctx.font = 'bold 20px system-ui, -apple-system, sans-serif'
  ctx.fillText('ELOK CREATIVE INDONESIA  ·  ELOK PRINTING', W / 2, footerY + 42)
  ctx.fillStyle = textPrimary
  ctx.font = '500 16px system-ui, -apple-system, sans-serif'
  ctx.fillText('2 – 3 JANUARI 2027  ·  JAMBI', W / 2, footerY + 72)
}
