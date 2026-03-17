import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('../views/Dashboard.vue')
  },
  {
    path: '/global',
    name: 'Global',
    component: () => import('../views/Global.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
