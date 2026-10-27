import { useEffect, useState } from "react";
import { App, type LeaderboardEntry } from "../lib/api";
import { topEntries } from "../lib/leaderboard";
import { useT } from "../lib/i18n";
import ScoreboardList from "./ScoreboardList";

// Shown on the play surface when the queue is exhausted and nothing is playing:
// the session scoreboard, or the idle hint when no one has scored yet.
interface Props {
  entries?: LeaderboardEntry[];
}

export default function EndScoreboard({ entries: entriesProp }: Props) {
  const t = useT();
  const [entries, setEntries] = useState<LeaderboardEntry[] | null>(
    entriesProp ?? null,
  );

  useEffect(() => {
    if (entriesProp) {
      setEntries(entriesProp);
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const session = await App.ActiveSession();
        const board = await App.Leaderboard(session.ID);
        if (!cancelled) setEntries(board);
      } catch {
        if (!cancelled) setEntries([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [entriesProp]);

  if (entries === null) return null;

  if (entries.length === 0) {
    return (
      <div className="absolute inset-0 flex flex-col items-center justify-center gap-1 text-center">
        <span className="mb-1 text-4xl">🎤</span>
        <p className="text-lg text-neutral-300">{t("play.idleTitle")}</p>
        <p className="text-sm text-neutral-500">{t("play.idleHint")}</p>
      </div>
    );
  }

  return (
    <div className="absolute inset-0 flex flex-col items-center justify-center gap-5 bg-black/85 px-6">
      <h2 className="text-[clamp(2.5rem,6vw,6.75rem)] font-black tracking-tight text-neutral-100">
        {t("leaderboard.title")}
      </h2>
      <div className="w-full max-w-6xl">
        <ScoreboardList entries={topEntries(entries)} size="lg" />
      </div>
    </div>
  );
}
