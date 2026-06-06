import { QueueStatus, type QueueItem } from "../lib/api";
import { useT } from "../lib/i18n";

interface Props {
  items: QueueItem[];
  onReorder: (orderedIDs: number[]) => void;
  onRemove: (id: number) => void;
}

const statusStyle: Record<string, string> = {
  [QueueStatus.StatusQueued]: "text-neutral-400",
  [QueueStatus.StatusPlaying]: "text-emerald-300",
  [QueueStatus.StatusDone]: "text-sky-300",
  [QueueStatus.StatusSkipped]: "text-neutral-600 line-through",
};

export default function QueueList({ items, onReorder, onRemove }: Props) {
  const t = useT();
  const move = (idx: number, dir: -1 | 1) => {
    const next = [...items];
    const j = idx + dir;
    if (j < 0 || j >= next.length) return;
    [next[idx], next[j]] = [next[j], next[idx]];
    onReorder(next.map((it) => it.ID));
  };

  const upNextID = items.find(
    (it) => it.Status === QueueStatus.StatusQueued,
  )?.ID;

  return (
    <section className="flex h-full min-h-0 flex-col gap-3 rounded-3xl border border-white/10 bg-white/[0.03] p-4">
      <div className="flex items-baseline justify-between px-1">
        <h2 className="text-sm font-semibold tracking-tight text-neutral-300">
          {t("queue.title")}
        </h2>
        <span className="text-xs text-neutral-500">
          {t("queue.count", { count: items.length })}
        </span>
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto pr-1">
        {items.length === 0 && (
          <div className="flex flex-1 flex-col items-center justify-center gap-2 px-2 text-center text-neutral-500">
            <span className="text-3xl">🎤</span>
            <p className="text-sm">{t("queue.empty")}</p>
          </div>
        )}
        {items.map((it, idx) => (
          <div
            key={it.ID}
            className="queue-enter flex items-center gap-3 rounded-2xl border border-white/10 bg-white/5 p-3"
          >
            <span className="w-5 flex-none text-center text-xs text-neutral-500">
              {idx + 1}
            </span>
            <div className="min-w-0 flex-1">
              <p
                className={`truncate text-sm font-medium ${statusStyle[it.Status] ?? ""}`}
              >
                {it.Title}
                {it.Artist && (
                  <span className="text-neutral-400"> ({it.Artist})</span>
                )}
                <span className="text-neutral-400"> — {it.SingerName}</span>
              </p>
              <div className="flex items-center gap-2 text-xs text-neutral-500">
                <span>{t(`status.${it.Status}`)}</span>
                {it.ID === upNextID && (
                  <span className="rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] font-medium tracking-wide text-emerald-300 uppercase">
                    {t("queue.upNext")}
                  </span>
                )}
                {it.Score != null && (
                  <span>· {t("queue.points", { score: it.Score })}</span>
                )}
              </div>
            </div>
            <div className="flex flex-none items-center gap-1">
              <button
                onClick={() => move(idx, -1)}
                disabled={idx === 0}
                aria-label={t("queue.moveUp")}
                className="rounded-lg border border-white/10 px-2 py-1 text-xs text-neutral-300 transition hover:bg-white/10 disabled:opacity-30"
              >
                ↑
              </button>
              <button
                onClick={() => move(idx, 1)}
                disabled={idx === items.length - 1}
                aria-label={t("queue.moveDown")}
                className="rounded-lg border border-white/10 px-2 py-1 text-xs text-neutral-300 transition hover:bg-white/10 disabled:opacity-30"
              >
                ↓
              </button>
              <button
                onClick={() => onRemove(it.ID)}
                aria-label={t("queue.remove")}
                className="rounded-lg border border-white/10 px-2 py-1 text-xs text-red-300 transition hover:bg-red-500/20"
              >
                ✕
              </button>
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
