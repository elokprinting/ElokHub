<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useConfirmDialogState } from '../composables/useConfirmDialog'
import { usePanitiaTheme, useTheme } from '../composables/useTheme'
import { PhWarning, PhX } from '@phosphor-icons/vue'

const route = useRoute()
const { activeDialog, resolveConfirmDialog } = useConfirmDialogState()
const panitiaTheme = usePanitiaTheme()
const publicTheme = useTheme()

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

const isDarkUI = computed(() => (isPanitiaRoute.value ? panitiaTheme.isDark.value : publicTheme.isDark.value))

function onKeydown(e: KeyboardEvent) {
  if (!activeDialog.value) return
  if (e.key === 'Escape') {
    e.preventDefault()
    resolveConfirmDialog(false)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    resolveConfirmDialog(true)
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <Transition name="elok-modal">
    <div
      v-if="activeDialog"
      class="fixed inset-0 z-[90] bg-black/60 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="resolveConfirmDialog(false)"
    >
      <div
        class="w-full max-w-sm rounded-2xl border p-5 space-y-4 shadow-2xl"
        :class="
          isDarkUI
            ? 'bg-[#14171F] border-white/12 text-[#F4F5F7]'
            : 'bg-white border-[#E2E5EB] text-[#111318]'
        "
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-2.5 min-w-0">
            <div
              class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0"
              :class="
                activeDialog.variant === 'danger'
                  ? isDarkUI
                    ? 'bg-rose-500/20 text-rose-300'
                    : 'bg-rose-50 text-rose-600'
                  : activeDialog.variant === 'warning'
                    ? isDarkUI
                      ? 'bg-amber-500/20 text-amber-300'
                      : 'bg-amber-50 text-amber-600'
                    : isDarkUI
                      ? 'bg-white/10 text-white'
                      : 'bg-[#F1F3F6] text-[#111318]'
              "
            >
              <PhWarning weight="duotone" class="w-4 h-4" />
            </div>
            <h3 class="text-sm font-bold leading-snug">{{ activeDialog.title }}</h3>
          </div>
          <button
            type="button"
            class="p-1 rounded-lg transition-colors shrink-0"
            :class="isDarkUI ? 'hover:bg-white/10 text-[#9CA3AF]' : 'hover:bg-[#F1F3F6] text-[#5A6270]'"
            @click="resolveConfirmDialog(false)"
          >
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>

        <p
          class="text-xs leading-relaxed whitespace-pre-line"
          :class="isDarkUI ? 'text-[#A3AAB8]' : 'text-[#5A6270]'"
        >
          {{ activeDialog.message }}
        </p>

        <div class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border text-xs font-semibold transition-colors"
            :class="
              isDarkUI
                ? 'border-white/12 text-[#D1D5DB] hover:bg-white/8'
                : 'border-[#E2E5EB] text-[#374151] hover:bg-[#F1F3F6]'
            "
            @click="resolveConfirmDialog(false)"
          >
            {{ activeDialog.cancelLabel }}
          </button>
          <button
            type="button"
            class="px-4 py-2 rounded-lg text-xs font-bold transition-colors"
            :class="
              activeDialog.variant === 'danger'
                ? 'bg-rose-600 hover:bg-rose-700 text-white'
                : activeDialog.variant === 'warning'
                  ? 'bg-amber-500 hover:bg-amber-600 text-[#0C0E12]'
                  : isDarkUI
                    ? 'bg-[#F4F5F7] text-[#0C0E12] hover:bg-white'
                    : 'bg-[#18181B] text-white hover:bg-[#27272A]'
            "
            @click="resolveConfirmDialog(true)"
          >
            {{ activeDialog.confirmLabel }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>
