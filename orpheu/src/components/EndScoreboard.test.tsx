import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LeaderboardEntry } from "../lib/api";

const mocks = vi.hoisted(() => ({
  ActiveSession: vi.fn(),
  Leaderboard: vi.fn(),
}));

vi.mock("../lib/api", () => ({
  App: {
    ActiveSession: mocks.ActiveSession,
    Leaderboard: mocks.Leaderboard,
  },
}));

vi.mock("../lib/i18n", () => ({
  useT: () => (key: string) => key,
}));

import EndScoreboard from "./EndScoreboard";

const board: LeaderboardEntry[] = [
  { SingerName: "Alice", Songs: 2, TotalScore: 180, AverageScore: 90 },
  { SingerName: "Bob", Songs: 1, TotalScore: 95, AverageScore: 95 },
  { SingerName: "Cleo", Songs: 3, TotalScore: 210, AverageScore: 70 },
  { SingerName: "Dan", Songs: 1, TotalScore: 60, AverageScore: 60 },
];

describe("EndScoreboard", () => {
  beforeEach(() => {
    mocks.ActiveSession.mockReset();
    mocks.Leaderboard.mockReset();
  });

  it("shows the idle hint when there is no active session", async () => {
    mocks.ActiveSession.mockRejectedValue(new Error("no session"));

    render(<EndScoreboard />);

    expect(await screen.findByText("play.idleTitle")).toBeInTheDocument();
  });

  it("fetches the session leaderboard and caps it at three rows", async () => {
    mocks.ActiveSession.mockResolvedValue({ ID: 1 });
    mocks.Leaderboard.mockResolvedValue(board);

    render(<EndScoreboard />);

    expect(await screen.findByText("leaderboard.title")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
    expect(mocks.Leaderboard).toHaveBeenCalledWith(1);
  });

  it("skips fetching when entries are supplied", async () => {
    render(<EndScoreboard entries={board} />);

    expect(await screen.findByText("leaderboard.title")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
    expect(mocks.ActiveSession).not.toHaveBeenCalled();
    expect(mocks.Leaderboard).not.toHaveBeenCalled();
  });

  it("replaces the idle state when entries arrive after mount", async () => {
    mocks.ActiveSession.mockRejectedValue(new Error("no session"));

    const { rerender } = render(<EndScoreboard />);
    expect(await screen.findByText("play.idleTitle")).toBeInTheDocument();

    rerender(<EndScoreboard entries={board} />);

    expect(await screen.findByText("leaderboard.title")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
  });
});
