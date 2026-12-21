<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, RouterView } from 'vue-router'
import { useParticipantStore } from './stores/participant'
import MobileBottomDock from './components/MobileBottomDock.vue'
import PushAlertOverlay from './components/PushAlertOverlay.vue'

const route = useRoute()
const participantStore = useParticipantStore()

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

watch(
  () => route.path,
  (newPath, oldPath) => {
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
</template>
