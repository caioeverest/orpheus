import { describe, expect, it } from "vitest";
import { QueueStatus } from "./models";
import { applyServerEvent, initialSessionState } from "./sseReducer";

function rawItem(id: number, status = "queued", position = id) {
  return {
    id,
    sessionId: 1,
    position,
    videoId: `vid${id}`,
    title: `Song ${id}`,
    artist: "Artist",
    artworkUrl: "",
    singerName: "Singer",
    status,
  };
}

describe("applyServerEvent", () => {
  it("loads the queue from a snapshot", () => {
    const state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1), rawItem(2)],
    });
    expect(state.items.map((i) => i.ID)).toEqual([1, 2]);
    expect(state.items[0].VideoID).toBe("vid1");
  });

  it("replaces the queue on a delta", () => {
    let state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1), rawItem(2)],
    });
    state = applyServerEvent(state, "queue.changed", {
      items: [rawItem(2), rawItem(3)],
    });
    expect(state.items.map((i) => i.ID)).toEqual([2, 3]);
  });

  it("marks the now-playing item without dropping the rest", () => {
    let state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1), rawItem(2)],
    });
    state = applyServerEvent(state, "now.playing", { item: { id: 2 } });
    expect(state.items.find((i) => i.ID === 2)?.Status).toBe(
      QueueStatus.StatusPlaying,
    );
    expect(state.items.find((i) => i.ID === 1)?.Status).toBe(
      QueueStatus.StatusQueued,
    );
  });

  it("resyncs from the snapshot the server resends on reconnect", () => {
    let state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1)],
    });
    state = applyServerEvent(state, "queue.changed", {
      items: [rawItem(1), rawItem(2), rawItem(3)],
    });
    // Reconnect: a fresh snapshot is authoritative and replaces local state.
    state = applyServerEvent(state, "snapshot", {
      items: [rawItem(5, "playing"), rawItem(6)],
    });
    expect(state.items.map((i) => i.ID)).toEqual([5, 6]);
    expect(state.items[0].Status).toBe(QueueStatus.StatusPlaying);
  });

  it("clears the queue when the session ends", () => {
    let state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1)],
    });
    state = applyServerEvent(state, "session.ended", {});
    expect(state.items).toEqual([]);
  });

  it("keeps the queue when an update has no item list", () => {
    const state = applyServerEvent(initialSessionState, "snapshot", {
      items: [rawItem(1)],
    });
    expect(applyServerEvent(state, "queue.changed", {})).toBe(state);
  });

  it("ignores unknown events", () => {
    const state = applyServerEvent(initialSessionState, "mystery", {});
    expect(state).toBe(initialSessionState);
  });
});
