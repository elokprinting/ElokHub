<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { usePanitiaTheme } from '../../composables/useTheme'
import {
  PhArrowLeft,
  PhCalendarCheck,
  PhCamera,
  PhEye,
  PhEyeSlash,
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
const { isDark, toggleTheme } = usePanitiaTheme()

const passcode = ref('')
const showPasscode = ref(false)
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
  hint: string
}[] = [
  { key: 'acara', label: 'Acara', hint: 'Presensi & Rundown' },
  { key: 'operator', label: 'Operator', hint: 'Layar & Audio' },
  { key: 'dokumentasi', label: 'Dokumentasi', hint: 'Galeri & Booth' },
  { key: 'admin', label: 'Panel', hint: 'Semua Kontrol' },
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
    class="panitia-studio min-h-[100dvh] w-full flex flex-col justify-between p-4 sm:p-6 transition-colors duration-200"
    :class="isDark ? 'panitia-dark' : 'panitia-light'"
  >
    <!-- Minimalist Top Bar -->
    <header class="w-full max-w-5xl mx-auto flex items-center justify-between gap-3">
      <div class="flex items-center gap-2.5">
        <div
          class="w-8 h-8 rounded-lg flex items-center justify-center border"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-white'
              : 'bg-white border-[#E2E5EB] text-[#111318]'
          "
        >
          <PhShieldCheck weight="duotone" class="w-4 h-4" />
        </div>
        <div class="leading-tight">
          <div class="text-xs font-bold tracking-[0.14em] uppercase">ELOK STUDIO</div>
          <div
            class="text-[11px]"
            :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
          >
            Console Panitia
          </div>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg border text-xs font-semibold flex items-center gap-1.5 transition-colors"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-[#E5E7EB] hover:bg-[#1B1F2A]'
              : 'bg-white border-[#E2E5EB] text-[#111318] hover:bg-[#F1F3F6]'
          "
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" :size="14" weight="duotone" />
          <PhMoon v-else :size="14" weight="duotone" />
          <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
        </button>

        <RouterLink
          to="/"
          class="px-3 py-1.5 rounded-lg border text-xs font-semibold flex items-center gap-1.5 transition-colors"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-[#9CA3AF] hover:text-white hover:bg-[#1B1F2A]'
              : 'bg-white border-[#E2E5EB] text-[#5A6270] hover:text-[#111318] hover:bg-[#F1F3F6]'
          "
        >
          <PhArrowLeft :size="13" weight="bold" />
          <span>ElokHub</span>
        </RouterLink>
      </div>
    </header>

    <!-- Centered Studio Login Card -->
    <main class="w-full max-w-[420px] mx-auto my-8">
      <div
        class="elok-card-in rounded-2xl border p-6 sm:p-7 space-y-6 transition-colors"
        :class="
          isDark
            ? 'bg-[#14171F] border-white/10 shadow-[0_24px_60px_rgba(0,0,0,0.45)]'
            : 'bg-white border-[#E2E5EB] shadow-[0_12px_36px_rgba(17,19,24,0.06)]'
        "
      >
        <div class="space-y-1">
          <div
            class="text-[11px] font-semibold uppercase tracking-[0.14em]"
            :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
          >
            Akses Internal
          </div>
          <h1 class="text-xl font-bold tracking-tight">Masuk Panel Panitia</h1>
          <p
            class="text-xs leading-relaxed"
            :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
          >
            Pilih ruang kerja dan masukkan kode akses panitia.
          </p>
        </div>

        <form class="space-y-4" @submit.prevent="handleLogin">
          <!-- Workspace Selector -->
          <div class="space-y-1.5">
            <label
              class="block text-[11px] font-semibold uppercase tracking-wider"
              :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
            >
              Ruang Kerja
            </label>
            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="ws in WORKSPACE_ITEMS"
                :key="ws.key"
                type="button"
                class="px-3 py-2.5 rounded-xl border text-left transition-colors flex items-center gap-2.5"
                :class="
                  targetWorkspace === ws.key
                    ? isDark
                      ? 'bg-[#F4F5F7] text-[#0C0E12] border-transparent'
                      : 'bg-[#18181B] text-white border-transparent'
                    : isDark
                      ? 'bg-[#0F1218] border-white/10 text-[#D1D5DB] hover:border-white/25'
                      : 'bg-[#F8F9FB] border-[#E2E5EB] text-[#111318] hover:border-[#CBD2DC]'
                "
                @click="targetWorkspace = ws.key"
              >
                <PhCalendarCheck v-if="ws.key === 'acara'" weight="duotone" class="w-4 h-4 shrink-0" />
                <PhMonitorPlay v-else-if="ws.key === 'operator'" weight="duotone" class="w-4 h-4 shrink-0" />
                <PhCamera v-else-if="ws.key === 'dokumentasi'" weight="duotone" class="w-4 h-4 shrink-0" />
                <PhSlidersHorizontal v-else weight="duotone" class="w-4 h-4 shrink-0" />
                <div class="min-w-0">
                  <div class="text-xs font-bold leading-tight truncate">{{ ws.label }}</div>
                  <div
                    class="text-[10px] leading-tight mt-0.5 truncate"
                    :class="
                      targetWorkspace === ws.key
                        ? 'opacity-70'
                        : isDark
                          ? 'text-[#6B7280]'
                          : 'text-[#7B8392]'
                    "
                  >
                    {{ ws.hint }}
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Passcode Input -->
          <div class="space-y-1.5">
            <label
              class="block text-[11px] font-semibold uppercase tracking-wider"
              :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
            >
              Kode Akses
            </label>
            <div class="relative">
              <PhLockKey
                weight="duotone"
                class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
                :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
              />
              <input
                v-model="passcode"
                :type="showPasscode ? 'text' : 'password'"
                autocomplete="current-password"
                placeholder="Masukkan kode panitia..."
                class="w-full pl-10 pr-10 py-2.5 rounded-xl border text-sm font-medium focus:outline-none transition-colors"
              />
              <button
                type="button"
                tabindex="-1"
                class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-md transition-colors"
                :class="isDark ? 'text-[#9CA3AF] hover:text-white' : 'text-[#5A6270] hover:text-[#111318]'"
                :title="showPasscode ? 'Sembunyikan kode' : 'Lihat kode'"
                @click="showPasscode = !showPasscode"
              >
                <PhEyeSlash v-if="showPasscode" class="w-4 h-4" />
                <PhEye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <Transition name="elok-reveal">
            <div
              v-if="errMsg"
              class="elok-shake text-xs font-semibold px-3 py-2 rounded-xl border"
              :class="
                isDark
                  ? 'bg-rose-500/15 border-rose-500/35 text-rose-200'
                  : 'bg-rose-50 border-rose-200 text-rose-700'
              "
            >
              {{ errMsg }}
            </div>
          </Transition>

          <button
            type="submit"
            :disabled="loading || !passcode.trim()"
            class="w-full py-2.5 rounded-xl text-sm font-bold disabled:opacity-50 transition-colors"
            :class="
              isDark
                ? 'bg-[#F4F5F7] text-[#0C0E12] hover:bg-white'
                : 'bg-[#18181B] text-white hover:bg-[#27272A]'
            "
          >
            {{ loading ? 'Memeriksa...' : 'Masuk Studio' }}
          </button>
        </form>
      </div>
    </main>

    <!-- Minimal Footer -->
    <footer
      class="w-full max-w-5xl mx-auto text-center text-[11px]"
      :class="isDark ? 'text-[#6B7280]' : 'text-[#7B8392]'"
    >
      ElokHub Committee Workspace · Tampilan netral terpisah dari tema publik acara
    </footer>
  </div>
</template>
