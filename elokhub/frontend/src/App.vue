<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterView } from 'vue-router'
import { useParticipantStore } from './stores/participant'
import { useEventStore } from './stores/event'
import MobileBottomDock from './components/MobileBottomDock.vue'
import PushAlertOverlay from './components/PushAlertOverlay.vue'
import ConfirmDialogModal from './components/ConfirmDialogModal.vue'

const route = useRoute()
const participantStore = useParticipantStore()
const eventStore = useEventStore()

const isPanitiaRoute = computed(() => {
  const p = route.path
  return (
    p === '/admin' ||
    p.startsWith('/admin/') ||
    p === '/acara' ||
    p.startsWith('/acara/') ||
    p === '/operator' ||
    p.startsWith('/operator/') ||
    p === '/dokumentasi' ||
    p.startsWith('/dokumentasi/')
  )
})

watch(
  isPanitiaRoute,
  (isPanitia) => {
    if (typeof document !== 'undefined') {
      document.documentElement.dataset.hubScope = isPanitia ? 'panitia' : 'public'
    }
  },
  { immediate: true }
)

onMounted(() => {
  if (!eventStore.info) {
    eventStore.fetchEventInfo().catch(() => {})
  }
})

const DOCK_ORDER: Record<string, number> = {
  '/': 0,
  '/rundown': 1,
  '/instan': 2,
  '/galeri': 3,
  '/quiz': 4,
}

function getDockOrder(path: string): number | null {
  if (path === '/ruang-3d' || path.startsWith('/p/')) return 0
  return path in DOCK_ORDER ? DOCK_ORDER[path] : null
}

const transitionName = ref('elok-page')

function isPanitiaPath(p: string): boolean {
  return (
    p === '/admin' ||
    p.startsWith('/admin/') ||
    p === '/acara' ||
    p.startsWith('/acara/') ||
    p === '/operator' ||
    p.startsWith('/operator/') ||
    p === '/dokumentasi' ||
    p.startsWith('/dokumentasi/')
  )
}

watch(
  () => route.path,
  (newPath, oldPath) => {
    if (isPanitiaPath(newPath) || (oldPath && isPanitiaPath(oldPath))) {
      transitionName.value = 'elok-fast'
      return
    }
    const nextIdx = getDockOrder(newPath)
    const prevIdx = oldPath ? getDockOrder(oldPath) : null
    if (nextIdx !== null && prevIdx !== null && nextIdx !== prevIdx) {
      transitionName.value = nextIdx > prevIdx ? 'elok-slide-forward' : 'elok-slide-back'
    } else {
      transitionName.value = 'elok-page'
    }
  }
)

const showParticipantDock = computed(() => {
  const path = route.path
  if (['/rundown', '/galeri', '/quiz'].includes(path)) return true
  if (path === '/' || path === '/ruang-3d' || path.startsWith('/p/')) {
    return Boolean(participantStore.pass || participantStore.token)
  }
  return false
})
</script>

<template>
  <RouterView v-slot="{ Component, route: currentRoute }">
    <Transition :name="transitionName" mode="out-in">
      <component :is="Component" :key="currentRoute.path" />
    </Transition>
  </RouterView>

  <Transition name="elok-dock">
    <MobileBottomDock v-if="showParticipantDock" />
  </Transition>

  <PushAlertOverlay />
  <ConfirmDialogModal />
</template>
