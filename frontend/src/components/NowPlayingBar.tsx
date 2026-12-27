import { useEffect, useState } from "react";
import { onPlaybackState, type PlaybackStateMsg } from "../lib/playbackBus";
import { useT } from "../lib/i18n";
import { formatTime } from "../../../shared/format";
import Equalizer from "./Equalizer";

// Shows the currently-playing song's progress in the management view, driven by
// the playback event bus (the playing authority may be another window).
export default function NowPlayingBar() {
  const t = useT();
  const [st, setSt] = useState<PlaybackStateMsg | null>(null);

  useEffect(() => onPlaybackState(setSt), []);

  if (!st || st.phase !== "playing" || st.currentId === null) return null;

  const pct =
    st.duration > 0 ? Math.min(100, (st.elapsed / st.duration) * 100) : 0;
  const remaining = Math.max(0, st.duration - st.elapsed);

  return (
    <div className="border-b border-white/10 bg-white/5 px-6 py-3">
      <div className="flex items-center justify-between gap-3">
        <span className="flex min-w-0 items-center gap-2 text-sm">
          <Equalizer />
          <span className="text-[10px] tracking-widest text-emerald-400 uppercase">
            {t("presenter.nowPlaying")}
          </span>
          <span className="truncate text-neutral-200">
            {st.title}
            {st.singer && (
              <span className="text-neutral-400"> — {st.singer}</span>
            )}
          </span>
        </span>
        <span className="shrink-0 text-xs text-neutral-400 tabular-nums">
          {formatTime(st.elapsed)} / {formatTime(st.duration)} · {"-"}
          {formatTime(remaining)}
        </span>
      </div>
      <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full bg-emerald-400 transition-[width] duration-500 ease-linear"
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}
