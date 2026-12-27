export interface Settings {
  GapSeconds: number;
  CountdownSeconds: number;
  PreloadCount: number;
  EndTrimSeconds: number;
  DisplayMode: string;
  IconChoice: string;
  Locale: string;
}

const KEY = "orpheus.settings";

export const DEFAULTS: Readonly<Settings> = {
  GapSeconds: 20,
  CountdownSeconds: 10,
  PreloadCount: 3,
  EndTrimSeconds: 6,
  DisplayMode: "auto",
  IconChoice: "icon",
  Locale: "en",
};

export function getStoredSettings(): Settings {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...DEFAULTS, ...JSON.parse(raw) } : { ...DEFAULTS };
  } catch {
    return { ...DEFAULTS };
  }
}

export function storeSettings(next: Settings): Settings {
  const merged: Settings = { ...DEFAULTS, ...next };
  try {
    localStorage.setItem(KEY, JSON.stringify(merged));
  } catch {
    /* ignore quota/availability errors */
  }
  return merged;
}
