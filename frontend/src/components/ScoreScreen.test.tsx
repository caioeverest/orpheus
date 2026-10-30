import { act, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { QueueStatus, type QueueItem } from "../lib/api";
import type { ScoreResult } from "../lib/scoring";
import ScoreScreen from "./ScoreScreen";

vi.mock("../lib/i18n", () => ({
  useT: () => (key: string) => key,
}));

const item: QueueItem = {
  ID: -1,
  SessionID: -1,
  GuestID: null,
  CompanionGuestIDs: [],
  Position: 0,
  VideoID: "dev",
  Title: "Bohemian Rhapsody (Karaoke)",
  Artist: "Queen",
  ArtworkURL: "",
  SingerName: "Dev Singer",
  Status: QueueStatus.StatusPlaying,
  Score: null,
  SungAt: null,
};

const result: ScoreResult = { overall: 88, pitch: 94, energy: 79, timing: 90 };

afterEach(() => {
  vi.useRealTimers();
});

describe("ScoreScreen", () => {
  it("renders nothing without an item", () => {
    const { container } = render(
      <ScoreScreen item={null} result={null} unavailable={false} />,
    );

    expect(container.firstChild).toBeNull();
  });

  it("shows the no-microphone notice when scoring is unavailable", () => {
    render(<ScoreScreen item={item} result={null} unavailable />);

    expect(screen.getByText("score.noMic")).toBeInTheDocument();
  });

  it("shows the suspense state while the score is pending", () => {
    render(<ScoreScreen item={item} result={null} unavailable={false} />);

    expect(screen.getByText("score.calculating")).toBeInTheDocument();
  });

  it("reveals the overall score once counting finishes", async () => {
    vi.useFakeTimers({
      toFake: ["setTimeout", "requestAnimationFrame", "performance"],
    });

    render(<ScoreScreen item={item} result={result} unavailable={false} />);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(1600);
    });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });

    expect(screen.getByText("88")).toBeInTheDocument();
  });
});
