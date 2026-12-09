import {createApp, type Component} from 'vue'
import {createPinia} from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import App from '@/App.vue'
import { installGlobalErrorHandler } from '@/error-handler'
import { getQueryClient } from '@/queries/client'
import '@/style.css';

function mount(root: Component): void {
  const app = createApp(root).use(createPinia()).use(VueQueryPlugin, { queryClient: getQueryClient() })
  installGlobalErrorHandler(app)
  app.mount('#app')
}

// The desktop app opens the pop-out match tracker at /?tracker: a second,
// small window that is the capture checklist and nothing else. A lazy chunk,
// so the main window never downloads it.
if (new URLSearchParams(window.location.search).has('tracker')) {
  void import('@/components/tracker/TrackerApp.vue').then(m => { mount(m.default) })
} else {
  mount(App)
}
