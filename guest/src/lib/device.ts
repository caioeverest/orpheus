// Per-device identity for the guest. A stable localStorage UUID keeps "my
// songs" honest across refreshes and is the upsert key for the guest record.
const DEVICE_KEY = "orpheus.deviceUuid";

// crypto.randomUUID exists only in a secure context (https or localhost). The
// guest is served over plain http on a LAN IP at a party, so fall back to a
// v4 UUID built from getRandomValues, which is available on insecure origins.
function randomUUID(): string {
  if (typeof crypto.randomUUID === "function") return crypto.randomUUID();
  const b = crypto.getRandomValues(new Uint8Array(16));
  b[6] = (b[6] & 0x0f) | 0x40;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = Array.from(b, (x) => x.toString(16).padStart(2, "0"));
  return `${h[0]}${h[1]}${h[2]}${h[3]}-${h[4]}${h[5]}-${h[6]}${h[7]}-${h[8]}${h[9]}-${h[10]}${h[11]}${h[12]}${h[13]}${h[14]}${h[15]}`;
}

export function deviceUUID(): string {
  let id = localStorage.getItem(DEVICE_KEY);
  if (!id) {
    id = randomUUID();
    localStorage.setItem(DEVICE_KEY, id);
    // Ask the browser to keep this origin's storage. Without it, ITP/eviction
    // can drop the device id, and a new id means a new guest — the songs stay
    // on the server but the browser can no longer prove it owns them.
    void navigator.storage?.persist?.().catch(() => {});
  }
  return id;
}

// The session token is exposed to the page through the QR URL itself:
// /s/{token}. Read it back from the path.
export function sessionTokenFromPath(): string {
  const parts = window.location.pathname.split("/").filter(Boolean);
  if (parts[0] === "s" && parts[1]) return decodeURIComponent(parts[1]);
  return "";
}

export interface StoredGuest {
  id: number;
  name: string;
}

// The joined guest is remembered per session token so a refresh skips the name
// screen and keeps "my songs" attributed to the same guest.
export function loadGuest(token: string): StoredGuest | null {
  const raw = localStorage.getItem(`orpheus.guest.${token}`);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as StoredGuest;
  } catch {
    return null;
  }
}

export function saveGuest(token: string, guest: StoredGuest): void {
  localStorage.setItem(`orpheus.guest.${token}`, JSON.stringify(guest));
}
