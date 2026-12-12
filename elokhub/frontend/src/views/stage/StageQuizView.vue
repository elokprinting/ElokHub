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
  <div class="min-h-screen elok-deep-grad text-white p-10 flex flex-col justify-between relative overflow-hidden">
    <div class="pointer-events-none fixed inset-3 rounded-2xl border border-[#F5CB5C]/50"></div>

    <div class="relative z-10 flex items-center justify-between px-2 lux-down">
      <div class="flex items-center gap-3">
        <PhTrophy :size="30" weight="duotone" class="text-[#FDE68A]" />
        <span class="text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          LIVE QUIZ RECALL · ANNUAL MEETING ELOK 2027
        </span>
      </div>
      <span v-if="quizData" class="px-4 py-1.5 rounded-full bg-white/15 border border-white/20 text-sm font-bold tabular-nums">
        {{ quizData.total_answers }} Jawaban Masuk
      </span>
    </div>

    <main class="relative z-10 my-auto">
      <Transition name="quiz-morph" mode="out-in">
        <div v-if="quizData?.state.status === 'IDLE'" key="idle" class="text-center space-y-3">
          <PhTrophy :size="60" weight="duotone" class="lux-zoom mx-auto text-[#F5CB5C]" />
          <h1 class="lux-rise text-4xl font-extrabold text-[#FDE68A]" style="--d: 100ms">Siap Bermain Quiz Recall!</h1>
          <p class="lux-rise text-xl text-[#E9D5FF]" style="--d: 180ms">Buka tab Quiz di HP masing-masing peserta.</p>
        </div>

        <div
          v-else-if="(quizData?.state.status === 'QUESTION_OPEN' || quizData?.state.status === 'ANSWER_REVEALED') && quizData?.active_question"
          :key="`q-${quizData.active_question.id}-${quizData.state.status}`"
          class="max-w-4xl w-full mx-auto space-y-8"
        >
          <h1 class="lux-down text-3xl md:text-4xl font-extrabold text-center leading-snug">
            {{ quizData.active_question.question_text }}
          </h1>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div
              v-for="(opt, idx) in (['A', 'B', 'C', 'D'] as const)"
              :key="opt"
              class="lux-rise p-5 rounded-2xl border-2 text-lg font-bold flex items-center justify-between transition-all"
              :style="{ '--d': `${220 + idx * 140}ms` }"
              :class="
                quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt
                  ? 'bg-emerald-500/35 border-emerald-300 text-white shadow-[0_0_28px_rgba(16,185,129,0.35)] scale-[1.02]'
                  : 'bg-white/10 border-white/20'
              "
            >
              <span>
                <strong class="text-[#FDE68A] mr-2">{{ opt }}.</strong>
                {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
              </span>
              <span v-if="quizData.state.status === 'ANSWER_REVEALED'" class="text-sm text-[#FDE68A] tabular-nums">
                {{ quizData.option_counts[opt] || 0 }}
              </span>
            </div>
          </div>
        </div>

        <div v-else-if="quizData?.state.status === 'LEADERBOARD'" key="board" class="max-w-3xl w-full mx-auto space-y-4">
          <h1 class="lux-down text-3xl font-extrabold text-center text-[#FDE68A]">KLASEMEN QUIZ RECALL</h1>
          <div
            v-for="(row, idx) in quizData.leaderboard"
            :key="row.participant_id"
            class="lux-rise p-4 rounded-2xl bg-white/10 border flex items-center justify-between text-lg font-bold"
            :class="idx === 0 ? 'border-[#F5CB5C] shadow-[0_0_24px_rgba(245,203,92,0.25)]' : 'border-white/20'"
            :style="{ '--d': `${260 + idx * 140}ms` }"
          >
            <div class="flex items-center gap-4">
              <span class="w-9 h-9 rounded-xl bg-[#F5CB5C] text-[#2B0942] flex items-center justify-center font-extrabold">
                {{ row.rank }}
              </span>
              <span>{{ row.full_name }} <span class="text-sm font-normal text-[#E9D5FF]">({{ row.division }})</span></span>
            </div>
            <span class="text-[#FDE68A] tabular-nums">{{ row.total_score }} pts</span>
          </div>
        </div>
      </Transition>
    </main>

    <div class="relative z-10 text-center text-xs text-[#E9D5FF]">ElokHub Interactive Quiz System</div>
  </div>
</template>

<style scoped>
.quiz-morph-enter-active {
  transition:
    opacity 1.25s cubic-bezier(0.16, 1, 0.3, 1),
    transform 1.3s cubic-bezier(0.16, 1, 0.3, 1),
    clip-path 1.25s cubic-bezier(0.16, 1, 0.3, 1),
    filter 1.25s ease;
}
.quiz-morph-leave-active {
  transition:
    opacity 0.78s cubic-bezier(0.45, 0, 0.55, 1),
    transform 0.8s cubic-bezier(0.45, 0, 0.55, 1),
    filter 0.75s ease;
}
.quiz-morph-enter-from {
  opacity: 0;
  transform: translateY(28px) scale(0.95);
  clip-path: inset(0 6% 0 6%);
  filter: blur(10px) brightness(1.25);
}
.quiz-morph-enter-to {
  opacity: 1;
  transform: translateY(0) scale(1);
  clip-path: inset(0 0% 0 0%);
  filter: blur(0) brightness(1);
}
.quiz-morph-leave-to {
  opacity: 0;
  transform: translateY(-20px) scale(0.95);
  filter: blur(8px) brightness(0.5);
}
.lux-down {
  animation: luxDown 1.15s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-rise {
  animation: luxRise 1.15s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-zoom {
  animation: luxZoom 1.25s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
@keyframes luxDown {
  from { opacity: 0; transform: translateY(-22px); filter: blur(5px); }
  to { opacity: 1; transform: translateY(0); filter: blur(0); }
}
@keyframes luxRise {
  from { opacity: 0; transform: translateY(26px); filter: blur(5px); }
  to { opacity: 1; transform: translateY(0); filter: blur(0); }
}
@keyframes luxZoom {
  from { opacity: 0; transform: scale(0.86); filter: blur(8px); }
  to { opacity: 1; transform: scale(1); filter: blur(0); }
}
</style>
