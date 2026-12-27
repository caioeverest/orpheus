import { useEffect, useRef } from "react";
import { accessToken, sseURL, type QueueItem } from "./api";
import {
  applyServerEvent,
  initialSessionState,
  type RawItemPayload,
} from "./sseReducer";

const EVENT_NAMES = [
  "snapshot",
  "queue.changed",
  "now.playing",
  "session.ended",
];

const MAX_BACKOFF_MS = 15000;

// Keep the current song playing until the next snapshot arrives.
export function useSessionEvents(
  sessionID: number | null,
  onItems: (items: QueueItem[]) => void,
): void {
  const onItemsRef = useRef(onItems);
  onItemsRef.current = onItems;

  useEffect(() => {
    if (!sessionID) return;
    const token = accessToken();
    if (!token) return;

    let source: EventSource | null = null;
    let closed = false;
    let backoff = 1000;
    let retryTimer: number | null = null;
    let state = initialSessionState;

    const handle = (name: string) => (ev: MessageEvent) => {
      try {
        const data: RawItemPayload = JSON.parse(ev.data);
        state = applyServerEvent(state, name, data);
      } catch {
        return;
      }
      onItemsRef.current(state.items);
    };

    const connect = () => {
      source = new EventSource(sseURL(sessionID, token));
      for (const name of EVENT_NAMES) {
        source.addEventListener(name, handle(name));
      }
      source.onopen = () => {
        backoff = 1000;
      };
      source.onerror = () => {
        source?.close();
        source = null;
        if (closed) return;
        retryTimer = window.setTimeout(connect, backoff);
        backoff = Math.min(backoff * 2, MAX_BACKOFF_MS);
      };
    };
    connect();

    return () => {
      closed = true;
      if (retryTimer !== null) window.clearTimeout(retryTimer);
      source?.close();
    };
  }, [sessionID]);
}
