// Microphone preferences are device-specific to this machine, so they live in
// localStorage rather than the synced app settings.
export interface MicPrefs {
  deviceId: string;
  monitor: boolean;
  volume: number;
}

const KEY = "orpheus.mic";
const DEFAULTS: MicPrefs = { deviceId: "", monitor: false, volume: 0.8 };

export function getMicPrefs(): MicPrefs {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...DEFAULTS, ...JSON.parse(raw) } : { ...DEFAULTS };
  } catch {
    return { ...DEFAULTS };
  }
}

export function setMicPrefs(patch: Partial<MicPrefs>): MicPrefs {
  const next = { ...getMicPrefs(), ...patch };
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    /* ignore quota/availability errors */
  }
  return next;
}
