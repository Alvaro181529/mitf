// Service Worker mínimo para instalabilidad PWA MITF Field Service (US-21).
// Por seguridad RBAC, no cachea respuestas autenticadas de API ni evidencias privadas.
const SW_VERSION = "mitf-pwa-v1"

self.addEventListener("install", (event) => {
  self.skipWaiting()
  event.waitUntil(Promise.resolve())
})

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== SW_VERSION).map((k) => caches.delete(k)))
    ).then(() => self.clients.claim())
  )
})

self.addEventListener("fetch", (event) => {
  // Passthrough directo al servidor como fuente de verdad
  if (event.request.method !== "GET") return
})
