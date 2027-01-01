import { createRouter, createWebHistory } from 'vue-router'
import { readRole } from '../auth/session'
import ChangePasswordView from '../views/ChangePasswordView.vue'
import InstanceDetailView from '../views/InstanceDetailView.vue'
import InstancesView from '../views/InstancesView.vue'
import LoginView from '../views/LoginView.vue'
import ForgotPasswordView from '../views/ForgotPasswordView.vue'
import ResetPasswordView from '../views/ResetPasswordView.vue'
import VerifyEmailView from '../views/VerifyEmailView.vue'
import OperatorSettingsView from '../views/OperatorSettingsView.vue'
import OperatorIPAccessView from '../views/OperatorIPAccessView.vue'
import OperatorInstancesView from '../views/OperatorInstancesView.vue'
import OperatorInstanceDetailView from '../views/OperatorInstanceDetailView.vue'
import OperatorCustomersView from '../views/OperatorCustomersView.vue'
import OperatorNodesView from '../views/OperatorNodesView.vue'
import OperatorNodeGroupsView from '../views/OperatorNodeGroupsView.vue'
import OperatorUsageView from '../views/OperatorUsageView.vue'
import OperatorAuditView from '../views/OperatorAuditView.vue'
import OperatorAlertsView from '../views/OperatorAlertsView.vue'
import RegisterView from '../views/RegisterView.vue'
import SdkDownloadView from '../views/SdkDownloadView.vue'
import UnknownView from '../views/UnknownView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: LoginView },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/forgot-password', name: 'forgot-password', component: ForgotPasswordView },
    { path: '/reset-password', name: 'reset-password', component: ResetPasswordView },
    { path: '/verify-email', name: 'verify-email', component: VerifyEmailView },
    { path: '/register', name: 'register', component: RegisterView },
    { path: '/instances', name: 'instances', component: InstancesView },
    { path: '/instances/:id', name: 'instance-detail', component: InstanceDetailView },
    { path: '/account/password', name: 'change-password', component: ChangePasswordView },
    { path: '/sdk', name: 'sdk-download', component: SdkDownloadView },
    { path: '/operator/nodes', name: 'operator-nodes', component: OperatorNodesView },
    { path: '/operator/node-groups', name: 'operator-node-groups', component: OperatorNodeGroupsView },
    { path: '/operator/customers', name: 'operator-customers', component: OperatorCustomersView },
    { path: '/operator/instances', name: 'operator-instances', component: OperatorInstancesView },
    {
      path: '/operator/instances/:id/manage',
      name: 'operator-instance-manage',
      component: OperatorInstanceDetailView,
    },
    { path: '/operator/settings', name: 'operator-settings', component: OperatorSettingsView },
    { path: '/operator/security/ip-access', name: 'operator-ip-access', component: OperatorIPAccessView },
    { path: '/operator/usage', name: 'operator-usage', component: OperatorUsageView },
    { path: '/operator/audit', name: 'operator-audit', component: OperatorAuditView },
    { path: '/operator/alerts', name: 'operator-alerts', component: OperatorAlertsView },
    { path: '/operator/:pathMatch(.*)*', name: 'operator-other', component: UnknownView },
    { path: '/:pathMatch(.*)*', name: 'unknown', component: UnknownView },
  ],
})

router.beforeEach((to) => {
  const role = readRole()
  if (role === 'customer' && to.path.startsWith('/operator')) {
    return '/instances'
  }
  if (role === 'operator' && to.path.startsWith('/instances')) {
    return '/operator/nodes'
  }
  return true
})
