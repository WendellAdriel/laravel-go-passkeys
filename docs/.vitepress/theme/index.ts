import { h } from 'vue'
import DefaultTheme from 'vitepress/theme'
import Ceremony from './components/Ceremony.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  Layout: () => h(DefaultTheme.Layout, null, {
    'home-hero-after': () => h(Ceremony),
  }),
}
