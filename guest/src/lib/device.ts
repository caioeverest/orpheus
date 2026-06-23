// Per-device identity for the guest. A stable localStorage UUID keeps "my
// songs" honest across refreshes and is the upsert key for the guest record.
const DEVICE_KEY = "orpheus.deviceUuid";

export function deviceUUID(): string {
  let id = localStorage.getItem(DEVICE_KEY);
  if (!id) {
    id = crypto.randomUUID();
    localStorage.setItem(DEVICE_KEY, id);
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
