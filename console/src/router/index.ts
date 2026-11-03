import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '../views/LoginView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: LoginView },
    { path: '/login', name: 'login', component: LoginView },
  ],
})
