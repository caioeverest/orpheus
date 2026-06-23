// Orpheus guest service worker. Its only job is Web Push: show the
// "you're up next" notification when the tab is backgrounded or the phone is
// locked, and focus/open the guest app when the notification is tapped.
/* global self, clients */

self.addEventListener("push", (event) => {
  let payload = {};
  try {
    payload = event.data ? event.data.json() : {};
  } catch {
    payload = {};
  }
  const title = payload.title || "You're up next 🎤";
  const body = payload.body || "It's almost your turn.";
  const url = payload.url || "/";

  event.waitUntil(
    self.registration.showNotification(title, {
      body,
      tag: "orpheus-up-next",
      renotify: true,
      vibrate: [200, 100, 200],
      data: { url },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const target = (event.notification.data && event.notification.data.url) || "/";
  event.waitUntil(
    clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then((wins) => {
        for (const win of wins) {
          if ("focus" in win) return win.focus();
        }
        if (clients.openWindow) return clients.openWindow(target);
        return undefined;
      }),
  );
});
