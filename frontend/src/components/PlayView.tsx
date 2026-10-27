import { useEffect, useState } from "react";
import { IS_DEV, type QueueItem, type Settings } from "../lib/api";
import { usePlayback } from "../lib/usePlayback";
import { useT } from "../lib/i18n";
import PlaylistStrip from "./PlaylistStrip";
import TransportBar from "./TransportBar";
import ScoreScreen from "./ScoreScreen";
import CountdownOverlay from "./CountdownOverlay";
import EndScoreboard from "./EndScoreboard";
import DevScreenNav, {
  devLeaderboard,
  devScoreItem,
  devScoreResult,
  type DevScreen,
} from "./DevScreenNav";
import Button from "./ui/Button";

interface Props {
  items: QueueItem[];
  settings: Settings | null;
  showControls?: boolean;
}

export default function PlayView({
  items,
  settings,
  showControls = true,
}: Props) {
  const t = useT();
  const pb = usePlayback(items, settings);

  // Developer rollout only: jump straight into the play-surface overlays without
  // finishing a real queue. Cmd/Ctrl+Shift+S = score reveal, Cmd/Ctrl+Shift+B =
  // end scoreboard. A small DevScreenNav panel exposes the same controls.
  const [devScreen, setDevScreen] = useState<DevScreen>("none");
  const [devScore, setDevScore] = useState(88);
  useEffect(() => {
    if (!IS_DEV) return;
    const onKey = (e: KeyboardEvent) => {
      if (!((e.metaKey || e.ctrlKey) && e.shiftKey)) return;
      const k = e.key.toLowerCase();
      if (k === "s") {
        e.preventDefault();
        setDevScreen((s) => (s === "score" ? "none" : "score"));
      } else if (k === "b") {
        e.preventDefault();
        setDevScreen((s) => (s === "scoreboard" ? "none" : "scoreboard"));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="relative flex flex-1 flex-col overflow-hidden bg-black">
      <PlaylistStrip current={pb.current} upcoming={pb.upcoming} />

      <div className="relative flex flex-1 items-center justify-center overflow-hidden">
        <div className="aspect-video max-h-full w-full max-w-[min(100%,177.78vh)]">
          <div ref={pb.stageRef} className="h-full w-full" />
        </div>

        {(pb.phase === "idle" || devScreen === "scoreboard") && (
          <EndScoreboard
            entries={
              IS_DEV && devScreen === "scoreboard"
                ? devLeaderboard()
                : undefined
            }
          />
        )}
        {IS_DEV && devScreen === "score" && (
          <ScoreScreen
            item={devScoreItem()}
            result={devScoreResult(devScore)}
            unavailable={false}
          />
        )}
        {pb.phase === "idle" && pb.canStart && (
          <div className="absolute inset-0 flex items-center justify-center bg-black/50">
            <button
              onClick={pb.start}
              className="rounded-full bg-emerald-500 px-10 py-5 text-xl font-semibold text-black shadow-2xl transition hover:bg-emerald-400 active:scale-95"
            >
              {`▶ ${t("play.start")}`}
            </button>
          </div>
        )}
        {pb.playerErrorCode !== null && (
          <div className="absolute inset-0 flex flex-col items-center justify-center gap-4 bg-black/80 text-center">
            <div className="max-w-md px-6">
              <p className="text-lg text-neutral-200">
                {t(errorTitleKey(pb.playerErrorCode))}
              </p>
              <p className="mt-1 text-sm text-neutral-500">
                {t(errorHintKey(pb.playerErrorCode))}
              </p>
            </div>
            <div className="flex gap-3">
              <Button onClick={pb.retry}>{t("play.retry")}</Button>
              <Button variant="primary" onClick={pb.skip}>
                {t("play.skip")}
              </Button>
            </div>
          </div>
        )}
        {pb.inScore && (
          <ScoreScreen
            item={pb.finished}
            result={pb.score}
            unavailable={pb.scoreUnavailable}
          />
        )}
        {pb.inCountdown && (
          <CountdownOverlay next={pb.next} seconds={pb.gapRemaining} />
        )}
      </div>

      {showControls && (
        <TransportBar
          phase={pb.phase}
          isPaused={pb.isPaused}
          canStart={pb.canStart}
          onStart={pb.start}
          onToggle={pb.togglePlay}
          onStop={pb.stop}
          onSkip={pb.skip}
          onRestart={pb.restart}
        />
      )}

      <div ref={pb.preloadRef} className="hidden" />

      {IS_DEV && (
        <DevScreenNav
          screen={devScreen}
          onScreen={setDevScreen}
          score={devScore}
          onScore={setDevScore}
        />
      )}
    </div>
  );
}

function errorTitleKey(code: number): string {
  switch (code) {
    case 101:
    case 150:
      return "error.embedTitle";
    case 100:
      return "error.unavailableTitle";
    case 2:
      return "error.invalidTitle";
    default:
      return "error.genericTitle";
  }
}

function errorHintKey(code: number): string {
  switch (code) {
    case 101:
    case 150:
      return "error.embedHint";
    case 100:
      return "error.unavailableHint";
    case 2:
      return "error.invalidHint";
    case -1:
      return "error.startHint";
    default:
      return "error.genericHint";
  }
}
