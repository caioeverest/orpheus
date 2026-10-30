import { QueueStatus, type LeaderboardEntry, type QueueItem } from "../lib/api";
import type { ScoreResult } from "../lib/scoring";

// Developer rollout only: lets a dev jump straight into the play-surface
// overlays (score reveal / end scoreboard) without finishing a real queue.
export type DevScreen = "none" | "score" | "scoreboard";

const clamp = (n: number) => Math.max(0, Math.min(100, Math.round(n)));

export function devScoreItem(): QueueItem {
  return {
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
}

export function devScoreResult(overall: number): ScoreResult {
  return {
    overall: clamp(overall),
    pitch: clamp(overall + 6),
    energy: clamp(overall - 9),
    timing: clamp(overall + 2),
  };
}

export function devLeaderboard(): LeaderboardEntry[] {
  return [
    { SingerName: "Dev Singer", Songs: 3, TotalScore: 264, AverageScore: 88 },
    { SingerName: "Ana", Songs: 2, TotalScore: 180, AverageScore: 90 },
    { SingerName: "Bob", Songs: 1, TotalScore: 95, AverageScore: 95 },
    { SingerName: "Cleo", Songs: 2, TotalScore: 170, AverageScore: 85 },
  ];
}

interface Props {
  screen: DevScreen;
  onScreen: (s: DevScreen) => void;
  score: number;
  onScore: (n: number) => void;
}

export default function DevScreenNav({
  screen,
  onScreen,
  score,
  onScore,
}: Props) {
  const tab = (value: DevScreen, label: string) => (
    <button
      onClick={() => onScreen(value)}
      className={`rounded-md px-2.5 py-1 text-xs font-semibold transition ${
        screen === value
          ? "bg-emerald-500 text-black"
          : "bg-white/10 text-neutral-300 hover:bg-white/20"
      }`}
    >
      {label}
    </button>
  );

  return (
    <div className="absolute bottom-3 left-3 z-50 flex flex-col gap-2 rounded-xl border border-white/10 bg-black/80 p-2.5 font-mono text-neutral-200 shadow-2xl backdrop-blur">
      <div className="flex items-center gap-2">
        <span className="text-[10px] tracking-widest text-emerald-400 uppercase">
          dev
        </span>
        {tab("none", "Off")}
        {tab("score", "Score")}
        {tab("scoreboard", "Board")}
      </div>
      {screen === "score" && (
        <div className="flex items-center gap-2">
          <input
            type="range"
            min={0}
            max={100}
            value={score}
            onChange={(e) => onScore(Number(e.target.value))}
            className="w-40 accent-emerald-400"
          />
          <span className="w-8 text-right text-xs tabular-nums">{score}</span>
        </div>
      )}
    </div>
  );
}
