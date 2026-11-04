import { createApp } from 'vue'
import App from './App.vue'
import { i18n } from './i18n'
import { router } from './router'
import { fetchBranding } from './api/client'
import { applyFaviconHref } from './utils/favicon'
import './style.css'

async function bootstrap() {
  try {
    const branding = await fetchBranding()
    if (branding.faviconUrl) {
      applyFaviconHref(`${branding.faviconUrl}?v=${Date.now()}`)
    }
  } catch {
    // keep default document icon
  }
  createApp(App).use(i18n).use(router).mount('#app')
}

void bootstrap()
