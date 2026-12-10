import { defineConfig } from 'vitepress'

const configuredBase = process.env.VITEPRESS_BASE ?? '/'
const base = configuredBase.endsWith('/') ? configuredBase : `${configuredBase}/`
const siteUrl = 'https://laravel-go-passkeys.wendelladriel.com'
const description = 'Passkeys for Laravel Go'

export default defineConfig({
  title: 'Passkeys for Laravel Go',
  description,
  base,
  cleanUrls: true,
  head: [
    ['link', { rel: 'icon', href: `${base}favicon.ico`, sizes: '48x48' }],
    ['link', { rel: 'icon', type: 'image/png', href: `${base}favicon-32x32.png`, sizes: '32x32' }],
    ['link', { rel: 'apple-touch-icon', href: `${base}apple-touch-icon.png` }],
    ['link', { rel: 'preconnect', href: 'https://fonts.googleapis.com' }],
    ['link', { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' }],
    ['link', { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,500;9..144,700&family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500&display=swap' }],
    ['meta', { name: 'theme-color', content: '#14332b' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'Passkeys for Laravel Go' }],
    ['meta', { property: 'og:description', content: description }],
    ['meta', { property: 'og:url', content: siteUrl }],
    ['meta', { property: 'og:image', content: `${siteUrl}/og.jpg` }],
    ['meta', { property: 'og:image:width', content: '1200' }],
    ['meta', { property: 'og:image:height', content: '630' }],
    ['meta', { property: 'og:image:alt', content: 'Passkeys for Laravel Go' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:image', content: `${siteUrl}/og.jpg` }],
    ['meta', { name: 'twitter:title', content: 'Passkeys for Laravel Go' }],
    ['meta', { name: 'twitter:description', content: description }],
  ],
  markdown: {
    theme: {
      light: 'min-light',
      dark: 'vitesse-dark',
    },
  },
  themeConfig: {
    logo: '/icon.png',
    nav: [
      { text: 'Guide', link: '/getting-started/installation' },
      { text: 'Routes', link: '/reference/routes' },
      { text: 'Go reference', link: 'https://pkg.go.dev/github.com/WendellAdriel/laravel-go-passkeys' },
    ],
    sidebar: [
      { text: 'Overview', link: '/overview' },
      {
        text: 'Getting Started',
        items: [
          { text: 'Installation', link: '/getting-started/installation' },
          { text: 'Configuration', link: '/getting-started/configuration' },
          { text: 'The Frontend', link: '/getting-started/frontend' },
          { text: 'Changelog', link: '/getting-started/changelog' },
        ],
      },
      {
        text: 'The Basics',
        items: [
          { text: 'Logging In', link: '/basics/logging-in' },
          { text: 'Managing Passkeys', link: '/basics/managing-passkeys' },
          { text: 'Confirming Identity', link: '/basics/confirming-identity' },
        ],
      },
      {
        text: 'Advanced',
        items: [
          { text: 'Customizing Routes', link: '/advanced/routes' },
          { text: 'Responses and Login Checks', link: '/advanced/customizing-responses' },
          { text: 'The Service API', link: '/advanced/service-api' },
          { text: 'Events', link: '/advanced/events' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Routes', link: '/reference/routes' },
          { text: 'Errors', link: '/reference/errors' },
          { text: 'Coming from PHP', link: '/reference/coming-from-php' },
        ],
      },
    ],
    search: {
      provider: 'local',
    },
    outline: [2, 3],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/WendellAdriel/laravel-go-passkeys' },
    ],
    editLink: {
      pattern: 'https://github.com/WendellAdriel/laravel-go-passkeys/edit/main/docs/:path',
      text: 'Edit this page on GitHub',
    },
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'Copyright © Wendell Adriel',
    },
  },
})
