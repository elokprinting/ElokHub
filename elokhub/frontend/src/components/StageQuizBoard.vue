<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  PhCheckCircle,
  PhMedal,
  PhSparkle,
  PhTimer,
  PhTrophy,
  PhUsers,
} from '@phosphor-icons/vue'
import type { QuizPayload } from '../types/elok'
import xpansionHeroImg from '../assets/brand/xpansion_hero.png'

const props = defineProps<{
  quizData: QuizPayload | null
  titleLabel?: string
}>()

const nowMs = ref(Date.now())
let quizTick: number | null = null

const remainingSec = computed(() => {
  const st = props.quizData?.state
  if (!st || st.status !== 'QUESTION_OPEN' || !st.ends_at_unix_ms) return 0
  return Math.max(0, Math.ceil((st.ends_at_unix_ms - nowMs.value) / 1000))
})

onMounted(() => {
  quizTick = window.setInterval(() => {
    if (props.quizData?.state.status === 'QUESTION_OPEN') {
      nowMs.value = Date.now()
    }
  }, 250)
})

onUnmounted(() => {
  if (quizTick) clearInterval(quizTick)
})

const optionColors: Record<'A' | 'B' | 'C' | 'D', string> = {
  A: 'from-violet-500 to-purple-700 text-white',
  B: 'from-sky-500 to-blue-700 text-white',
  C: 'from-amber-400 to-orange-600 text-[#2B0942]',
  D: 'from-rose-500 to-pink-700 text-white',
}

const totalOptionVotes = computed(() => {
  const counts = props.quizData?.option_counts
  if (!counts) return 0
  return (counts.A || 0) + (counts.B || 0) + (counts.C || 0) + (counts.D || 0)
})

function pctFor(opt: 'A' | 'B' | 'C' | 'D'): number {
  const tot = totalOptionVotes.value
  if (tot <= 0) return 0
  const count = props.quizData?.option_counts?.[opt] || 0
  return Math.round((count / tot) * 100)
}

const topThree = computed(() => (props.quizData?.leaderboard || []).slice(0, 3))
const restBoard = computed(() => (props.quizData?.leaderboard || []).slice(3, 10))
</script>

<template>
  <Transition name="attr-luxury" mode="out-in">
    <!-- IDLE STATE -->
    <div v-if="!quizData || quizData.state.status === 'IDLE'" key="q-idle" class="text-center space-y-5 max-w-3xl mx-auto">
      <div class="lux-down inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/65 text-xs font-bold tracking-[0.22em] uppercase text-[#FDE68A]" style="--d: 180ms">
        <PhSparkle weight="duotone" class="w-4 h-4 text-[#F5CB5C]" />
        <span>{{ titleLabel || 'GAMES & QUIZ RECALL INTERAKTIF' }}</span>
      </div>
      <div class="relative inline-flex items-center justify-center py-1">
        <div
          class="xpansion-halo pointer-events-none absolute -inset-x-10 -inset-y-4 rounded-full"
          style="background: radial-gradient(circle, rgba(245, 203, 92, 0.25), transparent 72%)"
        ></div>
        <img
          :src="xpansionHeroImg"
          alt="ELOK 2027 XPANSION"
          class="xpansion-hero-float relative w-[260px] sm:w-[340px] h-auto object-contain mx-auto drop-shadow-[0_14px_30px_rgba(4,6,24,0.65)]"
          style="--d: 340ms"
        />
      </div>
      <h1 class="lux-rise font-ppt-serif gold-metallic-shimmer text-3xl md:text-5xl font-bold" style="--d: 520ms">
        Siap Uji Ketangkasan &amp; Recall?
      </h1>
      <p class="lux-rise text-base md:text-xl text-[#E8EEFF]" style="--d: 700ms">
        Buka menu <strong>Quiz</strong> di HP Anda untuk bersiap menjawab secepat dan setepat mungkin!
      </p>
    </div>

    <!-- ACTIVE QUESTION / ANSWER REVEALED -->
    <div
      v-else-if="(quizData.state.status === 'QUESTION_OPEN' || quizData.state.status === 'ANSWER_REVEALED') && quizData.active_question"
      :key="`q-active-${quizData.active_question.id}-${quizData.state.status}`"
      class="w-full max-w-5xl mx-auto space-y-6"
    >
      <!-- Status Strip -->
      <div class="lux-down flex flex-wrap items-center justify-between gap-3" style="--d: 120ms">
        <div
          class="inline-flex items-center gap-2 px-4 py-1.5 rounded-full border text-xs font-extrabold tracking-widest uppercase"
          :class="
            quizData.state.status === 'QUESTION_OPEN'
              ? 'bg-emerald-500/20 border-emerald-300 text-emerald-200'
              : 'bg-[#F5CB5C]/20 border-[#F5CB5C] text-[#FFF6C6]'
          "
        >
          <span
            class="w-2 h-2 rounded-full"
            :class="quizData.state.status === 'QUESTION_OPEN' ? 'bg-emerald-400 animate-ping' : 'bg-[#F5CB5C]'"
          ></span>
          {{ quizData.state.status === 'QUESTION_OPEN' ? 'PERTANYAAN DIBUKA' : 'KUNCI JAWABAN TERBUKA' }}
        </div>

        <div
          v-if="quizData.state.status === 'QUESTION_OPEN'"
          class="inline-flex items-center gap-2 px-5 py-1.5 rounded-full border text-sm font-black tabular-nums shadow-md transition-colors"
          :class="
            remainingSec <= 5
              ? 'bg-rose-500/35 border-rose-300 text-rose-100 animate-pulse'
              : 'bg-[#F5CB5C]/25 border-[#F5CB5C] text-[#FFF6C6]'
          "
        >
          <PhTimer weight="duotone" class="w-4 h-4" />
          <span>{{ remainingSec }} dtk</span>
        </div>

        <div class="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/60 text-xs font-bold text-[#FDE68A] tabular-nums">
          <PhUsers weight="duotone" class="w-4 h-4 text-[#F5CB5C]" />
          <span>{{ quizData.total_answers }} Jawaban Masuk</span>
        </div>
      </div>

      <!-- Question Card -->
      <div class="lux-rise card-sheen p-6 md:p-8 rounded-3xl bg-[#090D30]/88 border-2 border-[#F5CB5C]/80 shadow-2xl text-center space-y-3" style="--d: 260ms">
        <div class="text-xs font-extrabold tracking-[0.25em] uppercase text-[#67E8F9]">
          SOAL #{{ quizData.active_question.sort_order || 1 }} · {{ quizData.active_question.points_base }} POIN
        </div>
        <h1 class="font-ppt-serif text-2xl md:text-4xl font-bold text-white leading-snug">
          {{ quizData.active_question.question_text }}
        </h1>
      </div>

      <!-- 2x2 Option Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="(opt, idx) in (['A', 'B', 'C', 'D'] as const)"
          :key="opt"
          class="lux-rise relative overflow-hidden p-4 md:p-5 rounded-2xl border-2 transition-all duration-500"
          :style="{ '--d': `${420 + idx * 110}ms` }"
          :class="
            quizData.state.status === 'ANSWER_REVEALED'
              ? quizData.active_question.correct_option === opt
                ? 'card-sheen bg-emerald-500/25 border-emerald-300 shadow-[0_0_32px_rgba(16,185,129,0.35)] scale-[1.02]'
                : 'bg-[#090D30]/55 border-white/10 opacity-60'
              : 'bg-[#090D30]/82 border-white/25 hover:border-[#F5CB5C]/60'
          "
        >
          <!-- Animated Live Vote Share Bar when Revealed -->
          <div
            v-if="quizData.state.status === 'ANSWER_REVEALED'"
            class="absolute inset-y-0 left-0 transition-all duration-700 pointer-events-none"
            :class="quizData.active_question.correct_option === opt ? 'bg-emerald-400/20' : 'bg-white/10'"
            :style="{ width: `${pctFor(opt)}%` }"
          ></div>

          <div class="relative z-10 flex items-center justify-between gap-3">
            <div class="flex items-center gap-3.5 min-w-0">
              <span
                class="w-10 h-10 rounded-xl bg-gradient-to-br flex items-center justify-center font-black text-base shrink-0 shadow-sm"
                :class="optionColors[opt]"
              >
                {{ opt }}
              </span>
              <span class="text-base md:text-xl font-bold text-white leading-snug">
                {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
              </span>
            </div>

            <div v-if="quizData.state.status === 'ANSWER_REVEALED'" class="flex items-center gap-2 shrink-0">
              <PhCheckCircle weight="duotone" v-if="quizData.active_question.correct_option === opt" class="w-6 h-6 text-emerald-300" />
              <div class="text-right tabular-nums">
                <div class="text-sm font-black text-[#FDE68A]">{{ pctFor(opt) }}%</div>
                <div class="text-[11px] text-[#B6C0EA]">{{ quizData.option_counts[opt] || 0 }} org</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- TOP-3 PODIUM + LEADERBOARD -->
    <div v-else-if="quizData.state.status === 'LEADERBOARD'" key="q-board" class="w-full max-w-5xl mx-auto space-y-6">
      <div class="text-center space-y-2">
        <div class="lux-down inline-flex items-center gap-2 px-4 py-1 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/70 text-xs font-extrabold tracking-widest uppercase text-[#F5CB5C]" style="--d: 140ms">
          <PhTrophy weight="duotone" class="w-4 h-4" /> KLASEMEN SEMENTARA
        </div>
        <h1 class="lux-rise font-ppt-serif gold-metallic-shimmer text-3xl md:text-5xl font-bold" style="--d: 280ms">
          Peringkat Quiz Recall
        </h1>
      </div>

      <!-- Top 3 Podium Cards -->
      <div v-if="topThree.length > 0" class="grid grid-cols-1 md:grid-cols-3 gap-4 items-end">
        <div
          v-for="(row, idx) in topThree"
          :key="row.participant_id"
          class="lux-rise p-5 rounded-3xl border text-center space-y-2 card-sheen"
          :class="
            idx === 0
              ? 'md:order-2 bg-gradient-to-b from-[#3B1768]/95 to-[#0E1442]/95 border-2 border-[#F5CB5C] shadow-[0_0_38px_rgba(245,203,92,0.3)] md:pb-8'
              : idx === 1
                ? 'md:order-1 bg-[#090D30]/85 border-[#B6C0EA]/60'
                : 'md:order-3 bg-[#090D30]/85 border-amber-600/60'
          "
          :style="{ '--d': `${400 + idx * 140}ms` }"
        >
          <div
            class="w-12 h-12 rounded-2xl mx-auto flex items-center justify-center font-black text-xl"
            :class="idx === 0 ? 'bg-[#F5CB5C] text-[#2B0942]' : idx === 1 ? 'bg-slate-200 text-slate-900' : 'bg-amber-600 text-white'"
          >
            <PhTrophy weight="duotone" v-if="idx === 0" class="w-6 h-6" />
            <PhMedal weight="duotone" v-else class="w-6 h-6" />
          </div>
          <div class="text-xs font-extrabold tracking-widest uppercase text-[#F6D268]">Peringkat #{{ row.rank }}</div>
          <div class="text-xl font-extrabold text-white truncate">{{ row.full_name }}</div>
          <div class="text-xs text-[#B6C0EA] truncate">{{ row.division }}</div>
          <div class="font-ppt-num text-2xl font-black text-[#F5CB5C] pt-1">{{ row.total_score }} pts</div>
        </div>
      </div>

      <!-- Rank 4+ Table -->
      <div v-if="restBoard.length > 0" class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
        <div
          v-for="(row, idx) in restBoard"
          :key="row.participant_id"
          class="lux-rise p-3.5 rounded-2xl bg-[#090D30]/80 border border-white/15 flex items-center justify-between text-sm font-bold"
          :style="{ '--d': `${760 + idx * 90}ms` }"
        >
          <div class="flex items-center gap-3 min-w-0">
            <span class="w-7 h-7 rounded-lg bg-white/15 text-[#FDE68A] flex items-center justify-center font-black shrink-0">
              {{ row.rank }}
            </span>
            <div class="min-w-0">
              <div class="text-white truncate">{{ row.full_name }}</div>
              <div class="text-[11px] font-normal text-[#B6C0EA] truncate">{{ row.division }}</div>
            </div>
          </div>
          <span class="font-ppt-num text-[#FDE68A] font-black shrink-0">{{ row.total_score }} pts</span>
        </div>
      </div>
    </div>
  </Transition>
</template>
