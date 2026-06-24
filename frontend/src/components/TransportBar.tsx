import type { PlaybackPhase } from "../lib/usePlayback";
import { useT } from "../lib/i18n";

interface Props {
  phase: PlaybackPhase;
  isPaused: boolean;
  canStart: boolean;
  onStart: () => void;
  onToggle: () => void;
  onStop: () => void;
  onSkip: () => void;
  onRestart: () => void;
}

const buttonClass =
  "rounded-full border border-white/10 bg-white/10 px-5 py-2 text-sm font-medium text-neutral-100 transition hover:bg-white/20 disabled:opacity-30";

export default function TransportBar({
  phase,
  isPaused,
  canStart,
  onStart,
  onToggle,
  onStop,
  onSkip,
  onRestart,
}: Props) {
  const t = useT();
  const playing = phase === "playing";

  return (
    <div className="absolute inset-x-0 bottom-0 z-10 flex items-center justify-center gap-3 bg-gradient-to-t from-black/80 to-transparent px-4 py-5">
      <button
        onClick={onStart}
        disabled={!canStart}
        className="rounded-full border border-emerald-400/40 bg-emerald-500/20 px-5 py-2 text-sm font-medium text-emerald-200 transition hover:bg-emerald-500/30 disabled:opacity-30"
      >
        {`▶ ${t("transport.start")}`}
      </button>
      <button onClick={onToggle} disabled={!playing} className={buttonClass}>
        {isPaused ? `▶ ${t("transport.play")}` : `❚❚ ${t("transport.pause")}`}
      </button>
      <button onClick={onRestart} disabled={!playing} className={buttonClass}>
        {`↺ ${t("transport.restart")}`}
      </button>
      <button onClick={onStop} disabled={!playing} className={buttonClass}>
        {`■ ${t("transport.stop")}`}
      </button>
      <button
        onClick={onSkip}
        disabled={phase === "idle"}
        className={buttonClass}
      >
        {`⏭ ${t("transport.skip")}`}
      </button>
    </div>
  );
}
