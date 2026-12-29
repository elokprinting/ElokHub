<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useEventStore } from '../stores/event'
import { useParticipantStore } from '../stores/participant'
import { useTheme } from '../composables/useTheme'
import { usePushNotifications, playAlertChime } from '../composables/usePushNotifications'
import { PhBellRinging, PhBell, PhCheckCircle, PhDotsSixVertical, PhX, PhWarning } from '@phosphor-icons/vue'

const route = useRoute()
const eventStore = useEventStore()
const participantStore = useParticipantStore()
const { isDark } = useTheme()
const push = usePushNotifications()

const dismissedPrompt = ref(false)
const showIOSTip = ref(false)
const activeAlert = ref<any>(null)
const lastHandledAlertId = ref(0)

// Draggable notification pill state (touch + mouse, saved to localStorage)
const POS_STORAGE_KEY = 'elokhub_notif_pill_pos'
const bannerRef = ref<HTMLDivElement | null>(null)
const bannerPos = ref<{ x: number; y: number } | null>(null)
const isDraggingBanner = ref(false)
let dragStartPointer = { x: 0, y: 0 }
let dragStartBox = { x: 0, y: 0 }
let dragMoved = false

function clampBannerPos(x: number, y: number) {
  const bw = bannerRef.value?.offsetWidth || 240
  const bh = bannerRef.value?.offsetHeight || 56
  const maxX = Math.max(8, window.innerWidth - bw - 8)
  const maxY = Math.max(8, window.innerHeight - bh - 8)
  return {
    x: Math.min(maxX, Math.max(8, Math.round(x))),
    y: Math.min(maxY, Math.max(8, Math.round(y))),
  }
}

function onBannerPointerDown(e: PointerEvent) {
  // Let the close button click immediately without starting a drag
  if ((e.target as HTMLElement | null)?.closest('[data-no-drag]')) return
  const el = bannerRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  isDraggingBanner.value = true
  dragMoved = false
  dragStartPointer = { x: e.clientX, y: e.clientY }
  dragStartBox = { x: rect.left, y: rect.top }
  el.setPointerCapture(e.pointerId)
}

function onBannerPointerMove(e: PointerEvent) {
  if (!isDraggingBanner.value) return
  const dx = e.clientX - dragStartPointer.x
  const dy = e.clientY - dragStartPointer.y
  if (!dragMoved && Math.hypot(dx, dy) > 6) {
    dragMoved = true
  }
  if (dragMoved) {
    bannerPos.value = clampBannerPos(dragStartBox.x + dx, dragStartBox.y + dy)
  }
}

function onBannerPointerUp(e: PointerEvent) {
  if (!isDraggingBanner.value) return
  isDraggingBanner.value = false
  try {
    bannerRef.value?.releasePointerCapture(e.pointerId)
  } catch {
    // ignore
  }
  if (dragMoved && bannerPos.value) {
    try {
      localStorage.setItem(POS_STORAGE_KEY, JSON.stringify(bannerPos.value))
    } catch {
      // ignore
    }
  }
}

function onWindowResize() {
  if (bannerPos.value) {
    bannerPos.value = clampBannerPos(bannerPos.value.x, bannerPos.value.y)
  }
}

const bannerInlineStyle = computed(() => {
  if (!bannerPos.value) return {}
  return {
    left: `${bannerPos.value.x}px`,
    top: `${bannerPos.value.y}px`,
    right: 'auto',
    bottom: 'auto',
  }
})

const isParticipantRoute = computed(() => {
  const p = route.path
  return (
    p === '/' ||
    p === '/checkin' ||
    p === '/rundown' ||
    p === '/galeri' ||
    p === '/quiz' ||
    p === '/ruang-3d' ||
    p.startsWith('/p/')
  )
})

const showEnableBanner = computed(() => {
  if (!isParticipantRoute.value || dismissedPrompt.value) return false
  if (push.isSubscribed.value || push.permission.value === 'granted') return false
  if (!push.isSecureCtx.value) return false
  if (push.permission.value === 'denied') return false
  return true
})

function matchesCurrentParticipant(alert: any): boolean {
  if (!alert) return false
  const tType = String(alert.target_type || 'ALL').toUpperCase()
  if (tType === 'ALL') return true

  const pass = participantStore.pass
  if (!pass) {
    // If on /checkin without a pass yet, only show ALL or UNCHECKED reminders
    return tType === 'UNCHECKED'
  }

  const targetIds: number[] = Array.isArray(alert.target_participant_ids)
    ? alert.target_participant_ids.map((n: any) => Number(n))
    : []

  if (tType === 'PARTICIPANT' || tType === 'UNCHECKED') {
    return targetIds.includes(Number(pass.id))
  }
  if (tType === 'DIVISION') {
    if (targetIds.length > 0 && targetIds.includes(Number(pass.id))) return true
    return String(pass.division || '').toLowerCase() === String(alert.target_value || '').toLowerCase()
  }
  return true
}

async function handleEnableClick() {
  if (dragMoved) {
    dragMoved = false
    return
  }
  if (push.isIOS.value && !push.isStandalone.value) {
    showIOSTip.value = true
    return
  }
  const ok = await push.enablePush(participantStore.token || '')
  if (ok) {
    dismissedPrompt.value = true
  }
}

function dismissPrompt() {
  dismissedPrompt.value = true
  try {
    sessionStorage.setItem('elokhub_push_prompt_dismissed', '1')
  } catch {
    // ignore
  }
}

watch(
  () => eventStore.latestPushAlert,
  (alert) => {
    if (!alert || !isParticipantRoute.value) return
    const aid = Number(alert.id || alert.sent_at_ms || 0)
    if (aid && aid === lastHandledAlertId.value) return
    if (!matchesCurrentParticipant(alert)) return

    lastHandledAlertId.value = aid
    activeAlert.value = alert
    playAlertChime(Boolean(alert.urgent))
  }
)

watch(
  () => participantStore.token,
  (tok) => {
    if (tok && isParticipantRoute.value) {
      push.initAndSync(tok)
    }
  }
)

onMounted(() => {
  try {
    if (sessionStorage.getItem('elokhub_push_prompt_dismissed') === '1') {
      dismissedPrompt.value = true
    }
    const rawPos = localStorage.getItem(POS_STORAGE_KEY)
    if (rawPos) {
      const parsed = JSON.parse(rawPos)
      if (typeof parsed?.x === 'number' && typeof parsed?.y === 'number') {
        bannerPos.value = clampBannerPos(parsed.x, parsed.y)
      }
    }
  } catch {
    // ignore
  }
  window.addEventListener('resize', onWindowResize)
  if (isParticipantRoute.value) {
    eventStore.connectSSE()
    push.initAndSync(participantStore.token || '')
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', onWindowResize)
})
</script>

<template>
  <!-- DRAGGABLE 1-TAP PUSH OPT-IN PILL (Can be dragged anywhere so it never blocks the 3D view) -->
  <Transition name="elok-reveal">
    <div
      v-if="showEnableBanner"
      ref="bannerRef"
      :style="bannerInlineStyle"
      class="fixed bottom-[154px] sm:bottom-[104px] right-3 sm:right-5 z-35 max-w-[265px] touch-none select-none"
      :class="isDraggingBanner ? 'cursor-grabbing scale-[1.02]' : 'cursor-grab'"
      @pointerdown="onBannerPointerDown"
      @pointermove="onBannerPointerMove"
      @pointerup="onBannerPointerUp"
      @pointercancel="onBannerPointerUp"
    >
      <div
        class="rounded-2xl p-2 shadow-2xl border flex items-center gap-1.5 text-xs transition-shadow"
        :class="
          isDark
            ? 'kestrel-glass text-white border-[#FFCB80]/35'
            : 'kestrel-glass-light text-[#2B0942] border-[#911CCB]/25'
        "
      >
        <span
          class="pl-0.5 pr-0.5 opacity-55 shrink-0 flex items-center"
          title="Geser posisi notifikasi"
        >
          <PhDotsSixVertical :size="14" weight="bold" />
        </span>
        <button
          type="button"
          :disabled="push.enabling.value"
          class="flex items-center gap-2 text-left flex-1 min-w-0"
          @click="handleEnableClick"
        >
          <span
            class="w-7 h-7 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0"
          >
            <PhBellRinging :size="15" weight="duotone" />
          </span>
          <span class="min-w-0">
            <span class="block font-extrabold leading-tight truncate">
              {{ push.enabling.value ? 'Mengaktifkan...' : 'Aktifkan Notif' }}
            </span>
            <span
              class="block text-[10px] leading-tight truncate"
              :class="isDark ? 'text-zinc-300' : 'text-[#6B5B7B]'"
            >
              Geser atau ketuk
            </span>
          </span>
        </button>
        <button
          type="button"
          data-no-drag
          class="p-1 rounded-full shrink-0 opacity-70 hover:opacity-100"
          title="Nanti saja"
          @click.stop="dismissPrompt"
        >
          <PhX :size="13" weight="bold" />
        </button>
      </div>
      <div
        v-if="push.lastError.value"
        class="mt-1 px-2.5 py-1.5 rounded-xl bg-rose-600/95 text-white text-[10px] font-bold shadow-lg"
      >
        {{ push.lastError.value }}
      </div>
    </div>
  </Transition>

  <!-- iOS ADD TO HOME SCREEN MINI GUIDE -->
  <Transition name="elok-modal">
    <div
      v-if="showIOSTip"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="showIOSTip = false"
    >
      <div
        class="w-full max-w-sm rounded-3xl p-5 space-y-3 shadow-2xl text-xs"
        :class="isDark ? 'kestrel-glass text-white' : 'bg-white text-[#2B0942] border border-[#DCDFF2]'"
      >
        <div class="flex items-center justify-between">
          <div class="font-extrabold text-sm flex items-center gap-1.5">
            <PhBell :size="18" weight="duotone" class="text-[#911CCB]" /> Notif di iPhone
          </div>
          <button type="button" class="p-1 rounded-lg bg-black/10" @click="showIOSTip = false">
            <PhX :size="14" weight="bold" />
          </button>
        </div>
        <ol class="space-y-1.5 list-decimal pl-4 leading-relaxed opacity-90">
          <li>Ketuk ikon <strong>Bagikan (Share)</strong> di bagian bawah Safari.</li>
          <li>Pilih <strong>Tambah ke Layar Utama (Add to Home Screen)</strong>.</li>
          <li>Buka <strong>ElokHub</strong> dari layar utama, lalu ketuk <strong>Aktifkan Notif</strong>.</li>
        </ol>
        <button
          type="button"
          class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-extrabold"
          @click="showIOSTip = false"
        >
          Mengerti
        </button>
      </div>
    </div>
  </Transition>

  <!-- REALTIME HIGH-IMPACT CALL / COLEK ALERT MODAL (Works even if Web Push isn't enabled!) -->
  <Transition name="elok-modal">
    <div
      v-if="activeAlert"
      class="fixed inset-0 z-[60] bg-black/65 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeAlert = null"
    >
      <div
        class="w-full max-w-sm rounded-3xl p-5 space-y-4 shadow-2xl border-2"
        :class="
          activeAlert.urgent
            ? isDark
              ? 'bg-[#171126] border-[#FFCB80] text-white'
              : 'bg-white border-[#911CCB] text-[#2B0942]'
            : isDark
              ? 'kestrel-glass border-white/20 text-white'
              : 'bg-white border-[#DCDFF2] text-[#2B0942]'
        "
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-2.5">
            <div
              class="w-11 h-11 rounded-2xl flex items-center justify-center shrink-0 shadow-md"
              :class="activeAlert.urgent ? 'bg-amber-400 text-[#0A0D14]' : 'elok-purple-grad text-white'"
            >
              <PhWarning v-if="activeAlert.urgent" :size="24" weight="fill" />
              <PhBellRinging v-else :size="24" weight="duotone" />
            </div>
            <div>
              <div
                class="text-[10px] font-extrabold uppercase tracking-[0.16em]"
                :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
              >
                {{ activeAlert.sent_by || 'Panitia' }} · {{ activeAlert.target_label || 'Panggilan' }}
              </div>
              <h3 class="text-base font-black leading-tight mt-0.5">{{ activeAlert.title }}</h3>
            </div>
          </div>
          <button
            type="button"
            class="p-1.5 rounded-full bg-white/10 hover:bg-white/20"
            @click="activeAlert = null"
          >
            <PhX :size="15" weight="bold" />
          </button>
        </div>

        <p
          class="text-sm font-semibold leading-relaxed p-3.5 rounded-2xl"
          :class="isDark ? 'bg-white/8 text-zinc-100' : 'bg-[#F4F2FA] text-[#2B0942]'"
        >
          {{ activeAlert.body }}
        </p>

        <button
          type="button"
          class="w-full py-3 rounded-2xl elok-purple-grad text-white text-sm font-extrabold flex items-center justify-center gap-1.5 shadow-lg active:scale-95 transition-transform"
          @click="activeAlert = null"
        >
          <PhCheckCircle :size="18" weight="bold" /> Siap, Segera Meluncur!
        </button>
      </div>
    </div>
  </Transition>
</template>
