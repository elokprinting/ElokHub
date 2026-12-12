<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import StageBackdrop from '../../components/StageBackdrop.vue'
import type { QuizPayload } from '../../types/elok'
import { PhTrophy } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const quizData = ref<QuizPayload | null>(null)
const sweepKey = ref(0)
const xpansionLetters = ['X', 'P', 'A', 'N', 'S', 'I', 'O', 'N']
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
      <div class="flex items-center gap-3 lux-down" style="--d: 180ms">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-[#F5CB5C]/30 to-white/10 border border-[#F5CB5C]/65 flex items-center justify-center text-[#FDE68A]">
          <PhTrophy :size="24" weight="duotone" />
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs md:text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          <span>ELOK 2027 ·</span>
          <span class="inline-flex items-center gap-0.5" style="perspective: 600px">
            <span
              v-for="(ch, idx) in xpansionLetters"
              :key="'qz-' + ch + idx"
              class="xpansion-char gold-metallic-shimmer inline-block"
              :style="{ '--ld': `${380 + idx * 100}ms`, '--wd': `${1900 + idx * 150}ms` }"
            >
              {{ ch }}
            </span>
          </span>
          <span class="text-[#B6C0EA]">· LIVE QUIZ RECALL</span>
        </div>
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
      <Transition name="stage-grand" mode="out-in">
        <!-- IDLE HERO WITH XPANSION LETTER CHOREOGRAPHY -->
        <div v-if="!quizData || quizData.state.status === 'IDLE'" key="idle" class="text-center space-y-5 max-w-4xl">
          <PhTrophy :size="62" weight="duotone" class="lux-zoom mx-auto text-[#F5CB5C]" style="--d: 240ms" />
          <div class="lux-rise text-lg font-extrabold tracking-[0.35em] text-[#B6C0EA]" style="--d: 440ms">
            GAMES &amp; QUIZ RECALL · ELOK 2027
          </div>
          <div class="relative inline-flex items-center justify-center py-2">
            <div
              class="xpansion-halo pointer-events-none absolute -inset-x-10 -inset-y-4 rounded-full blur-2xl"
              style="background: radial-gradient(circle, rgba(245, 203, 92, 0.34), rgba(145, 28, 203, 0.2), transparent 72%)"
            ></div>
            <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
            <h1
              aria-label="XPANSION"
              class="relative inline-flex items-center justify-center gap-0.5 sm:gap-1.5 text-5xl md:text-7xl font-black tracking-tight"
              style="perspective: 900px"
            >
              <span
                v-for="(ch, idx) in xpansionLetters"
                :key="'qid-' + ch + idx"
                class="xpansion-char gold-metallic-shimmer inline-block drop-shadow-[0_14px_38px_rgba(245,203,92,0.42)]"
                :style="{ '--ld': `${660 + idx * 125}ms`, '--wd': `${2200 + idx * 165}ms` }"
              >
                {{ ch }}
              </span>
            </h1>
          </div>
          <div class="lux-line h-0.5 w-64 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 1450ms"></div>
          <p class="lux-rise text-xl text-[#E8EEFF]" style="--d: 1650ms">
            Buka tab Quiz di HP masing-masing peserta untuk bersiap menjawab!
          </p>
        </div>

        <!-- QUESTION OPEN / ANSWER REVEALED -->
        <div
          v-else-if="(quizData.state.status === 'QUESTION_OPEN' || quizData.state.status === 'ANSWER_REVEALED') && quizData.active_question"
          :key="`q-${quizData.active_question.id}-${quizData.state.status}`"
          class="max-w-4xl w-full mx-auto space-y-8"
        >
          <div class="space-y-3 text-center">
            <h1 class="lux-down text-3xl md:text-4xl font-extrabold leading-snug" style="--d: 260ms">
              {{ quizData.active_question.question_text }}
            </h1>
            <div class="lux-line h-0.5 w-48 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 440ms"></div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div
              v-for="(opt, idx) in (['A', 'B', 'C', 'D'] as const)"
              :key="opt"
              class="lux-rise p-5 rounded-2xl border-2 text-lg font-bold flex items-center justify-between transition-all"
              :style="{ '--d': `${560 + idx * 145}ms` }"
              :class="
                quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt
                  ? 'card-sheen bg-emerald-500/35 border-emerald-300 text-white shadow-[0_0_32px_rgba(16,185,129,0.4)] scale-[1.02]'
                  : 'bg-[#090D30]/75 border-white/25'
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

        <!-- LEADERBOARD -->
        <div v-else-if="quizData.state.status === 'LEADERBOARD'" key="board" class="max-w-3xl w-full mx-auto space-y-4">
          <div class="text-center space-y-2">
            <h1 class="lux-down gold-metallic-shimmer text-3xl md:text-4xl font-extrabold" style="--d: 220ms">KLASEMEN QUIZ RECALL</h1>
            <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 380ms"></div>
          </div>
          <div
            v-for="(row, idx) in quizData.leaderboard"
            :key="row.participant_id"
            class="lux-rise p-4 rounded-2xl bg-[#090D30]/80 border flex items-center justify-between text-lg font-bold"
            :class="idx === 0 ? 'card-sheen border-[#F5CB5C] shadow-[0_0_28px_rgba(245,203,92,0.3)]' : 'border-white/20'"
            :style="{ '--d': `${480 + idx * 145}ms` }"
          >
            <div class="flex items-center gap-4">
              <span class="w-9 h-9 rounded-xl bg-[#F5CB5C] text-[#2B0942] flex items-center justify-center font-extrabold">
                {{ row.rank }}
              </span>
              <span>{{ row.full_name }} <span class="text-sm font-normal text-[#B6C0EA]">({{ row.division }})</span></span>
            </div>
            <span class="text-[#FDE68A] tabular-nums">{{ row.total_score }} pts</span>
          </div>
        </div>
      </Transition>
    </main>

    <footer class="relative z-10 text-center text-xs tracking-widest uppercase text-[#FFF1B8]/80 pb-1">
      ELOK CREATIVE INDONESIA · ELOK PRINTING · ANNUAL MEETING 2027
    </footer>
  </StageBackdrop>
</template>
