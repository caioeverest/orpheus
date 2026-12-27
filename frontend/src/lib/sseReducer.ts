import {
  mapQueueItem,
  QueueStatus,
  type QueueItem,
  type RawQueueItem,
} from "./models";

export interface SessionState {
  items: QueueItem[];
}

export const initialSessionState: SessionState = { items: [] };

export interface RawItemPayload {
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
