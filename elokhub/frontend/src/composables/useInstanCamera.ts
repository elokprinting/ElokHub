import { ref, onUnmounted } from 'vue'

export function useInstanCamera() {
  const videoEl = ref<HTMLVideoElement | null>(null)
  const facingMode = ref<'user' | 'environment'>('environment')
  const streamActive = ref(false)
  const cameraError = ref('')
  const countdownSec = ref(0)
  const timerEnabled = ref(false)
  let currentStream: MediaStream | null = null

  async function startCamera() {
    stopCamera()
    cameraError.value = ''
    if (!navigator.mediaDevices || typeof navigator.mediaDevices.getUserMedia !== 'function') {
      streamActive.value = false
      cameraError.value = 'Ketuk tombol kamera di bawah untuk langsung memotret lewat kamera HP Anda.'
      return
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: facingMode.value,
          width: { ideal: 1440 },
          height: { ideal: 1440 },
        },
        audio: false,
      })
      currentStream = stream
      if (videoEl.value) {
        videoEl.value.srcObject = stream
        await videoEl.value.play()
      }
      streamActive.value = true
    } catch {
      streamActive.value = false
      cameraError.value = 'Ketuk tombol kamera di bawah untuk langsung memotret lewat kamera HP Anda.'
    }
  }

  function stopCamera() {
    if (currentStream) {
      currentStream.getTracks().forEach((t) => t.stop())
      currentStream = null
    }
    streamActive.value = false
  }

  async function flipCamera() {
    facingMode.value = facingMode.value === 'environment' ? 'user' : 'environment'
    await startCamera()
  }

  async function captureSquircleBlob(onSnap?: () => void): Promise<{ blob: Blob; previewUrl: string }> {
    if (timerEnabled.value) {
      for (let s = 3; s >= 1; s--) {
        countdownSec.value = s
        await new Promise((r) => setTimeout(r, 1000))
      }
      countdownSec.value = 0
    }
    onSnap?.()

    const v = videoEl.value
    if (!v || !streamActive.value || v.videoWidth === 0) {
      throw new Error('Kamera belum siap')
    }

    const size = Math.min(v.videoWidth, v.videoHeight, 1280)
    const sx = (v.videoWidth - Math.min(v.videoWidth, v.videoHeight)) / 2
    const sy = (v.videoHeight - Math.min(v.videoWidth, v.videoHeight)) / 2
    const sSide = Math.min(v.videoWidth, v.videoHeight)

    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')!

    if (facingMode.value === 'user') {
      ctx.translate(size, 0)
      ctx.scale(-1, 1)
    }
    ctx.drawImage(v, sx, sy, sSide, sSide, 0, 0, size, size)

    const blob = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        (b) => (b ? resolve(b) : reject(new Error('Gagal memproses foto'))),
        'image/jpeg',
        0.88
      )
    })
    return {
      blob,
      previewUrl: URL.createObjectURL(blob),
    }
  }

  async function compressImageFile(file: File): Promise<{ blob: Blob; previewUrl: string }> {
    const imgUrl = URL.createObjectURL(file)
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const i = new Image()
      i.onload = () => resolve(i)
      i.onerror = reject
      i.src = imgUrl
    })

    const maxSide = 1400
    const scale = Math.min(1, maxSide / Math.max(img.width, img.height))
    const w = Math.round(img.width * scale)
    const h = Math.round(img.height * scale)

    const canvas = document.createElement('canvas')
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')!
    ctx.drawImage(img, 0, 0, w, h)
    URL.revokeObjectURL(imgUrl)

    const blob = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        (b) => (b ? resolve(b) : reject(new Error('Gagal mengompresi foto'))),
        'image/jpeg',
        0.88
      )
    })
    return {
      blob,
      previewUrl: URL.createObjectURL(blob),
    }
  }

  onUnmounted(() => stopCamera())

  return {
    videoEl,
    facingMode,
    streamActive,
    cameraError,
    countdownSec,
    timerEnabled,
    startCamera,
    stopCamera,
    flipCamera,
    captureSquircleBlob,
    compressImageFile,
  }
}
