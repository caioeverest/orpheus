import { describe, expect, it } from "vitest";
import { QueueStatus, type QueueItem } from "./models";
import {
  isUpNext,
  myPending,
  nowPlaying,
  pendingLine,
  positionInLine,
} from "./position";

function item(p: Partial<QueueItem>): QueueItem {
  return {
    ID: 0,
    SessionID: 1,
    GuestID: null,
    CompanionGuestIDs: [] as number[],
    Position: 0,
    VideoID: "v",
    Title: "t",
    Artist: "a",
    ArtworkURL: "",
    SingerName: "s",
    Status: QueueStatus.StatusQueued,
    Score: null,
    SungAt: null,
    ...p,
  };
}

describe("position helpers", () => {
  const items: QueueItem[] = [
    item({ ID: 1, Position: 0, Status: QueueStatus.StatusPlaying, GuestID: 7 }),
    item({ ID: 2, Position: 2, GuestID: 9 }),
    item({ ID: 3, Position: 1, GuestID: 7 }),
    item({ ID: 4, Position: 3, Status: QueueStatus.StatusDone, GuestID: 7 }),
  ];

  it("finds the playing item", () => {
    expect(nowPlaying(items)?.ID).toBe(1);
  });

  it("orders the pending line by position", () => {
    expect(pendingLine(items).map((i) => i.ID)).toEqual([3, 2]);
  });

  it("filters my pending items only", () => {
    expect(myPending(items, 7).map((i) => i.ID)).toEqual([3]);
    expect(myPending(items, null)).toEqual([]);
  });

  it("computes a 1-based line position", () => {
    expect(positionInLine(items, 3)).toBe(1);
    expect(positionInLine(items, 2)).toBe(2);
    expect(positionInLine(items, 1)).toBe(0);
  });

  it("flags my song only when it heads the line", () => {
    expect(isUpNext(items, 7)?.ID).toBe(3);
    expect(isUpNext(items, 9)).toBeNull();
    expect(isUpNext(items, null)).toBeNull();
    expect(isUpNext([], 7)).toBeNull();
  });

  it("counts a companion song as mine", () => {
    const shared = [
      item({ ID: 1, Position: 0, GuestID: 9, CompanionGuestIDs: [7] }),
      item({ ID: 2, Position: 1, GuestID: 9 }),
    ];
    expect(myPending(shared, 7).map((i) => i.ID)).toEqual([1]);
    expect(myPending(shared, 8)).toEqual([]);
    expect(isUpNext(shared, 7)?.ID).toBe(1);
    expect(isUpNext(shared, 8)).toBeNull();
  });
});
