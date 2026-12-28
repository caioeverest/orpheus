import type { LeaderboardEntry } from "../lib/api";
import { useT } from "../lib/i18n";

const MEDAL = ["text-amber-300", "text-neutral-300", "text-orange-400"];

interface Props {
  entries: LeaderboardEntry[];
  size?: "sm" | "lg";
}

export default function ScoreboardList({ entries, size = "sm" }: Props) {
  const t = useT();
  const lg = size === "lg";

  return (
    <ol className={`flex flex-col overflow-y-auto ${lg ? "gap-2.5" : "gap-2"}`}>
      {entries.map((e, i) => (
        <li
          key={e.SingerName}
          className={`flex items-center gap-4 rounded-2xl border border-white/5 bg-white/5 ${
            lg ? "px-9 py-7" : "px-4 py-3"
          }`}
        >
          <span
            className={`font-bold tabular-nums ${
              lg ? "w-16 text-[clamp(2.5rem,5vw,6.8rem)]" : "w-6 text-lg"
            } ${MEDAL[i] ?? "text-neutral-500"}`}
          >
            {i + 1}
          </span>
          <div className="flex flex-1 flex-col">
            <span
              className={`font-medium text-neutral-100 ${
                lg ? "text-[clamp(1.75rem,3.5vw,3.2rem)]" : ""
              }`}
            >
              {e.SingerName}
            </span>
            <span
              className={`text-neutral-400 ${
                lg ? "text-[clamp(1rem,1.9vw,1.6rem)]" : "text-xs"
              }`}
            >
              {e.Songs}{" "}
              {e.Songs === 1
                ? t("leaderboard.songOne")
                : t("leaderboard.songMany")}{" "}
              · {e.TotalScore} {t("leaderboard.total")}
            </span>
          </div>
          <span
            className={`font-bold text-emerald-300 tabular-nums ${
              lg ? "text-[clamp(2.5rem,5vw,6.8rem)]" : "text-2xl"
            }`}
          >
            {Math.round(e.AverageScore)}
          </span>
        </li>
      ))}
    </ol>
  );
}
