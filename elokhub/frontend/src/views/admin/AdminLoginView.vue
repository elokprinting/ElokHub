<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useTheme } from '../../composables/useTheme'
import KestrelWorld3D from '../../components/KestrelWorld3D.vue'
import {
  PhArrowLeft,
  PhCalendarCheck,
  PhCamera,
  PhLockKey,
  PhMonitorPlay,
  PhMoon,
  PhShieldCheck,
  PhSlidersHorizontal,
  PhSun,
} from '@phosphor-icons/vue'

const router = useRouter()
const route = useRoute()
const adminStore = useAdminStore()
const { theme, isDark, toggleTheme } = useTheme()

const passcode = ref('')
const loading = ref(false)
const errMsg = ref('')

const initialTarget = (() => {
  const redir = String(route.query.redirect || '')
  if (redir === '/operator') return 'operator'
  if (redir === '/dokumentasi') return 'dokumentasi'
  if (redir === '/admin') return 'admin'
  return 'acara'
})()
const targetWorkspace = ref<'acara' | 'operator' | 'dokumentasi' | 'admin'>(initialTarget)

const WORKSPACE_ITEMS: {
  key: 'acara' | 'operator' | 'dokumentasi' | 'admin'
  label: string
}[] = [
  { key: 'acara', label: 'Acara' },
  { key: 'operator', label: 'Operator' },
  { key: 'dokumentasi', label: 'Dokumentasi' },
  { key: 'admin', label: 'Semua' },
]

async function handleLogin() {
  if (!passcode.value.trim()) return
  loading.value = true
  errMsg.value = ''
  try {
    await adminStore.login(passcode.value.trim())
    if (targetWorkspace.value === 'operator') {
      router.push('/operator')
    } else if (targetWorkspace.value === 'dokumentasi') {
      router.push('/dokumentasi')
    } else if (targetWorkspace.value === 'acara') {
      router.push('/acara')
    } else {
      router.push('/admin')
    }
  } catch (e: any) {
    errMsg.value = e.message || 'Kode akses salah'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div
    class="relative min-h-[100dvh] w-full overflow-hidden flex items-center justify-center p-4 transition-colors duration-300"
    :class="isDark ? 'text-slate-100 kestrel-sky-bg' : 'text-[#2B0942] kestrel-sky-light'"
  >
    <!-- FULL-SCREEN 12-FLOOR 3D ASTON JAMBI HOTEL BACKDROP -->
    <KestrelWorld3D
      mode="gedung"
      :floor="2"
      :auto-rotate="true"
      :hide-pins="true"
      :theme="theme"
    />

    <!-- TOP KESTREL HUD BAR -->
    <header class="fixed top-0 inset-x-0 z-20 p-3.5 sm:p-5 flex items-center justify-between gap-2 pointer-events-none">
      <div class="pointer-events-auto">
        <div
          class="text-xs font-black tracking-[0.22em] leading-tight"
          :class="isDark ? 'text-white' : 'text-[#2B0942]'"
        >
          ELOK
        </div>
        <div
          class="text-[11px] font-semibold tracking-[0.22em] leading-tight"
          :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'"
        >
          2027
        </div>
      </div>

      <div class="flex items-center gap-2 pointer-events-auto">
        <button
          type="button"
          :title="isDark ? 'Ganti ke Tema Terang' : 'Ganti ke Tema Gelap'"
          class="px-3 py-1.5 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all"
          :class="
            isDark
              ? 'kestrel-glass text-zinc-100 hover:border-[#FFCB80]/60'
              : 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/40 shadow-xs'
          "
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" :size="15" weight="duotone" class="text-[#FFCB80]" />
          <PhMoon v-else :size="15" weight="duotone" class="text-[#661190]" />
          <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
        </button>

        <RouterLink
          to="/"
          class="px-3.5 py-1.5 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all"
          :class="
            isDark
              ? 'kestrel-glass text-zinc-100 hover:border-white/40'
              : 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/40 shadow-xs'
          "
        >
          <PhArrowLeft :size="14" weight="bold" />
          <span>Kembali</span>
        </RouterLink>
      </div>
    </header>

    <!-- LOGIN PANITIA KESTREL GLASS CARD -->
    <div
      class="relative z-10 elok-card-in w-full max-w-md rounded-3xl p-6 shadow-2xl space-y-5 transition-colors duration-300"
      :class="isDark ? 'kestrel-glass' : 'kestrel-glass-light'"
    >
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div
            class="w-11 h-11 rounded-2xl flex items-center justify-center shadow-sm shrink-0"
            :class="isDark ? 'bg-[#661190]/85 text-[#FFCB80] border border-[#FFCB80]/30' : 'elok-purple-grad text-white'"
          >
            <PhShieldCheck weight="duotone" class="w-6 h-6" />
          </div>
          <div>
            <div
              class="text-[10px] font-extrabold tracking-[0.16em] uppercase"
              :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
            >
              Akses Panitia
            </div>
            <h1 class="text-lg sm:text-xl font-extrabold leading-tight">Login Panitia</h1>
          </div>
        </div>
      </div>

      <form class="space-y-3.5" @submit.prevent="handleLogin">
        <!-- Workspace Role Selector -->
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
          <button
            v-for="ws in WORKSPACE_ITEMS"
            :key="ws.key"
            type="button"
            class="p-2.5 rounded-2xl border font-bold flex flex-col items-center justify-center gap-1 transition-all"
            :class="
              targetWorkspace === ws.key
                ? isDark
                  ? 'bg-white text-[#0A0D14] border-transparent shadow-md'
                  : 'elok-purple-grad text-white border-transparent shadow-sm'
                : isDark
                  ? 'bg-white/6 border-white/12 text-zinc-300 hover:bg-white/12 hover:border-[#FFCB80]/50'
                  : 'bg-white/75 border-[#DCDFF2] text-[#6B5B7B] hover:border-[#911CCB]'
            "
            @click="targetWorkspace = ws.key"
          >
            <PhCalendarCheck v-if="ws.key === 'acara'" weight="duotone" class="w-4 h-4" />
            <PhMonitorPlay v-else-if="ws.key === 'operator'" weight="duotone" class="w-4 h-4" />
            <PhCamera v-else-if="ws.key === 'dokumentasi'" weight="duotone" class="w-4 h-4" />
            <PhSlidersHorizontal v-else weight="duotone" class="w-4 h-4" />
            <span>{{ ws.label }}</span>
          </button>
        </div>

        <!-- Passcode Input -->
        <div class="relative">
          <PhLockKey
            weight="duotone"
            class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2"
            :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
          />
          <input
            v-model="passcode"
            type="password"
            placeholder="Kode Panitia"
            class="w-full pl-10 pr-4 py-3 rounded-2xl border text-sm font-semibold focus:outline-none transition-colors"
            :class="
              isDark
                ? 'bg-white/8 border-white/15 text-white placeholder-zinc-400 focus:border-[#FFCB80]'
                : 'bg-white/90 border-[#DCDFF2] text-[#2B0942] placeholder-[#6B5B7B] focus:border-[#911CCB]'
            "
          />
        </div>

        <Transition name="elok-reveal">
          <div
            v-if="errMsg"
            class="elok-shake text-xs font-semibold px-3 py-2 rounded-xl"
            :class="isDark ? 'bg-rose-500/20 border border-rose-400/40 text-rose-200' : 'bg-rose-50 border border-rose-200 text-rose-600'"
          >
            {{ errMsg }}
          </div>
        </Transition>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-3 rounded-full text-sm font-extrabold shadow-lg disabled:opacity-60 transition-all active:scale-[0.99]"
          :class="
            isDark
              ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]'
              : 'elok-purple-grad text-white hover:brightness-105'
          "
        >
          {{ loading ? 'Memeriksa...' : 'Masuk' }}
        </button>
      </form>
    </div>
  </div>
</template>
