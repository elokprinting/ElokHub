<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import type { QuizPayload } from '../../types/elok'
import { PhTrophy } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const quizData = ref<QuizPayload | null>(null)
let syncTimer: number | null = null

async function loadQuiz() {
  try {
    const res = await apiRequest<QuizPayload>('/api/public/quiz/state')
    quizData.value = res.data
  } catch {
    // ignore transient error
  }
}

onMounted(async () => {
  await loadQuiz()
  eventStore.connectSSE({ onQuizUpdated: loadQuiz })
  syncTimer = window.setInterval(loadQuiz, 2000)
})

onUnmounted(() => {
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <div class="min-h-screen elok-deep-grad text-white p-10 flex flex-col justify-between">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-3">
        <PhTrophy :size="30" weight="duotone" class="text-[#FDE68A]" />
        <span class="text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          LIVE QUIZ RECALL · ANNUAL MEETING ELOK 2027
        </span>
      </div>
      <span v-if="quizData" class="px-4 py-1.5 rounded-full bg-white/15 text-sm font-bold">
        {{ quizData.total_answers }} Jawaban Masuk
      </span>
    </div>

    <div v-if="quizData?.state.status === 'IDLE'" class="text-center my-auto space-y-3">
      <h1 class="text-4xl font-extrabold text-[#FDE68A]">Siap Bermain Quiz Recall!</h1>
      <p class="text-xl text-[#E9D5FF]">Buka tab Quiz di HP masing-masing peserta.</p>
    </div>

    <div
      v-else-if="(quizData?.state.status === 'QUESTION_OPEN' || quizData?.state.status === 'ANSWER_REVEALED') && quizData?.active_question"
      class="max-w-4xl w-full mx-auto my-auto space-y-8"
    >
      <h1 class="text-3xl md:text-4xl font-extrabold text-center leading-snug">
        {{ quizData.active_question.question_text }}
      </h1>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="opt in (['A', 'B', 'C', 'D'] as const)"
          :key="opt"
          class="p-5 rounded-2xl border-2 text-lg font-bold flex items-center justify-between"
          :class="
            quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt
              ? 'bg-emerald-500/30 border-emerald-300 text-white'
              : 'bg-white/10 border-white/20'
          "
        >
          <span>
            <strong class="text-[#FDE68A] mr-2">{{ opt }}.</strong>
            {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
          </span>
          <span v-if="quizData.state.status === 'ANSWER_REVEALED'" class="text-sm text-[#FDE68A]">
            {{ quizData.option_counts[opt] || 0 }}
          </span>
        </div>
      </div>
    </div>

    <div v-else-if="quizData?.state.status === 'LEADERBOARD'" class="max-w-3xl w-full mx-auto my-auto space-y-4">
      <h1 class="text-3xl font-extrabold text-center text-[#FDE68A]">KLASEMEN QUIZ RECALL</h1>
      <div
        v-for="row in quizData.leaderboard"
        :key="row.participant_id"
        class="p-4 rounded-2xl bg-white/10 border border-white/20 flex items-center justify-between text-lg font-bold"
      >
        <div class="flex items-center gap-4">
          <span class="w-9 h-9 rounded-xl bg-[#F5CB5C] text-[#2B0942] flex items-center justify-center font-extrabold">
            {{ row.rank }}
          </span>
          <span>{{ row.full_name }} <span class="text-sm font-normal text-[#E9D5FF]">({{ row.division }})</span></span>
        </div>
        <span class="text-[#FDE68A]">{{ row.total_score }} pts</span>
      </div>
    </div>

    <div class="text-center text-xs text-[#E9D5FF]">ElokHub Interactive Quiz System</div>
  </div>
</template>
