// Pure reducer for the session SSE stream. Kept side-effect free so it can be
// unit tested without a DOM/EventSource: feed it the named events and assert
// the resulting queue. The hook in useSessionEvents wires it to EventSource.
import { mapQueueItem, QueueStatus, type QueueItem } from "./models";

export interface SessionState {
  items: QueueItem[];
}

export const initialSessionState: SessionState = { items: [] };

interface RawItemPayload {
  items?: Parameters<typeof mapQueueItem>[0][];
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
      return { items: (data.items ?? []).map(mapQueueItem) };
    case "now.playing": {
      const playingID = data.item?.id;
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
