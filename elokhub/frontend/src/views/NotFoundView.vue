<script setup lang="ts">
import { useRouter } from 'vue-router'
import { PhCompass, PhArrowLeft, PhQrCode } from '@phosphor-icons/vue'

const router = useRouter()
</script>

<template>
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] flex items-center justify-center px-4 py-10">
    <div class="max-w-md w-full rounded-3xl bg-white border border-[#DCDFF2] shadow-lg p-6 sm:p-8 text-center space-y-5">
      <div class="w-16 h-16 rounded-2xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center mx-auto">
        <PhCompass :size="36" weight="duotone" />
      </div>

      <div class="space-y-2">
        <div class="text-xs font-extrabold uppercase tracking-widest text-[#911CCB]">Halaman Tidak Ditemukan (404)</div>
        <h1 class="text-xl sm:text-2xl font-extrabold text-[#2B0942]">Ups, Tujuan Tidak Tersedia</h1>
        <p class="text-xs sm:text-sm text-[#6B5B7B] leading-relaxed">
          Tautan yang Anda buka tidak ditemukan atau mungkin salah ketik. Gunakan tombol di bawah untuk kembali ke beranda E-Pass atau halaman Check-In.
        </p>
      </div>

      <div class="flex flex-col sm:flex-row gap-2.5 pt-1">
        <button
          type="button"
          @click="router.push('/')"
          class="flex-1 py-2.5 px-4 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center justify-center gap-1.5"
        >
          <PhArrowLeft :size="16" weight="bold" /> Beranda E-Pass
        </button>
        <button
          type="button"
          @click="router.push('/checkin')"
          class="flex-1 py-2.5 px-4 rounded-xl bg-[#F4F2FA] hover:bg-[#EAE6F7] border border-[#DCDFF2] text-[#661190] text-xs font-bold flex items-center justify-center gap-1.5"
        >
          <PhQrCode :size="16" weight="duotone" /> Check-In Peserta
        </button>
      </div>
    </div>
  </div>
</template>
