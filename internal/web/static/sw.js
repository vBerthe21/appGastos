// Service worker: un programita que el navegador instala aparte de la página
// y que se mete entre la app y la red. El nuestro hace una sola cosa:
// si no hay internet, en vez del dinosaurio de Chrome muestra nuestra página "Sin conexión".
// Los datos SIEMPRE se piden al servidor: no guardamos gastos en el celular.

const CACHE = "gastos-v1";
const OFFLINE = "/static/offline.html";

// Al instalarse, guarda la página "Sin conexión" (y lo que usa) en el celular.
self.addEventListener("install", (evento) => {
  evento.waitUntil(
    caches.open(CACHE).then((cache) => cache.addAll([OFFLINE, "/static/estilos.css", "/static/tema.js"]))
  );
  self.skipWaiting();
});

// Al activarse una versión nueva, borra las cachés viejas.
self.addEventListener("activate", (evento) => {
  evento.waitUntil(
    caches.keys().then((claves) =>
      Promise.all(claves.filter((c) => c !== CACHE).map((c) => caches.delete(c)))
    )
  );
  self.clients.claim();
});

// Cada vez que se pide una página: primero la red; si falla, la página "Sin conexión".
self.addEventListener("fetch", (evento) => {
  if (evento.request.mode !== "navigate") return; // CSS, imágenes, HTMX: que siga normal
  evento.respondWith(fetch(evento.request).catch(() => caches.match(OFFLINE)));
});
