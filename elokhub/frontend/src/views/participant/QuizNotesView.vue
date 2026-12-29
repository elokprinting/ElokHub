<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useTheme } from '../../composables/useTheme'
import { confirmAction } from '../../composables/useConfirmDialog'
import { apiRequest } from '../../api/client'
import type { QuizPayload } from '../../types/elok'
import {
  PhArrowsClockwise,
  PhCheckCircle,
  PhDownloadSimple,
  PhNotePencil,
  PhPaperPlaneRight,
  PhPencilSimple,
  PhSparkle,
  PhTimer,
  PhTrash,
  PhTrophy,
  PhWifiSlash,
  PhX,
  PhSun,
  PhMoon,
} from '@phosphor-icons/vue'

const participantStore = useParticipantStore()
const eventStore = useEventStore()
const { isDark, toggleTheme } = useTheme()

const activeTab = ref<'quiz' | 'notes'>('quiz')
const quizData = ref<QuizPayload | null>(null)
const submittingAns = ref(false)
const ansMsg = ref('')
const nowMs = ref(Date.now())
let tickTimer: number | null = null
const quizLoadErr = ref('')
const quizLoading = ref(false)

// Notes & Resolution State
const sessionRef = ref('Evaluasi 2026')
const noteContent = ref('')
const resolutionContent = ref('')
const savingNote = ref(false)
const noteMsg = ref('')
const noteIsError = ref(false)
const editingNoteId = ref<number | null>(null)

// server clock minus phone clock, so the countdown follows the server deadline
const clockOffsetMs = ref(0)

const remainingSec = computed(() => {
  const st = quizData.value?.state
  if (!st || st.status !== 'QUESTION_OPEN' || !st.ends_at_unix_ms) return 0
  return Math.max(0, Math.ceil((st.ends_at_unix_ms - (nowMs.value + clockOffsetMs.value)) / 1000))
})

// Answering is closed once a timed question's countdown reaches zero.
const quizTimeUp = computed(() => {
  const st = quizData.value?.state
  return Boolean(st && st.status === 'QUESTION_OPEN' && st.ends_at_unix_ms && remainingSec.value === 0)
})

const sessionNotesList = computed(() =>
  participantStore.notes.filter((n) => n.note_type === 'SESSION_NOTE')
)

async function fetchQuiz() {
  const q = participantStore.token ? `?qr_token=${encodeURIComponent(participantStore.token)}` : ''
  const sentAt = Date.now()
  const res = await apiRequest<QuizPayload>(`/api/public/quiz/state${q}`)
  const receivedAt = Date.now()
  if (res.data.server_now_ms) {
    clockOffsetMs.value = res.data.server_now_ms - Math.round((sentAt + receivedAt) / 2)
  }
  quizData.value = res.data
}

async function sendQuizAnswer(opt: 'A' | 'B' | 'C' | 'D') {
  if (!quizData.value?.active_question) return
  if (!participantStore.token) {
    ansMsg.value = 'Silakan check-in atau buka E-Pass Anda terlebih dahulu untuk ikut menjawab Quiz.'
    return
  }
  submittingAns.value = true
  ansMsg.value = ''
  try {
    await apiRequest('/api/public/quiz/answer', {
      method: 'POST',
      body: JSON.stringify({
        qr_token: participantStore.token,
        question_id: quizData.value.active_question.id,
        selected_option: opt,
      }),
    })
    await fetchQuiz()
  } catch (e: any) {
    ansMsg.value = e.message || 'Gagal mengirim jawaban'
  } finally {
    submittingAns.value = false
  }
}

async function submitSessionNote() {
  if (!noteContent.value.trim()) return
  savingNote.value = true
  noteMsg.value = ''
  noteIsError.value = false
  try {
    const isEdit = editingNoteId.value !== null
    await participantStore.saveNote({
      id: editingNoteId.value ?? undefined,
      note_type: 'SESSION_NOTE',
      session_ref: sessionRef.value,
      content: noteContent.value,
    })
    editingNoteId.value = null
    noteContent.value = ''
    noteMsg.value = isEdit ? 'Catatan sesi diperbarui!' : 'Catatan sesi tersimpan!'
  } catch (e: any) {
    noteIsError.value = true
    noteMsg.value = e.message || 'Gagal menyimpan catatan sesi'
  } finally {
    savingNote.value = false
  }
}

function startEditNote(n: { id: number; session_ref: string; content: string }) {
  editingNoteId.value = n.id
  sessionRef.value = n.session_ref || 'Evaluasi 2026'
  noteContent.value = n.content
  noteMsg.value = ''
}

function cancelEditNote() {
  editingNoteId.value = null
  noteContent.value = ''
}

async function removeNote(id: number) {
  const ok = await confirmAction({
    title: 'Hapus Catatan Sesi?',
    message: 'Catatan sesi ini akan dihapus permanen.',
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  noteMsg.value = ''
  noteIsError.value = false
  try {
    await participantStore.deleteNote(id)
    if (editingNoteId.value === id) {
      cancelEditNote()
    }
    noteMsg.value = 'Catatan sesi dihapus.'
  } catch (e: any) {
    noteIsError.value = true
    noteMsg.value = e.message || 'Gagal menghapus catatan'
  }
}

function downloadNotesTxt() {
  const lines: string[] = [
    'ELOKHUB — CATATAN & RESOLUSI ANNUAL MEETING 2027',
    `Peserta: ${participantStore.pass?.full_name || 'Peserta Elok'}`,
    '',
  ]
  if (resolutionContent.value.trim()) {
    lines.push('=== KARTU RESOLUSI & KOMITMEN 2027 ===')
    lines.push(resolutionContent.value.trim())
    lines.push('')
  }
  lines.push('=== CATATAN POIN SESI ===')
  for (const n of sessionNotesList.value) {
    lines.push(`[${n.session_ref}]`)
    lines.push(n.content)
    lines.push('')
  }
  const blob = new Blob([lines.join('\n')], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'catatan-elokhub-2027.txt'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

async function submitResolution() {
  if (!resolutionContent.value.trim()) return
  savingNote.value = true
  noteMsg.value = ''
  noteIsError.value = false
  try {
    await participantStore.saveNote({
      note_type: 'RESOLUTION_2027',
      content: resolutionContent.value,
      show_on_wall: true,
    })
    noteMsg.value = 'Kartu Resolusi 2027 Anda terkirim ke Dinding Acara!'
  } catch (e: any) {
    noteIsError.value = true
    noteMsg.value = e.message || 'Gagal mengirim resolusi'
  } finally {
    savingNote.value = false
  }
}

async function loadQuiz() {
  quizLoading.value = true
  try {
    await fetchQuiz()
    quizLoadErr.value = ''
  } catch (e: any) {
    // Keep showing the last known quiz state if we already have one.
    if (!quizData.value) quizLoadErr.value = e?.message || 'Gagal memuat quiz.'
  } finally {
    quizLoading.value = false
  }
}

onMounted(async () => {
  // Start realtime updates and the countdown first so a failed initial
  // request cannot leave the page frozen.
  eventStore.connectSSE({ onQuizUpdated: () => loadQuiz() })
  tickTimer = window.setInterval(() => {
    nowMs.value = Date.now()
  }, 500)

  const [, notesRes] = await Promise.allSettled([loadQuiz(), participantStore.fetchNotes()])
  if (notesRes.status === 'rejected') {
    noteIsError.value = true
    noteMsg.value = 'Catatan belum bisa dimuat. Periksa koneksi lalu buka ulang halaman ini.'
    return
  }
  const existingRes = participantStore.notes.find((n) => n.note_type === 'RESOLUTION_2027')
  if (existingRes) resolutionContent.value = existingRes.content
})

onUnmounted(() => {
  if (tickTimer) clearInterval(tickTimer)
})
</script>

<template>
  <div
    class="min-h-[100dvh] px-4 sm:px-6 lg:px-8 pt-4 sm:pt-7 pb-safe-dock transition-colors duration-300"
    :class="isDark ? 'elok-studio-dark' : 'elok-grid-bg text-[#2B0942]'"
  >
    <div class="max-w-5xl mx-auto space-y-4">
      <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-3">
        <div style="--d: 0ms" class="elok-card-in flex items-center justify-between gap-2">
          <h1 class="text-lg sm:text-xl font-extrabold text-[#2B0942]">Quiz &amp; Catatan</h1>
          <button
            type="button"
            :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
            class="px-2.5 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-xs font-bold text-[#661190] flex items-center gap-1 shadow-xs"
            @click="toggleTheme"
          >
            <PhSun v-if="isDark" :size="15" weight="duotone" class="text-[#FFCB80]" />
            <PhMoon v-else :size="15" weight="duotone" />
            <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
          </button>
        </div>

        <div style="--d: 80ms" class="elok-card-in grid grid-cols-2 md:w-[320px] gap-1.5 p-1 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs">
          <button
            @click="activeTab = 'quiz'"
            class="py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
            :class="activeTab === 'quiz' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhTrophy weight="duotone" class="w-4 h-4" /> Quiz
          </button>
          <button
            @click="activeTab = 'notes'"
            class="py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
            :class="activeTab === 'notes' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhNotePencil weight="duotone" class="w-4 h-4" /> Catatan
          </button>
        </div>
      </div>

      <!-- LIVE QUIZ TAB -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="activeTab === 'quiz' && quizData" key="qz-live" class="grid grid-cols-1 md:grid-cols-12 gap-4 items-start">
        <div :class="quizData.leaderboard.length > 0 ? 'md:col-span-7' : 'md:col-span-12 max-w-2xl mx-auto w-full'">
        <Transition name="elok-tab" mode="out-in">
        <div
          v-if="quizData.state.status === 'IDLE'"
          key="qz-idle"
          class="p-6 rounded-2xl bg-white border border-[#DCDFF2] text-center space-y-2.5 shadow-xs"
        >
          <div class="elok-float w-12 h-12 rounded-2xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center mx-auto">
            <PhTrophy weight="duotone" class="w-6 h-6" />
          </div>
          <h2 class="text-sm font-extrabold">Menunggu Quiz</h2>
          <p class="text-xs text-[#6B5B7B]">
            Soal akan muncul otomatis saat dimulai.
          </p>
        </div>

        <div
          v-else-if="(quizData.state.status === 'QUESTION_OPEN' || quizData.state.status === 'ANSWER_REVEALED') && quizData.active_question"
          :key="`qz-${quizData.state.status}-${quizData.active_question.id}`"
          class="p-4 rounded-2xl bg-white border border-[#DCDFF2] space-y-3.5 shadow-xs"
        >
          <div class="flex items-center justify-between text-xs">
            <span
              class="px-2.5 py-1 rounded-full font-extrabold"
              :class="quizData.state.status === 'QUESTION_OPEN' ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-800'"
            >
              {{ quizData.state.status === 'QUESTION_OPEN' ? 'SOAL DIBUKA' : 'KUNCI JAWABAN' }}
            </span>
            <span
              class="px-2.5 py-1 rounded-full bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1 tabular-nums"
              :class="quizData.state.status === 'QUESTION_OPEN' && !quizTimeUp && remainingSec <= 5 ? 'animate-pulse' : ''"
            >
              <PhTimer weight="duotone" class="w-3.5 h-3.5" /> {{ remainingSec }}d
            </span>
          </div>

          <h2 class="text-base font-extrabold text-[#2B0942] leading-snug">
            {{ quizData.active_question.question_text }}
          </h2>

          <div class="space-y-2">
            <button
              v-for="(opt, optIdx) in (['A', 'B', 'C', 'D'] as const)"
              :key="opt"
              :style="{ '--d': `${120 + optIdx * 70}ms` }"
              @click="sendQuizAnswer(opt)"
              :disabled="quizData.state.status !== 'QUESTION_OPEN' || Boolean(quizData.my_answer) || submittingAns || quizTimeUp"
              class="elok-card-in w-full text-left p-3 rounded-2xl border text-xs font-bold flex items-center justify-between gap-2.5 transition-all"
              :class="{
                'elok-purple-grad text-white border-transparent shadow-sm': quizData.my_answer === opt && quizData.state.status === 'QUESTION_OPEN',
                'bg-emerald-50 border-emerald-400 text-emerald-900': quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt,
                'bg-[#F4F2FA] border-[#DCDFF2] text-[#2B0942] hover:border-[#911CCB]': quizData.my_answer !== opt && !(quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt),
              }"
            >
              <span class="flex items-center gap-2.5 min-w-0">
                <span
                  class="w-7 h-7 rounded-xl flex items-center justify-center font-black shrink-0"
                  :class="
                    quizData.my_answer === opt && quizData.state.status === 'QUESTION_OPEN'
                      ? 'bg-white/20 text-white'
                      : 'bg-white text-[#661190] border border-[#DCDFF2]'
                  "
                >
                  {{ opt }}
                </span>
                <span class="leading-snug">
                  {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
                </span>
              </span>
              <PhCheckCircle weight="duotone" v-if="quizData.my_answer === opt" class="elok-pop-in w-4 h-4 shrink-0" />
            </button>
          </div>

          <p v-if="quizData.my_answer" class="elok-pop-in text-xs font-bold text-[#661190] text-center">
            Jawaban terkirim ({{ quizData.my_answer }})
          </p>
          <p v-else-if="quizTimeUp" class="text-xs font-bold text-amber-700 text-center">
            Waktu habis.
          </p>
          <p v-if="ansMsg" class="text-xs text-rose-600 font-semibold text-center">{{ ansMsg }}</p>
        </div>
        <div v-else key="qz-lb-spacer"></div>
        </Transition>
        </div>

        <!-- Leaderboard -->
        <div
          v-if="quizData.leaderboard.length > 0"
          class="md:col-span-5 p-4 sm:p-5 rounded-2xl bg-white border border-[#DCDFF2] space-y-2.5 shadow-xs"
        >
          <h3 class="text-sm font-bold text-[#2B0942] flex items-center gap-2">
            <PhTrophy weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Klasemen Sementara
          </h3>
          <TransitionGroup tag="div" name="elok-list" class="relative space-y-2.5">
          <div
            v-for="row in quizData.leaderboard"
            :key="row.participant_id"
            class="flex items-center justify-between p-2.5 rounded-xl bg-[#F4F2FA] text-xs"
          >
            <div class="flex items-center gap-2.5">
              <span class="w-6 h-6 rounded-lg elok-purple-grad text-white font-bold flex items-center justify-center">
                {{ row.rank }}
              </span>
              <div>
                <div class="font-bold">{{ row.full_name }}</div>
                <div class="text-[11px] text-[#6B5B7B]">{{ row.division }}</div>
              </div>
            </div>
            <Transition name="elok-swap" mode="out-in">
              <span :key="row.total_score" class="font-extrabold text-[#661190]">{{ row.total_score }} pts</span>
            </Transition>
          </div>
          </TransitionGroup>
        </div>
        <div
          v-else-if="quizData.state.status === 'LEADERBOARD'"
          class="elok-card-in md:col-span-5 p-5 rounded-2xl bg-white border border-[#DCDFF2] text-center text-xs text-[#6B5B7B] shadow-xs"
        >
          <PhTrophy weight="duotone" class="w-6 h-6 text-[#911CCB] mx-auto mb-1.5 opacity-60" />
          <div class="font-bold text-[#2B0942]">Klasemen Sementara</div>
          <p class="mt-1">Belum ada skor jawaban yang tercatat untuk sesi kuis ini.</p>
        </div>
      </div>

      <!-- Quiz state not loaded yet (loading or network error) -->
      <div
        v-else-if="activeTab === 'quiz'"
        key="qz-pending"
        class="max-w-2xl mx-auto w-full p-6 rounded-2xl bg-white border border-[#DCDFF2] text-center space-y-2.5 shadow-xs"
      >
        <template v-if="quizLoadErr">
          <div class="w-12 h-12 rounded-2xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center mx-auto">
            <PhWifiSlash weight="duotone" class="w-6 h-6" />
          </div>
          <h2 class="text-sm font-extrabold">Quiz belum bisa dimuat</h2>
          <p class="text-xs text-[#6B5B7B]">{{ quizLoadErr }}</p>
          <button
            @click="loadQuiz"
            :disabled="quizLoading"
            class="px-4 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold inline-flex items-center gap-1.5 disabled:opacity-60"
          >
            <PhArrowsClockwise weight="bold" class="w-3.5 h-3.5" :class="quizLoading ? 'animate-spin' : ''" />
            {{ quizLoading ? 'Memuat…' : 'Coba Lagi' }}
          </button>
        </template>
        <div v-else class="space-y-2.5" aria-label="Memuat quiz">
          <div class="elok-skeleton h-4 w-1/3 mx-auto rounded-full"></div>
          <div class="elok-skeleton h-10 rounded-2xl"></div>
          <div class="elok-skeleton h-10 rounded-2xl"></div>
          <p class="text-xs text-[#6B5B7B]">Memuat quiz…</p>
        </div>
      </div>

      <!-- NOTES & RESOLUTION TAB -->
      <div v-else-if="activeTab === 'notes'" key="qz-notes" class="space-y-4">
        <Transition name="elok-reveal">
          <div
            v-if="noteMsg"
            class="p-3 rounded-xl border text-xs font-bold"
            :class="noteIsError ? 'bg-rose-50 border-rose-200 text-rose-800' : 'bg-emerald-50 border-emerald-200 text-emerald-800'"
          >
            {{ noteMsg }}
          </div>
        </Transition>

        <div class="grid grid-cols-1 md:grid-cols-12 gap-4 items-start">
        <!-- Resolution 2027 Card -->
        <div style="--d: 40ms" class="elok-card-in elok-sheen md:col-span-5 p-4 sm:p-5 rounded-2xl elok-deep-grad text-white space-y-3 shadow-md">
          <div class="flex items-center gap-2 text-xs font-bold text-[#FDE68A]">
            <PhSparkle weight="duotone" class="w-4 h-4" />
            Resolusi 2027
          </div>
          <textarea
            v-model="resolutionContent"
            rows="3"
            maxlength="240"
            placeholder="Tulis resolusi Anda untuk 2027..."
            class="w-full p-3 rounded-xl bg-white/15 border border-white/20 text-xs text-white placeholder-white/60 focus:outline-none"
          ></textarea>
          <button
            @click="submitResolution"
            :disabled="savingNote"
            class="w-full py-2.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] text-xs font-extrabold flex items-center justify-center gap-1.5"
          >
            <PhPaperPlaneRight weight="duotone" class="w-4 h-4" /> Kirim Resolusi
          </button>
        </div>

        <!-- Personal Recall Notes -->
        <div style="--d: 120ms" class="elok-card-in md:col-span-7 p-4 sm:p-5 rounded-2xl bg-white border border-[#DCDFF2] space-y-3 text-xs shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-sm font-bold text-[#2B0942]">Catatan Sesi</h2>
            <button
              v-if="sessionNotesList.length || resolutionContent.trim()"
              type="button"
              @click="downloadNotesTxt"
              class="px-2.5 py-1.5 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1 text-[11px]"
            >
              <PhDownloadSimple weight="bold" class="w-3.5 h-3.5" /> Unduh
            </button>
          </div>
          <select v-model="sessionRef" class="w-full p-2.5 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold">
            <option>Evaluasi 2026</option>
            <option>Grand Launching 2027</option>
            <option>Action Plan M&amp;S</option>
            <option>Action Plan FHC</option>
            <option>Action Plan Operational</option>
          </select>
          <textarea
            v-model="noteContent"
            rows="3"
            placeholder="Catat poin angka atau keputusan penting sesi ini..."
            class="w-full p-3 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] focus:outline-none focus:border-[#911CCB]"
          ></textarea>
          <div class="flex gap-2">
            <button
              @click="submitSessionNote"
              :disabled="savingNote"
              class="flex-1 py-2.5 rounded-xl elok-purple-grad text-white font-bold"
            >
              {{ editingNoteId !== null ? 'Perbarui' : 'Simpan Catatan' }}
            </button>
            <button
              v-if="editingNoteId !== null"
              type="button"
              @click="cancelEditNote"
              class="px-3.5 py-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#6B5B7B] font-bold flex items-center gap-1"
            >
              <PhX weight="bold" class="w-3.5 h-3.5" /> Batal
            </button>
          </div>

          <TransitionGroup v-if="sessionNotesList.length" tag="div" name="elok-list" class="relative pt-2 space-y-2 border-t border-[#DCDFF2]">
            <div v-for="n in sessionNotesList" :key="n.id" class="p-2.5 rounded-xl bg-[#F4F2FA] flex items-start justify-between gap-2">
              <div class="min-w-0 flex-1">
                <div class="font-bold text-[#661190]">{{ n.session_ref }}</div>
                <p class="mt-0.5 text-[#2B0942] whitespace-pre-line">{{ n.content }}</p>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  @click="startEditNote(n)"
                  class="p-1.5 rounded-lg text-[#661190] hover:bg-white"
                  title="Edit catatan"
                >
                  <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  @click="removeNote(n.id)"
                  class="p-1.5 rounded-lg text-rose-600 hover:bg-white"
                  title="Hapus catatan"
                >
                  <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </TransitionGroup>
        </div>
        </div>
      </div>
      </Transition>
    </div>
  </div>
</template>
