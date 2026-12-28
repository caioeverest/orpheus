import { Events } from "@wailsio/runtime";

export type PlaybackAction = "toggle" | "start" | "stop" | "skip" | "restart";

export interface PlaybackStateMsg {
  currentId: number | null;
  phase: string;
  isPaused: boolean;
  gapRemaining: number;
  inScore: boolean;
  inCountdown: boolean;
  title: string;
  singer: string;
  nextTitle: string;
  nextSinger: string;
  score: number | null;
  elapsed: number;
  duration: number;
}

const STATE = "playback:state";
const COMMAND = "playback:command";

export function emitPlaybackState(state: PlaybackStateMsg): void {
  void Events.Emit(STATE, state);
}

export function onPlaybackState(
  cb: (state: PlaybackStateMsg) => void,
): () => void {
  return Events.On(STATE, (ev) => cb(ev.data as PlaybackStateMsg));
}

export function sendPlaybackCommand(action: PlaybackAction): void {
  void Events.Emit(COMMAND, { action });
}

export function onPlaybackCommand(
  cb: (action: PlaybackAction) => void,
): () => void {
  return Events.On(COMMAND, (ev) =>
    cb((ev.data as { action: PlaybackAction }).action),
  );
}
