// The website is a static single page app: `nuxt generate` builds it into .output/public, which the Go backend embeds
// and serves next to its API (see embed.go).
const backend = process.env.CAMPFIRE_TOOLS_BACKEND_URL || "http://127.0.0.1:8084";

export default defineNuxtConfig({
  ssr: false,
  // The same code builds the same files. Nuxt otherwise stamps a random build id into every page.
  buildId: "campfire-tools",
  experimental: {
    // The app manifest checks for new deployments, which a static single page app doesn't need.
    appManifest: false,
  },
  compatibilityDate: "2026-01-01",
  modules: ["@nuxt/ui", "@vueuse/nuxt"],
  css: ["~/assets/css/main.css"],
  devtools: { enabled: false },
  ui: {
    // The fonts ship in public/fonts, so builds don't download any.
    fonts: false,
  },
  icon: {
    // There is no Nitro server in a static build to serve icons from, so bundle the used ones.
    provider: process.env.NODE_ENV === "development" ? "server" : "none",
    // Off /api, which the dev server forwards to the backend.
    localApiEndpoint: "/_nuxt_icon",
    clientBundle: {
      scan: { globInclude: ["**/*.{vue,ts,js}"], globExclude: ["node_modules", ".nuxt", ".output", "dist"] },
      sizeLimitKb: 1024,
    },
  },
  colorMode: {
    preference: "system",
    fallback: "dark",
    storageKey: "campfire-tools-theme",
  },
  nitro: {
    preset: "static",
    hooks: {
      // Keeps builds of the same code identical.
      "prerender:generate"(route) {
        route.contents = route.contents?.replace(/("prerenderedAt":1,"serverRendered":2\},)\d+/, (_, head: string) => `${head}0`);
      },
    },
  },
  app: {
    head: {
      title: "Campfire Tools",
      htmlAttrs: { lang: "en" },
      meta: [
        { name: "viewport", content: "width=device-width, initial-scale=1, viewport-fit=cover" },
        { name: "theme-color", content: "#1a1a1a", media: "(prefers-color-scheme: dark)" },
        { name: "theme-color", content: "#ffffff", media: "(prefers-color-scheme: light)" },
        { name: "description", content: "Tools for Campfire club organizers: raffles, checklists, exports, stats and more." },
        { property: "og:title", content: "Campfire Tools" },
        { property: "og:image", content: "/campfire-tools-mini.png" },
      ],
      link: [
        { rel: "icon", type: "image/svg+xml", href: "/favicon.svg" },
        { rel: "icon", type: "image/png", sizes: "64x64", href: "/favicon.png" },
        { rel: "apple-touch-icon", sizes: "180x180", href: "/apple-touch-icon.png" },
      ],
    },
  },
  vite: {
    // markercluster adds itself to the global L of Leaflet, which only works with both bundled the same way.
    optimizeDeps: { include: ["leaflet", "leaflet.markercluster"] },
    server: {
      // The dev server can be shared through these domains to try it on a phone.
      allowedHosts: [".stupid.topi.lol", ".dev.topi.lol"],
      // `npm run dev` talks to the Go backend for everything that isn't the website.
      proxy: {
        "/api": { target: backend, changeOrigin: false },
        "/images": { target: backend, changeOrigin: false },
        "/tracker/login": { target: backend, changeOrigin: false },
        "/auth": { target: backend, changeOrigin: false },
      },
    },
  },
});
