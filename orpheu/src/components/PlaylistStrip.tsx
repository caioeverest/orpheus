import type { QueueItem } from "../lib/api";
import { useT } from "../lib/i18n";

interface Props {
  current: QueueItem | null;
  upcoming: QueueItem[];
}

export default function PlaylistStrip({ current, upcoming }: Props) {
  const t = useT();
  return (
    <div className="pointer-events-none absolute inset-x-0 top-0 z-10 flex items-center gap-2 overflow-x-auto bg-gradient-to-b from-black/80 to-transparent px-4 py-3">
      {current && (
        <div className="flex-none rounded-full bg-emerald-500/20 px-4 py-1.5 text-sm font-medium text-emerald-200 ring-1 ring-emerald-400/30">
          <span className="mr-1.5 text-[10px] tracking-wide text-emerald-300/80 uppercase">
            {t("strip.now")}
          </span>
          {current.Title} — {current.SingerName}
        </div>
      )}
      {upcoming.map((it) => (
        <div
          key={it.ID}
          className="flex-none rounded-full bg-white/10 px-3 py-1.5 text-sm text-neutral-300"
        >
          {it.Title} <span className="text-neutral-500">— {it.SingerName}</span>
        </div>
      ))}
      {!current && upcoming.length === 0 && (
        <div className="flex-none px-2 py-1.5 text-sm text-neutral-500">
          {t("presenter.queueEmpty")}
        </div>
      )}
    </div>
  );
}
