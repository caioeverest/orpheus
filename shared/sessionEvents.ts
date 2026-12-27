import {
  mapQueueItem,
  QueueStatus,
  type QueueItem,
  type RawQueueItem,
} from "./models";

interface SessionState {
  items: QueueItem[];
}

export const initialSessionState: SessionState = { items: [] };

interface RawItemPayload {
  items?: RawQueueItem[];
  item?: { id: number };
}

export function applyServerEvent(
  state: SessionState,
  name: string,
  data: RawItemPayload,
): SessionState {
  switch (name) {
    case "snapshot":
    case "queue.changed":
      return Array.isArray(data?.items)
        ? { items: data.items.map(mapQueueItem) }
        : state;
    case "now.playing": {
      const playingID = data?.item?.id;
      if (playingID === undefined) return state;
      return {
        items: state.items.map((it) =>
          it.ID === playingID
            ? { ...it, Status: QueueStatus.StatusPlaying }
            : it,
        ),
      };
    }
    case "session.ended":
      return { items: [] };
    default:
      return state;
  }
}

const EVENT_NAMES = [
  "snapshot",
  "queue.changed",
  "now.playing",
  "session.ended",
] as const;

export function subscribeToQueue(
  url: string,
  onItems: (items: QueueItem[]) => void,
  onEnded?: () => void,
) {
  let state = initialSessionState;
  let retryTimer: number | undefined;
  let backoff = 1000;
  let source: EventSource;

  const handle = (event: MessageEvent) => {
    if (event.target !== source) return;
    let next: SessionState;
    try {
      next = applyServerEvent(
        state,
        event.type,
        event.type === "session.ended" ? {} : JSON.parse(event.data),
      );
    } catch {
      return;
    }
    if (state === next) return;
    state = next;
    onItems(state.items);
    if (event.type === "session.ended") {
      stop();
      onEnded?.();
    }
  };

  const stop = () => {
    window.clearTimeout(retryTimer);
    source.onerror = null;
    source.close();
  };
  const connect = () => {
    source = new EventSource(url);
    for (const name of EVENT_NAMES) source.addEventListener(name, handle);
    source.onopen = () => {
      backoff = 1000;
    };
    source.onerror = () => {
      stop();
      retryTimer = window.setTimeout(connect, backoff);
      backoff = Math.min(2 * backoff, 15000);
    };
  };
  connect();
  return stop;
}
