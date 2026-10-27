import type { LeaderboardEntry } from "./api";

// Maximum number of singers shown on the end-of-session scoreboard overlay.
export const SCOREBOARD_TOP_N = 3;

export function topEntries(entries: LeaderboardEntry[]): LeaderboardEntry[] {
  return [...entries]
    .sort(
      (a, b) =>
        b.AverageScore - a.AverageScore ||
        b.TotalScore - a.TotalScore ||
        (a.SingerName < b.SingerName
          ? -1
          : a.SingerName > b.SingerName
            ? 1
            : 0),
    )
    .slice(0, SCOREBOARD_TOP_N);
}
