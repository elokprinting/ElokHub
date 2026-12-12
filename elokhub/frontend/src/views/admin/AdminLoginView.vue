<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { PhShieldCheck, PhLockKey, PhArrowLeft, PhMonitorPlay, PhSlidersHorizontal } from '@phosphor-icons/vue'

const router = useRouter()
const route = useRoute()
const adminStore = useAdminStore()

const passcode = ref('')
const loading = ref(false)
const errMsg = ref('')
const targetWorkspace = ref<'admin' | 'operator'>(route.query.redirect === '/operator' ? 'operator' : 'admin')

async function handleLogin() {
  if (!passcode.value.trim()) return
  loading.value = true
  errMsg.value = ''
  try {
    await adminStore.login(passcode.value.trim())
    router.push(targetWorkspace.value === 'operator' ? '/operator' : '/admin')
  } catch (e: any) {
    errMsg.value = e.message || 'Kode akses salah'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen elok-grid-bg text-[#2B0942] flex items-center justify-center p-4">
    <div class="w-full max-w-sm rounded-3xl bg-white border border-[#DCDFF2] p-6 shadow-xl space-y-5">
      <div class="flex items-center justify-between">
        <div class="w-11 h-11 rounded-2xl elok-purple-grad text-white flex items-center justify-center">
          <PhShieldCheck :size="24" weight="duotone" />
        </div>
        <RouterLink to="/" class="text-xs font-bold text-[#6B5B7B] flex items-center gap-1">
          <PhArrowLeft :size="14" weight="bold" /> Kembali
        </RouterLink>
      </div>

      <div>
        <div class="text-xs font-extrabold uppercase tracking-wider text-[#911CCB]">MODE PANITIA &amp; LO</div>
        <h1 class="text-xl font-extrabold mt-0.5">Masuk Control Center</h1>
        <p class="text-xs text-[#6B5B7B] mt-1">
          Masukkan kode akses panitia bersama untuk mengelola kehadiran, kunci kamar, timer Adinda, quiz, dan materi.
        </p>
      </div>

      <form @submit.prevent="handleLogin" class="space-y-3">
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button
            type="button"
            @click="targetWorkspace = 'admin'"
            class="p-2.5 rounded-2xl border font-bold flex items-center justify-center gap-1.5 transition-all"
            :class="targetWorkspace === 'admin' ? 'elok-purple-grad text-white border-transparent' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
          >
            <PhSlidersHorizontal :size="15" weight="duotone" /> Panel Panitia
          </button>
          <button
            type="button"
            @click="targetWorkspace = 'operator'"
            class="p-2.5 rounded-2xl border font-bold flex items-center justify-center gap-1.5 transition-all"
            :class="targetWorkspace === 'operator' ? 'elok-purple-grad text-white border-transparent' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
          >
            <PhMonitorPlay :size="15" weight="duotone" /> Konsol Operator
          </button>
        </div>

        <div class="relative">
          <PhLockKey :size="18" weight="duotone" class="absolute left-3.5 top-1/2 -translate-y-1/2 text-[#911CCB]" />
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
          {{ loading ? 'Memeriksa...' : 'Buka Mode Panitia' }}
        </button>
      </form>
    </div>
  </div>
</template>
