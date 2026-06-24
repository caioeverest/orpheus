import { describe, expect, it } from "vitest";
import type { LeaderboardEntry } from "./api";
import { SCOREBOARD_TOP_N, topEntries } from "./leaderboard";

function entry(rank: number): LeaderboardEntry {
  return {
    SingerName: `Singer ${rank}`,
    Songs: 1,
    TotalScore: 100 - rank,
    AverageScore: 100 - rank,
  };
}

describe("topEntries", () => {
  it("shows only the first 3 singers when 10 have scored", () => {
    const board = Array.from({ length: 10 }, (_, i) => entry(i + 1));

    const visible = topEntries(board);

    expect(visible).toHaveLength(SCOREBOARD_TOP_N);
    expect(visible.map((e) => e.SingerName)).toEqual([
      "Singer 1",
      "Singer 2",
      "Singer 3",
    ]);
  });

  it("does not pad when fewer than 3 singers have scored", () => {
    const board = [entry(1), entry(2)];

    expect(topEntries(board)).toHaveLength(2);
  });
});
