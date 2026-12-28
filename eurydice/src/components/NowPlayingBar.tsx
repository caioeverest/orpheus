import type { QueueItem } from "../../../shared/models";
import type { T } from "../lib/i18n";

interface Props {
  nowPlaying: QueueItem | null;
  myPosition: number | null;
  t: T;
}

// NowPlayingBar shows what is on stage and, when the guest has a song waiting,
// their live place in line.
export default function NowPlayingBar({ nowPlaying, myPosition, t }: Props) {
  return (
    <div className="border-b border-white/10 bg-black/40 px-5 py-3 backdrop-blur-xl">
      <div className="flex items-center gap-3">
        <span className="text-xl">{nowPlaying ? "🎶" : "💤"}</span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">
            {nowPlaying ? nowPlaying.Title : t("nowplaying.idle")}
          </p>
          <p className="truncate text-xs text-white/50">
            {nowPlaying
              ? t("nowplaying.onMic", { name: nowPlaying.SingerName })
              : t("nowplaying.idleHint")}
          </p>
        </div>
        {myPosition !== null && myPosition > 0 && (
          <span className="shrink-0 rounded-full bg-fuchsia-500/20 px-3 py-1 text-xs font-semibold text-fuchsia-200">
            {t("common.position", { n: myPosition })}
          </span>
        )}
      </div>
    </div>
  );
}
