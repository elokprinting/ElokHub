<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import StageBackdrop from '../../components/StageBackdrop.vue'
import StageQuizBoard from '../../components/StageQuizBoard.vue'
import elokOfficialLogo from '../../assets/brand/elok_official_logo.png'
import type { QuizPayload } from '../../types/elok'

const eventStore = useEventStore()
const quizData = ref<QuizPayload | null>(null)
const sweepKey = ref(0)
let syncTimer: number | null = null

async function loadQuiz() {
  try {
    const res = await apiRequest<QuizPayload>('/api/public/quiz/state')
    quizData.value = res.data
  } catch {
    // ignore transient error
  }
}

watch(
  () => `${quizData.value?.state.status || ''}::${quizData.value?.active_question?.id || 0}`,
  () => {
    sweepKey.value++
  }
)

onMounted(async () => {
  await Promise.all([loadQuiz(), eventStore.fetchEventInfo()])
  sweepKey.value++
  eventStore.connectSSE({ onQuizUpdated: loadQuiz, onStageUpdated: () => eventStore.fetchEventInfo() })
  syncTimer = window.setInterval(loadQuiz, 15000)
})

onUnmounted(() => {
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <StageBackdrop :sweep-key="sweepKey">
    <header class="relative z-10 flex flex-wrap items-center justify-between gap-3 px-4 pt-1 pr-12">
      <div class="flex items-center gap-3.5 lux-down" style="--d: 180ms">
        <img
          :src="elokOfficialLogo"
          alt="Elok Creative Indonesia · Elok Printing"
          class="h-8 md:h-9 w-auto object-contain shrink-0"
        />
        <span class="hidden sm:inline pl-3 border-l border-[#F5CB5C]/45 text-xs font-bold tracking-[0.2em] uppercase text-[#F6D268]">
          LIVE QUIZ RECALL · ANNUAL MEETING 2027
        </span>
      </div>

      <span
        v-if="quizData"
        class="lux-down px-4 py-1.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/65 text-xs font-extrabold text-[#FDE68A] tabular-nums"
        style="--d: 260ms"
      >
        {{ quizData.total_answers }} Jawaban Masuk
      </span>
    </header>

    <main class="relative z-10 flex-1 flex items-center justify-center px-4 py-6" style="perspective: 1600px">
      <StageQuizBoard :quiz-data="quizData" />
    </main>

    <footer class="relative z-10 text-center text-xs tracking-widest uppercase text-[#FFF1B8]/80 pb-1">
      ELOK CREATIVE INDONESIA · ELOK PRINTING · ANNUAL MEETING 2027
    </footer>
  </StageBackdrop>
</template>
