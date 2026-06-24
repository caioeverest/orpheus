import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { RefObject } from "react";
import { App, QueueStatus, type QueueItem, type Settings } from "./api";
import { KaraokePlayer } from "./youtube";
import { emitPlaybackState, onPlaybackCommand } from "./playbackBus";
import { useMic } from "./useMic";
import { HeuristicScorer, type ScoreResult } from "./scoring";
import { getScoringPrefs } from "./scoringPrefs";
import { OstPlayer } from "./ost";

export type PlaybackPhase = "idle" | "playing" | "gap";

export interface Playback {
  phase: PlaybackPhase;
  isPaused: boolean;
  gapRemaining: number;
  inScore: boolean;
  inCountdown: boolean;
  score: ScoreResult | null;
  scoreUnavailable: boolean;
  playerErrorCode: number | null;
  current: QueueItem | null;
  next: QueueItem | null;
  finished: QueueItem | null;
  upcoming: QueueItem[];
  stageRef: RefObject<HTMLDivElement>;
  preloadRef: RefObject<HTMLDivElement>;
  canStart: boolean;
  togglePlay: () => void;
  start: () => void;
  stop: () => void;
  skip: () => void;
  restart: () => void;
  retry: () => void;
}

function nextQueued(items: QueueItem[]): QueueItem | undefined {
  return items
    .filter((it) => it.Status === QueueStatus.StatusQueued)
    .sort((a, b) => a.Position - b.Position)[0];
}

export function usePlayback(
  items: QueueItem[],
  settings: Settings | null,
): Playback {
  const [phase, setPhase] = useState<PlaybackPhase>("idle");
  const [currentId, setCurrentId] = useState<number | null>(null);
  const [finishedId, setFinishedId] = useState<number | null>(null);
  const [isPaused, setIsPaused] = useState(false);
  const [gapRemaining, setGapRemaining] = useState(0);
  const [score, setScore] = useState<ScoreResult | null>(null);
  const [scoreUnavailable, setScoreUnavailable] = useState(false);
  const [playerErrorCode, setPlayerErrorCode] = useState<number | null>(null);
  const [elapsed, setElapsed] = useState(0);
  const [duration, setDuration] = useState(0);

  const mic = useMic();
  const micStart = mic.start;
  const micStop = mic.stop;
  const ost = useMemo(() => new OstPlayer(), []);

  const stageRef = useRef<HTMLDivElement>(null);
  const preloadRef = useRef<HTMLDivElement>(null);
  const playerRef = useRef<KaraokePlayer | null>(null);
  const preloadPlayers = useRef<Map<string, KaraokePlayer>>(new Map());
  const gapTimer = useRef<number | null>(null);
  const endedRef = useRef<() => void>(() => {});

  const itemsRef = useRef(items);
  itemsRef.current = items;

  const gapSeconds = settings?.GapSeconds ?? 20;
  const countdownSeconds = settings?.CountdownSeconds ?? 10;
  const preloadCount = settings?.PreloadCount ?? 3;
  const endTrim = settings?.EndTrimSeconds ?? 0;

  const upcoming = useMemo(
    () =>
      items
        .filter((it) => it.Status === QueueStatus.StatusQueued)
        .sort((a, b) => a.Position - b.Position),
    [items],
  );
  const current = items.find((it) => it.ID === currentId) ?? null;
  const finished = items.find((it) => it.ID === finishedId) ?? null;
  const next = upcoming[0] ?? null;

  const clearGap = useCallback(() => {
    if (gapTimer.current !== null) {
      window.clearInterval(gapTimer.current);
      gapTimer.current = null;
    }
  }, []);

  const startItem = useCallback(
    (item: QueueItem, markPlaying = true) => {
      clearGap();
      ost.stop();
      setFinishedId(null);
      setCurrentId(item.ID);
      setPhase("playing");
      setIsPaused(false);
      setScore(null);
      setScoreUnavailable(false);
      setPlayerErrorCode(null);
      setElapsed(0);
      setDuration(0);
      playerRef.current?.load(item.VideoID);
      playerRef.current?.play();
      void micStart().then((ok) => {
        if (!ok) setScoreUnavailable(true);
      });
      if (markPlaying)
        void App.SetQueueStatus(item.ID, QueueStatus.StatusPlaying);
    },
    [clearGap, micStart, ost],
  );

  const advance = useCallback(() => {
    clearGap();
    ost.stop();
    const upNext = nextQueued(itemsRef.current);
    if (!upNext) {
      setPhase("idle");
      setCurrentId(null);
      return;
    }
    startItem(upNext);
  }, [clearGap, startItem, ost]);

  const beginGap = useCallback(() => {
    clearGap();
    setPhase("gap");
    setGapRemaining(gapSeconds);
    void ost.playRandom(gapSeconds);
    const endAt = Date.now() + gapSeconds * 1000;
    gapTimer.current = window.setInterval(() => {
      const remaining = Math.max(0, Math.ceil((endAt - Date.now()) / 1000));
      setGapRemaining(remaining);
      if (remaining <= 0) {
        clearGap();
        advance();
      }
    }, 250);
  }, [advance, clearGap, gapSeconds, ost]);

  const handleEnded = useCallback(() => {
    const id = currentId;
    const samples = micStop();
    if (id !== null) {
      setFinishedId(id);
      if (samples.length > 0) {
        const result = new HeuristicScorer(getScoringPrefs()).score(samples);
        setScore(result);
        // Recording the score marks the item done on the cloud.
        void App.SetScore(id, result.overall);
      } else {
        setScoreUnavailable(true);
        void App.SetQueueStatus(id, QueueStatus.StatusDone);
      }
    }
    beginGap();
  }, [currentId, beginGap, micStop]);
  endedRef.current = handleEnded;

  // End a song early to skip the trailing dead space common in karaoke videos:
  // once only a few seconds remain, treat it as ended and pause the player.
  useEffect(() => {
    if (phase !== "playing" || endTrim <= 0 || duration <= endTrim + 5) return;
    if (elapsed > 1 && duration - elapsed <= endTrim) {
      playerRef.current?.pause();
      endedRef.current();
    }
  }, [phase, elapsed, duration, endTrim]);

  useEffect(() => {
    const host = stageRef.current;
    if (!host) return;
    const el = document.createElement("div");
    el.className = "h-full w-full";
    host.appendChild(el);

    const player = new KaraokePlayer(
      el,
      {
        onEnded: () => endedRef.current(),
        onError: (code) => setPlayerErrorCode(code),
        onTime: (cur, dur) => {
          setElapsed(cur);
          setDuration(dur);
        },
      },
      { fill: true },
    );
    playerRef.current = player;

    const preloads = preloadPlayers.current;
    return () => {
      clearGap();
      player.destroy();
      playerRef.current = null;
      host.replaceChildren();
      preloads.forEach((p) => p.destroy());
      preloads.clear();
      micStop();
      ost.stop();
    };
    // Player is created once for the lifetime of the play view.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Auto-start the next song whenever the player is idle and the queue has one.
  // The embed page starts muted and unmutes once playback begins (see
  // internal/embed/page.go), so muted autoplay is allowed; the Start button is
  // the manual fallback if the webview blocks even muted autoplay.
  useEffect(() => {
    if (phase !== "idle" || currentId !== null) return;
    const playing = items.find((it) => it.Status === QueueStatus.StatusPlaying);
    const first = playing ?? upcoming[0] ?? null;
    if (first) startItem(first, !playing);
  }, [phase, currentId, items, upcoming, startItem]);

  const canStart =
    phase === "idle"
      ? items.some(
          (it) =>
            it.Status === QueueStatus.StatusQueued ||
            it.Status === QueueStatus.StatusPlaying,
        )
      : currentId !== null;

  useEffect(() => {
    const container = preloadRef.current;
    if (!container) return;
    const wanted = upcoming.slice(0, preloadCount).map((it) => it.VideoID);
    const map = preloadPlayers.current;

    for (const [videoId, player] of map) {
      if (!wanted.includes(videoId)) {
        player.destroy();
        map.delete(videoId);
      }
    }
    for (const videoId of wanted) {
      if (map.has(videoId)) continue;
      const el = document.createElement("div");
      container.appendChild(el);
      const player = new KaraokePlayer(el, {}, { mute: true });
      player.cue(videoId);
      map.set(videoId, player);
    }
  }, [upcoming, preloadCount]);

  const togglePlay = useCallback(() => {
    if (isPaused) {
      playerRef.current?.play();
      setIsPaused(false);
    } else {
      playerRef.current?.pause();
      setIsPaused(true);
    }
  }, [isPaused]);

  // Force-start playback from a user gesture. Covers the case where the webview
  // blocks audible autoplay, so auto-start loaded a song but never actually
  // played it: a real click here kicks it off. Also starts the next queued song
  // when idle, or ends the gap early.
  const start = useCallback(() => {
    if (phase === "gap") {
      clearGap();
      advance();
      return;
    }
    if (currentId !== null) {
      playerRef.current?.play();
      setIsPaused(false);
      void micStart().then((ok) => {
        if (!ok) setScoreUnavailable(true);
      });
      return;
    }
    const playing = itemsRef.current.find(
      (it) => it.Status === QueueStatus.StatusPlaying,
    );
    const first = playing ?? nextQueued(itemsRef.current) ?? null;
    if (first) startItem(first, !playing);
  }, [phase, currentId, advance, clearGap, startItem, micStart]);

  const stop = useCallback(() => {
    playerRef.current?.stop();
    setIsPaused(true);
  }, []);

  const restart = useCallback(() => {
    playerRef.current?.seekTo(0);
    playerRef.current?.play();
    setIsPaused(false);
    micStop();
    setScore(null);
    setScoreUnavailable(false);
    void micStart().then((ok) => {
      if (!ok) setScoreUnavailable(true);
    });
  }, [micStart, micStop]);

  const retry = useCallback(() => {
    setPlayerErrorCode(null);
    const item = itemsRef.current.find((it) => it.ID === currentId);
    if (item) {
      playerRef.current?.load(item.VideoID);
      playerRef.current?.play();
    }
  }, [currentId]);

  const skip = useCallback(() => {
    if (phase === "gap") {
      advance();
      return;
    }
    if (currentId !== null) {
      micStop();
      void App.SetQueueStatus(currentId, QueueStatus.StatusSkipped);
    }
    advance();
  }, [advance, currentId, phase, micStop]);

  const inCountdown = phase === "gap" && gapRemaining <= countdownSeconds;
  const inScore = phase === "gap" && !inCountdown;

  const controlsRef = useRef({ togglePlay, start, stop, skip, restart });
  controlsRef.current = { togglePlay, start, stop, skip, restart };

  useEffect(
    () =>
      onPlaybackCommand((action) => {
        const c = controlsRef.current;
        if (action === "toggle") c.togglePlay();
        else if (action === "start") c.start();
        else if (action === "stop") c.stop();
        else if (action === "skip") c.skip();
        else if (action === "restart") c.restart();
      }),
    [],
  );

  const finishedScore = finished?.Score ?? null;
  useEffect(() => {
    emitPlaybackState({
      currentId,
      phase,
      isPaused,
      gapRemaining,
      inScore,
      inCountdown,
      title: current?.Title ?? "",
      singer: current?.SingerName ?? "",
      nextTitle: next?.Title ?? "",
      nextSinger: next?.SingerName ?? "",
      score: finishedScore,
      elapsed,
      duration,
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [
    currentId,
    phase,
    isPaused,
    gapRemaining,
    inScore,
    inCountdown,
    finishedId,
    finishedScore,
    elapsed,
    duration,
  ]);

  return {
    phase,
    isPaused,
    gapRemaining,
    inScore,
    inCountdown,
    score,
    scoreUnavailable,
    playerErrorCode,
    current,
    next,
    finished,
    upcoming,
    stageRef,
    preloadRef,
    canStart,
    togglePlay,
    start,
    stop,
    skip,
    restart,
    retry,
  };
}
