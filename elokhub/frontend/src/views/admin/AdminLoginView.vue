<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import {
  PhArrowLeft,
  PhCalendarCheck,
  PhCamera,
  PhLockKey,
  PhMonitorPlay,
  PhShieldCheck,
  PhSlidersHorizontal,
} from '@phosphor-icons/vue'

const router = useRouter()
const route = useRoute()
const adminStore = useAdminStore()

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
  <div class="min-h-screen elok-grid-bg text-[#2B0942] flex items-center justify-center p-4">
    <div class="w-full max-w-md rounded-3xl bg-white border border-[#DCDFF2] p-6 shadow-xl space-y-5">
      <div class="flex items-center justify-between">
        <div class="w-11 h-11 rounded-2xl elok-purple-grad text-white flex items-center justify-center shadow-xs">
          <PhShieldCheck weight="duotone" class="w-6 h-6" />
        </div>
        <RouterLink to="/" class="text-xs font-bold text-[#6B5B7B] hover:text-[#661190] flex items-center gap-1">
          <PhArrowLeft weight="bold" class="w-3.5 h-3.5" /> Kembali
        </RouterLink>
      </div>

      <div>
        <div class="text-xs font-extrabold uppercase tracking-wider text-[#911CCB]">MODE PANITIA &amp; LO</div>
        <h1 class="text-xl font-extrabold mt-0.5">Masuk Control Center</h1>
        <p class="text-xs text-[#6B5B7B] mt-1">
          Pilih ruang kerja lalu masukkan kode akses panitia untuk mengelola Acara, Operator Proyektor, atau Panel Lengkap.
        </p>
      </div>

      <form @submit.prevent="handleLogin" class="space-y-3.5">
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
          <button
            type="button"
            @click="targetWorkspace = 'acara'"
            class="p-2.5 rounded-2xl border font-bold flex flex-col items-center justify-center gap-1 transition-all"
            :class="targetWorkspace === 'acara' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B] hover:border-[#911CCB]'"
          >
            <PhCalendarCheck weight="duotone" class="w-4 h-4" />
            <span>Acara</span>
          </button>
          <button
            type="button"
            @click="targetWorkspace = 'operator'"
            class="p-2.5 rounded-2xl border font-bold flex flex-col items-center justify-center gap-1 transition-all"
            :class="targetWorkspace === 'operator' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B] hover:border-[#911CCB]'"
          >
            <PhMonitorPlay weight="duotone" class="w-4 h-4" />
            <span>Operator</span>
          </button>
          <button
            type="button"
            @click="targetWorkspace = 'dokumentasi'"
            class="p-2.5 rounded-2xl border font-bold flex flex-col items-center justify-center gap-1 transition-all"
            :class="targetWorkspace === 'dokumentasi' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B] hover:border-[#911CCB]'"
          >
            <PhCamera weight="duotone" class="w-4 h-4" />
            <span>Dokumentasi</span>
          </button>
          <button
            type="button"
            @click="targetWorkspace = 'admin'"
            class="p-2.5 rounded-2xl border font-bold flex flex-col items-center justify-center gap-1 transition-all"
            :class="targetWorkspace === 'admin' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B] hover:border-[#911CCB]'"
          >
            <PhSlidersHorizontal weight="duotone" class="w-4 h-4" />
            <span>Semua</span>
          </button>
        </div>

        <div class="relative">
          <PhLockKey weight="duotone" class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-[#911CCB]" />
          <input
            v-model="passcode"
            type="password"
            placeholder="Kode Panitia (mis. ELOK2027)"
            class="w-full pl-10 pr-4 py-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] text-sm font-semibold focus:outline-none focus:border-[#911CCB]"
          />
        </div>

        <div v-if="errMsg" class="text-xs text-rose-600 font-semibold">{{ errMsg }}</div>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-3 rounded-2xl elok-purple-grad text-white text-sm font-bold shadow-md disabled:opacity-60"
        >
          {{ loading ? 'Memeriksa...' : 'Buka Workspace Panitia' }}
        </button>
      </form>
    </div>
  </div>
</template>
