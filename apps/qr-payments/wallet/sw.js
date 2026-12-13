// Minimal service worker: caches the app shell so the wallet opens offline; API calls always go to the network.
const C = "esi-wallet-v1", SHELL = ["/wallet/", "/wallet/app.js", "/shared/esi.mjs", "/shared/brand.css", "/vendor/jsQR.js", "/wallet/manifest.webmanifest", "/wallet/icon-192.png"];
self.addEventListener("install", (e) => e.waitUntil(caches.open(C).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting())));
self.addEventListener("activate", (e) => e.waitUntil(self.clients.claim()));
self.addEventListener("fetch", (e) => { const u = new URL(e.request.url); if (e.request.method !== "GET" || u.pathname.startsWith("/api/")) return;
  e.respondWith(fetch(e.request).then((r) => { const cp = r.clone(); caches.open(C).then((c) => c.put(e.request, cp)); return r; }).catch(() => caches.match(e.request))); });
