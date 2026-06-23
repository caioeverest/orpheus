// Player/UI settings used to live in the embedded backend's SQLite store. With
// the cloud-thin player they are host-local presentation prefs, so they live in
// localStorage alongside micPrefs/scoringPrefs.
import type { Settings } from "./api";

const KEY = "orpheus.settings";

const DEFAULTS: Settings = {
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
