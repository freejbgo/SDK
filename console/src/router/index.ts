import { createRouter, createWebHistory } from 'vue-router'
import InstancesView from '../views/InstancesView.vue'
import LoginView from '../views/LoginView.vue'
import RegisterView from '../views/RegisterView.vue'
import UnknownView from '../views/UnknownView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: LoginView },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/register', name: 'register', component: RegisterView },
    { path: '/instances', name: 'instances', component: InstancesView },
    { path: '/:pathMatch(.*)*', name: 'unknown', component: UnknownView },
  ],
})
