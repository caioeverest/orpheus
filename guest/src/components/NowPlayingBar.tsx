import type { QueueItem } from "../lib/models";

interface Props {
  nowPlaying: QueueItem | null;
  myPosition: number | null;
}

// NowPlayingBar shows what is on stage and, when the guest has a song waiting,
// their live place in line.
export default function NowPlayingBar({ nowPlaying, myPosition }: Props) {
  return (
    <div className="border-b border-white/10 bg-black/40 px-5 py-3 backdrop-blur-xl">
      <div className="flex items-center gap-3">
        <span className="text-xl">{nowPlaying ? "🎶" : "💤"}</span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">
            {nowPlaying ? nowPlaying.Title : "Nothing playing yet"}
          </p>
          <p className="truncate text-xs text-white/50">
            {nowPlaying
              ? `${nowPlaying.SingerName} on the mic`
              : "Add a song to get things started"}
          </p>
        </div>
        {myPosition !== null && myPosition > 0 && (
          <span className="shrink-0 rounded-full bg-fuchsia-500/20 px-3 py-1 text-xs font-semibold text-fuchsia-200">
            You're #{myPosition}
          </span>
        )}
      </div>
    </div>
  );
}
