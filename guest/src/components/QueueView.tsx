import type { QueueItem } from "../../../shared/models";
import type { T } from "../lib/i18n";
import { nowPlaying, pendingLine, singsOn } from "../lib/position";

interface Props {
  items: QueueItem[];
  guestID: number;
  t: T;
}

export default function QueueView({ items, guestID, t }: Props) {
  const playing = nowPlaying(items);
  const line = pendingLine(items);

  return (
    <div className="px-4 pt-4 pb-28">
      {playing ? (
        <section className="mb-6">
          <h2 className="mb-2 text-[11px] font-semibold tracking-[0.18em] text-fuchsia-300/80 uppercase">
            {t("queue.nowPlaying")}
          </h2>
          <div className="flex items-center gap-3 rounded-2xl border border-fuchsia-400/30 bg-fuchsia-500/10 p-3">
            <span className="grid h-11 w-11 shrink-0 place-items-center rounded-full bg-fuchsia-500/25 text-lg">
              🎤
            </span>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold">{playing.Title}</p>
              <p className="truncate text-xs text-white/55">
                {playing.SingerName}
              </p>
            </div>
            <span className="flex shrink-0 gap-0.5" aria-hidden>
              <i className="h-5 w-1 animate-pulse rounded-full bg-fuchsia-300" />
              <i className="h-5 w-1 animate-pulse rounded-full bg-fuchsia-300/70 [animation-delay:150ms]" />
              <i className="h-5 w-1 animate-pulse rounded-full bg-fuchsia-300/40 [animation-delay:300ms]" />
            </span>
          </div>
        </section>
      ) : null}

      <h2 className="mb-2 text-[11px] font-semibold tracking-[0.18em] text-white/50 uppercase">
        {t("queue.next")}
      </h2>

      {line.length === 0 ? (
        <p className="mt-12 text-center text-sm text-white/40">
          {t("queue.empty")}
        </p>
      ) : (
        <ol className="space-y-2">
          {line.map((it, i) => {
            const mine = singsOn(it, guestID);
            return (
              <li
                key={it.ID}
                className={`flex items-center gap-3 rounded-2xl border p-3 ${
                  mine
                    ? "border-fuchsia-400/30 bg-fuchsia-500/10"
                    : "border-white/10 bg-white/5"
                }`}
              >
                <span
                  className={`grid h-9 w-9 shrink-0 place-items-center rounded-full text-sm font-bold tabular-nums ${
                    mine
                      ? "bg-fuchsia-500/25 text-fuchsia-100"
                      : "bg-white/10 text-white/70"
                  }`}
                >
                  {i + 1}
                </span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-semibold">{it.Title}</p>
                  <p className="truncate text-xs text-white/50">
                    {it.Artist || it.SingerName}
                  </p>
                </div>
                <span
                  className={`max-w-[40%] shrink-0 truncate rounded-full px-2.5 py-1 text-[11px] font-medium ${
                    mine
                      ? "bg-fuchsia-500/25 text-fuchsia-100"
                      : "bg-white/5 text-white/60"
                  }`}
                >
                  {mine ? t("queue.you") : it.SingerName}
                </span>
              </li>
            );
          })}
        </ol>
      )}
    </div>
  );
}
