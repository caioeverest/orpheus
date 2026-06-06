import type { LeaderboardEntry } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";
import ScoreboardList from "./ScoreboardList";

interface Props {
  entries: LeaderboardEntry[];
  onClose: () => void;
}

export default function Leaderboard({ entries, onClose }: Props) {
  const t = useT();
  return (
    <div className="absolute inset-0 z-30 flex items-center justify-center bg-black/80 backdrop-blur-sm">
      <div className="flex max-h-[80vh] w-full max-w-lg flex-col gap-4 rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl">
        <div className="flex items-center justify-between">
          <h2 className="text-xl font-semibold tracking-tight text-neutral-100">
            {t("leaderboard.title")}
          </h2>
          <Button onClick={onClose}>{t("leaderboard.close")}</Button>
        </div>

        {entries.length === 0 ? (
          <p className="py-8 text-center text-sm text-neutral-400">
            {t("leaderboard.empty")}
          </p>
        ) : (
          <ScoreboardList entries={entries} />
        )}
      </div>
    </div>
  );
}
