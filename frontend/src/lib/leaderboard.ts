// Maximum number of singers shown on the end-of-session scoreboard overlay.
export const SCOREBOARD_TOP_N = 3;

export function topEntries<T>(entries: T[]): T[] {
  return entries.slice(0, SCOREBOARD_TOP_N);
}
