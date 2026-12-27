import { QueueStatus, type QueueItem } from "../lib/api";
import { usePlaybackMirror } from "../lib/usePlaybackMirror";
import { sendPlaybackCommand } from "../lib/playbackBus";
import { useT } from "../lib/i18n";
import { formatTime } from "../../../shared/format";
import Equalizer from "./Equalizer";

interface Props {
  items: QueueItem[];
}

const buttonClass =
  "rounded-full border border-white/10 bg-white/10 px-5 py-2 text-sm font-medium text-neutral-100 transition hover:bg-white/20 disabled:opacity-30";

export default function PresenterControls({ items }: Props) {
  const t = useT();
  const m = usePlaybackMirror();
  const upcoming = items
    .filter((it) => it.Status === QueueStatus.StatusQueued)
    .sort((a, b) => a.Position - b.Position);

  const playing = m.phase === "playing";
  const status =
    m.phase === "idle"
      ? t("presenter.idle")
      : m.inCountdown
        ? t("presenter.statusNextIn", { seconds: m.gapRemaining })
        : m.inScore
          ? t("score.scoring")
          : m.isPaused
            ? t("presenter.statusPaused")
            : t("presenter.statusPlaying");

  return (
    <main className="flex flex-1 flex-col gap-6 overflow-hidden p-6">
      <div className="rounded-3xl border border-white/10 bg-white/5 p-6">
        <div className="flex items-center gap-2 text-xs tracking-wide text-emerald-300/80 uppercase">
          {playing && <Equalizer />}
          <span>
            {t("presenter.nowPlaying")} · {status}
          </span>
        </div>
        <div className="mt-2 text-2xl font-semibold tracking-tight">
          {m.title || "—"}
        </div>
        <div className="text-sm text-neutral-400">{m.singer}</div>

        {playing && (
          <div className="mt-4">
            <div className="flex justify-between text-xs text-neutral-400 tabular-nums">
              <span>{formatTime(m.elapsed)}</span>
              <span>
                {formatTime(m.duration)} · -
                {formatTime(Math.max(0, m.duration - m.elapsed))}
              </span>
            </div>
            <div className="mt-1 h-2 overflow-hidden rounded-full bg-white/10">
              <div
                className="h-full rounded-full bg-emerald-400 transition-[width] duration-500 ease-linear"
                style={{
                  width: `${m.duration > 0 ? Math.min(100, (m.elapsed / m.duration) * 100) : 0}%`,
                }}
              />
            </div>
          </div>
        )}

        <div className="mt-4 text-sm text-neutral-400">
          {t("presenter.upNextLabel")}{" "}
          {m.nextTitle ? (
            <span className="text-neutral-200">
              {m.nextTitle} — {m.nextSinger}
            </span>
          ) : (
            <span className="text-neutral-500">
              {t("presenter.endOfQueue")}
            </span>
          )}
        </div>

        <div className="mt-6 flex flex-wrap gap-3">
          <button
            onClick={() => sendPlaybackCommand("start")}
            className="rounded-full border border-emerald-400/40 bg-emerald-500/20 px-5 py-2 text-sm font-medium text-emerald-200 transition hover:bg-emerald-500/30"
          >
            {`▶ ${t("transport.start")}`}
          </button>
          <button
            onClick={() => sendPlaybackCommand("toggle")}
            disabled={!playing}
            className={buttonClass}
          >
            {m.isPaused
              ? `▶ ${t("transport.play")}`
              : `❚❚ ${t("transport.pause")}`}
          </button>
          <button
            onClick={() => sendPlaybackCommand("restart")}
            disabled={!playing}
            className={buttonClass}
          >
            {`↺ ${t("transport.restart")}`}
          </button>
          <button
            onClick={() => sendPlaybackCommand("stop")}
            disabled={!playing}
            className={buttonClass}
          >
            {`■ ${t("transport.stop")}`}
          </button>
          <button
            onClick={() => sendPlaybackCommand("skip")}
            disabled={m.phase === "idle"}
            className={buttonClass}
          >
            {`⏭ ${t("transport.skip")}`}
          </button>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto rounded-3xl border border-white/10 bg-white/5 p-4">
        <div className="mb-2 text-xs tracking-wide text-neutral-400 uppercase">
          {t("queue.title")}
        </div>
        <ul className="flex flex-col gap-1.5">
          {upcoming.map((it) => (
            <li
              key={it.ID}
              className="rounded-2xl bg-white/5 px-3 py-2 text-sm text-neutral-200"
            >
              {it.Title}{" "}
              <span className="text-neutral-500">— {it.SingerName}</span>
            </li>
          ))}
          {upcoming.length === 0 && (
            <li className="px-3 py-2 text-sm text-neutral-500">
              {t("presenter.queueEmpty")}
            </li>
          )}
        </ul>
      </div>
    </main>
  );
}
