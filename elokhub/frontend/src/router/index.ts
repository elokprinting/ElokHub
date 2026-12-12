import { createRouter, createWebHistory } from 'vue-router'
import CheckInView from '../views/participant/CheckInView.vue'
import PassView from '../views/participant/PassView.vue'
import RundownView from '../views/participant/RundownView.vue'
import InstanCameraView from '../views/participant/InstanCameraView.vue'
import GalleryView from '../views/participant/GalleryView.vue'
import QuizNotesView from '../views/participant/QuizNotesView.vue'
import StageWallView from '../views/stage/StageWallView.vue'
import StageTimerView from '../views/stage/StageTimerView.vue'
import StageQuizView from '../views/stage/StageQuizView.vue'
import StageMasterView from '../views/stage/StageMasterView.vue'
import AdminLoginView from '../views/admin/AdminLoginView.vue'
import AdminDashboardView from '../views/admin/AdminDashboardView.vue'
import OperatorConsoleView from '../views/operator/OperatorConsoleView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: PassView },
    { path: '/p/:qr_token', component: PassView },
    { path: '/checkin', component: CheckInView },
    { path: '/rundown', component: RundownView },
    { path: '/instan', component: InstanCameraView },
    { path: '/galeri', component: GalleryView },
    { path: '/quiz', component: QuizNotesView },
    { path: '/stage', component: StageMasterView },
    { path: '/wall', component: StageWallView },
    { path: '/stage-timer', component: StageTimerView },
    { path: '/stage-quiz', component: StageQuizView },
    { path: '/admin/login', component: AdminLoginView },
    { path: '/admin', component: AdminDashboardView },
    { path: '/operator', component: OperatorConsoleView },
  ],
})

export default router
