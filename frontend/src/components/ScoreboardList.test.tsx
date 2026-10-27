import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { LeaderboardEntry } from "../lib/api";
import ScoreboardList from "./ScoreboardList";

const entries: LeaderboardEntry[] = [
  { SingerName: "Alice", Songs: 2, TotalScore: 180, AverageScore: 90 },
  { SingerName: "Bob", Songs: 1, TotalScore: 95, AverageScore: 95 },
  { SingerName: "Cleo", Songs: 3, TotalScore: 210, AverageScore: 70 },
];

describe("ScoreboardList", () => {
  it("renders ranks, names and the count/total line at lg size", () => {
    render(<ScoreboardList entries={entries} size="lg" />);

    const rows = screen.getAllByRole("listitem");
    expect(rows).toHaveLength(3);

    expect(within(rows[0]).getByText("Alice")).toBeInTheDocument();
    expect(within(rows[0]).getByText("1")).toHaveClass("w-16");
    expect(rows[0].textContent).toContain("2 songs");
    expect(rows[0].textContent).toContain("180 total");
  });

  it("renders the compact variant at sm size", () => {
    render(<ScoreboardList entries={entries} />);

    const rows = screen.getAllByRole("listitem");
    expect(within(rows[0]).getByText("1")).toHaveClass("w-6");
    expect(rows[0]).not.toHaveClass("px-9");
  });
});
