import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: () => import('../views/participant/PassView.vue') },
    { path: '/p/:qr_token', component: () => import('../views/participant/PassView.vue') },
    { path: '/checkin', component: () => import('../views/participant/CheckInView.vue') },
    { path: '/rundown', component: () => import('../views/participant/RundownView.vue') },
    { path: '/instan', component: () => import('../views/participant/InstanCameraView.vue') },
    { path: '/galeri', component: () => import('../views/participant/GalleryView.vue') },
    { path: '/quiz', component: () => import('../views/participant/QuizNotesView.vue') },
    { path: '/stage', component: () => import('../views/stage/StageMasterView.vue') },
    { path: '/wall', component: () => import('../views/stage/StageWallView.vue') },
    { path: '/stage-timer', component: () => import('../views/stage/StageTimerView.vue') },
    { path: '/stage-quiz', component: () => import('../views/stage/StageQuizView.vue') },
    { path: '/admin/login', component: () => import('../views/admin/AdminLoginView.vue') },
    { path: '/admin', component: () => import('../views/admin/AdminDashboardView.vue') },
    { path: '/acara', component: () => import('../views/acara/AcaraStudioView.vue') },
    { path: '/dokumentasi', component: () => import('../views/dokumentasi/DokumentasiStudioView.vue') },
    { path: '/operator', component: () => import('../views/operator/OperatorConsoleView.vue') },
  ],
})

export default router
