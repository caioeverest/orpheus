// Web Push opt-in for the guest app. The service worker (served at
// /guest/sw.js) receives the "you're up next" push even when the tab is
// backgrounded or the phone is locked. iOS only delivers push to a home-screen
// install, so we detect that and degrade to the in-page banner fallback.
import type { GuestClient } from "./api";

const SW_URL = "/guest/sw.js";

export type PushOutcome =
  | "subscribed"
  | "denied"
  | "unsupported"
  | "ios-install-required"
  | "error";

function isIOS(): boolean {
  const ua = navigator.userAgent;
  const iPhone = /iPad|iPhone|iPod/.test(ua);
  // iPadOS 13+ masquerades as desktop Safari; detect the touch Mac.
  const iPad =
    navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1;
  return iPhone || iPad;
}

export function isStandalone(): boolean {
  return (
    window.matchMedia("(display-mode: standalone)").matches ||
    // Safari exposes a non-standard standalone flag.
    (navigator as unknown as { standalone?: boolean }).standalone === true
  );
}

function pushSupported(): boolean {
  return (
    "serviceWorker" in navigator &&
    "PushManager" in window &&
    "Notification" in window
  );
}

// pushAvailability reports whether system push can work on this device. On iOS
// it requires the add-to-home-screen install first.
export function pushAvailability():
  | "ok"
  | "ios-install-required"
  | "unsupported" {
  if (!pushSupported()) return "unsupported";
  if (isIOS() && !isStandalone()) return "ios-install-required";
  return "ok";
}

export function pushPermission(): NotificationPermission | "default" {
  if (!("Notification" in window)) return "default";
  return Notification.permission;
}

function urlBase64ToUint8Array(base64: string): Uint8Array<ArrayBuffer> {
  const padding = "=".repeat((4 - (base64.length % 4)) % 4);
  const normalized = (base64 + padding).replace(/-/g, "+").replace(/_/g, "/");
  const raw = window.atob(normalized);
  const out = new Uint8Array(new ArrayBuffer(raw.length));
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
  return out;
}

// enablePush registers the service worker, asks for notification permission,
// creates (or reuses) a PushSubscription, and stores it against the guest.
export async function enablePush(
  client: GuestClient,
  guestID: number,
  deviceUuid: string,
): Promise<PushOutcome> {
  const availability = pushAvailability();
  if (availability !== "ok") return availability;

  const vapidKey = await GuestClientVapidKey();
  if (!vapidKey) return "error";

  try {
    const reg = await navigator.serviceWorker.register(SW_URL);
    await navigator.serviceWorker.ready;

    const permission = await Notification.requestPermission();
    if (permission !== "granted") return "denied";

    let sub = await reg.pushManager.getSubscription();
    if (!sub) {
      sub = await reg.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(vapidKey),
      });
    }
    await client.subscribePush(guestID, deviceUuid, sub.toJSON());
    return "subscribed";
  } catch (err) {
    console.error("enabling push", err);
    return "error";
  }
}

async function GuestClientVapidKey(): Promise<string> {
  const res = await fetch(`${window.location.origin}/api/vapid-public-key`);
  if (!res.ok) return "";
  const body = (await res.json()) as { key?: string };
  return body.key ?? "";
}
