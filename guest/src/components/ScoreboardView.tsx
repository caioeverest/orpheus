import { useEffect, useState } from "react";
import type { GuestClient, LeaderboardEntry } from "../lib/api";
import type { T } from "../lib/i18n";

interface Props {
  client: GuestClient;
  guestName: string;
  // A changing signature (the live queue) refetches after every score.
  refreshKey: unknown;
  t: T;
}

const MEDAL = ["text-amber-300", "text-white/70", "text-orange-400"];

export default function ScoreboardView({
  client,
  guestName,
  refreshKey,
  t,
}: Props) {
  const [entries, setEntries] = useState<LeaderboardEntry[] | null>(null);

  useEffect(() => {
    let cancelled = false;
    client
      .leaderboard()
      .then((rows) => {
        if (!cancelled) setEntries(rows);
      })
      .catch(() => {
        if (!cancelled) setEntries([]);
      });
    return () => {
      cancelled = true;
    };
  }, [client, refreshKey]);

  return (
    <div className="px-4 pt-4 pb-28">
      {entries !== null && entries.length === 0 && (
        <p className="mt-16 text-center text-sm text-white/40">
          {t("ranking.empty")}
        </p>
      )}

      {entries !== null && entries.length > 0 && (
        <ol className="space-y-2">
          {entries.map((e, i) => {
            const mine = e.SingerName === guestName;
            return (
              <li
                key={e.SingerName}
                className={`flex items-center gap-3 rounded-2xl border p-3 ${
                  mine
                    ? "border-fuchsia-400/30 bg-fuchsia-500/10"
                    : "border-white/10 bg-white/5"
                }`}
              >
                <span
                  className={`w-7 shrink-0 text-center text-xl font-extrabold tabular-nums ${
                    MEDAL[i] ?? "text-white/40"
                  }`}
                >
                  {i + 1}
                </span>
                <div className="min-w-0 flex-1">
                  <p className="flex items-center gap-2 text-sm font-semibold">
                    <span className="truncate">{e.SingerName}</span>
                    {mine && (
                      <span className="shrink-0 rounded-full bg-fuchsia-500/25 px-2 py-0.5 text-[10px] font-medium text-fuchsia-100">
                        {t("ranking.you")}
                      </span>
                    )}
                  </p>
                  <p className="truncate text-xs text-white/50">
                    {e.Songs}{" "}
                    {e.Songs === 1
                      ? t("ranking.songOne")
                      : t("ranking.songMany")}{" "}
                    · {e.TotalScore} {t("ranking.total")}
                  </p>
                </div>
                <span className="shrink-0 text-2xl font-extrabold text-emerald-300 tabular-nums">
                  {Math.round(e.AverageScore)}
                </span>
              </li>
            );
          })}
        </ol>
      )}
    </div>
  );
}
