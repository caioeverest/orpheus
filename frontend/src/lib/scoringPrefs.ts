import { DEFAULT_SCORING, type ScoringParams } from "./scoring";

const KEY = "orpheus.scoring";

export function getScoringPrefs(): ScoringParams {
  try {
    const raw = localStorage.getItem(KEY);
    return raw
      ? { ...DEFAULT_SCORING, ...JSON.parse(raw) }
      : { ...DEFAULT_SCORING };
  } catch {
    return { ...DEFAULT_SCORING };
  }
}

export function setScoringPrefs(patch: Partial<ScoringParams>): ScoringParams {
  const next = { ...getScoringPrefs(), ...patch };
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    /* ignore quota/availability errors */
  }
  return next;
}

export function resetScoringPrefs(): ScoringParams {
  try {
    localStorage.removeItem(KEY);
  } catch {
    /* ignore */
  }
  return { ...DEFAULT_SCORING };
}
