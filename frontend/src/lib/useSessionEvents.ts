import { useEffect, useRef } from "react";
import { activeCreds, sseURL, type QueueItem } from "./api";
import {
  applyServerEvent,
  initialSessionState,
  type SessionState,
} from "./sseReducer";

const EVENT_NAMES = [
  "snapshot",
  "queue.changed",
  "now.playing",
  "session.ended",
];

const MAX_BACKOFF_MS = 15000;

// useSessionEvents keeps the live queue in sync with the cloud session over
// SSE: it applies the initial snapshot then deltas, auto-reconnects with
// exponential backoff, and resyncs from the snapshot the server resends on
// reconnect. The last known queue stays cached in the caller's state across a
// brief disconnect, so the current song is never interrupted.
export function useSessionEvents(
  sessionID: number | null,
  onItems: (items: QueueItem[]) => void,
): void {
  const onItemsRef = useRef(onItems);
  onItemsRef.current = onItems;

  useEffect(() => {
    if (!sessionID) return;
    const creds = activeCreds();
    const token = creds?.hostToken || creds?.sessionToken;
    if (!token) return;

    let source: EventSource | null = null;
    let closed = false;
    let backoff = 1000;
    let retryTimer: number | null = null;
    let state: SessionState = initialSessionState;

    const handle = (name: string) => (ev: MessageEvent) => {
      let data: unknown = {};
      try {
        data = ev.data ? JSON.parse(ev.data) : {};
      } catch {
        data = {};
      }
      state = applyServerEvent(state, name, data as never);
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
