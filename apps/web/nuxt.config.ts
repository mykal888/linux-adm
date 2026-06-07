export default defineNuxtConfig({
  compatibilityDate: '2024-11-01',
  devtools: { enabled: true },
  css: ['~/assets/css/tailwind.css'],

  vite: {
    plugins: []
  },

  nitro: {
    experimental: {
      websocket: true
    }
  },

  modules: ['@nuxtjs/tailwindcss']
})