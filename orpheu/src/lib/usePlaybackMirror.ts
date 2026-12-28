import { useEffect, useState } from "react";
import { onPlaybackState, type PlaybackStateMsg } from "./playbackBus";

const EMPTY: PlaybackStateMsg = {
  currentId: null,
  phase: "idle",
  isPaused: false,
  gapRemaining: 0,
  inScore: false,
  inCountdown: false,
  title: "",
  singer: "",
  nextTitle: "",
  nextSinger: "",
  score: null,
  elapsed: 0,
  duration: 0,
};

export function usePlaybackMirror(): PlaybackStateMsg {
  const [state, setState] = useState<PlaybackStateMsg>(EMPTY);
  useEffect(() => onPlaybackState(setState), []);
  return state;
}
