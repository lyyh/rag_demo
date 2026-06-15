import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import AdminView from '@/views/AdminView.vue'
import LoginView from '@/views/LoginView.vue'
import WorkspaceView from '@/views/WorkspaceView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/workspace' },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/workspace', name: 'workspace', component: WorkspaceView },
    { path: '/admin', name: 'admin', component: AdminView }
  ]
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.name !== 'login' && !auth.token) {
    return { name: 'login' }
  }
  if (to.name === 'login' && auth.token) {
    return { name: 'workspace' }
  }
  if (to.name === 'admin' && !auth.isAdmin) {
    return { name: 'workspace' }
  }
  return true
})

export default router
