import type { Guest } from "../../../shared/models";

const DEVICE_KEY = "orpheus.deviceUuid";

// LAN guests may be on plain HTTP, where randomUUID is unavailable.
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
    // Losing the device ID also loses ownership of queued songs.
    void navigator.storage?.persist?.().catch(() => {});
  }
  return id;
}

export function sessionTokenFromPath(): string {
  const parts = window.location.pathname.split("/").filter(Boolean);
  if (parts[0] === "s" && parts[1]) return decodeURIComponent(parts[1]);
  return "";
}

export function loadGuest(token: string): Guest | null {
  const raw = localStorage.getItem(`orpheus.guest.${token}`);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as Guest;
  } catch {
    return null;
  }
}

export function saveGuest(token: string, guest: Guest): void {
  localStorage.setItem(
    `orpheus.guest.${token}`,
    JSON.stringify({ id: guest.id, name: guest.name }),
  );
}
