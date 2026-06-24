import { useEffect, useRef } from "react";
import {
  applyServerEvent,
  initialSessionState,
  type SessionState,
} from "./sseReducer";
import type { QueueItem } from "./models";

const EVENT_NAMES = [
  "snapshot",
  "queue.changed",
  "now.playing",
  "session.ended",
];

export interface UpNextPayload {
  itemId: number;
  title: string;
  singerName: string;
  guestId?: number;
  deviceUuid?: string;
}

const MAX_BACKOFF_MS = 15000;

// useGuestEvents keeps the live queue in sync over SSE: it applies the initial
// snapshot then deltas and auto-reconnects with exponential backoff. The last
// known queue stays in the caller's state across a brief disconnect.
export function useGuestEvents(
  eventsURL: string | null,
  onItems: (items: QueueItem[]) => void,
  onUpNext?: (payload: UpNextPayload) => void,
  onEnded?: () => void,
): void {
  const onItemsRef = useRef(onItems);
  onItemsRef.current = onItems;
  const onUpNextRef = useRef(onUpNext);
  onUpNextRef.current = onUpNext;
  const onEndedRef = useRef(onEnded);
  onEndedRef.current = onEnded;

  useEffect(() => {
    if (!eventsURL) return;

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

    const handleUpNext = (ev: MessageEvent) => {
      try {
        const payload = ev.data ? JSON.parse(ev.data) : null;
        if (payload) onUpNextRef.current?.(payload as UpNextPayload);
      } catch {
        // ignore malformed up-next payloads
      }
    };

    const connect = () => {
      source = new EventSource(eventsURL);
      for (const name of EVENT_NAMES) {
        source.addEventListener(name, handle(name));
      }
      source.addEventListener("guest.up-next", handleUpNext);
      source.addEventListener("session.ended", () => onEndedRef.current?.());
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
  }, [eventsURL]);
}
