// Service worker like the one open.spotify.com registers: it answers for its own assets and lets every other request
// fall through to the network. Falling through is not the same as having no worker. A page controlled by a worker
// has all its subresource requests routed through the worker's loader, and on that route Chrome refuses a redirect to
// a chrome-extension:// URL (net::ERR_UNSAFE_REDIRECT). That is what broke ad replacement in the field, so the mock
// has to have a controlling worker.
self.addEventListener('install', function (event) {
  self.skipWaiting();
});

self.addEventListener('activate', function (event) {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('fetch', function (event) {
  var url = new URL(event.request.url);
  if (url.pathname.indexOf('/sw-managed/') === 0) {
    event.respondWith(fetch(event.request));
  }
});
