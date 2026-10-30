// Pure queue-position helpers for the guest views. Kept side-effect free so the
// "my songs" filter and the "#N in line" computation are unit testable.
import { QueueStatus, type QueueItem } from "./models";

export function nowPlaying(items: QueueItem[]): QueueItem | null {
  return items.find((it) => it.Status === QueueStatus.StatusPlaying) ?? null;
}

// pendingLine is the queued tail in play order — the line singers wait in.
export function pendingLine(items: QueueItem[]): QueueItem[] {
  return items
    .filter((it) => it.Status === QueueStatus.StatusQueued)
    .sort((a, b) => a.Position - b.Position);
}

// singsOn is whether the guest is one of a song's singers, as the lead or a
// companion.
export function singsOn(item: QueueItem, guestID: number | null): boolean {
  if (guestID === null) return false;
  return item.GuestID === guestID || item.CompanionGuestIDs.includes(guestID);
}

export function myPending(
  items: QueueItem[],
  guestID: number | null,
): QueueItem[] {
  if (guestID === null) return [];
  return pendingLine(items).filter((it) => singsOn(it, guestID));
}

// positionInLine is the 1-based rank of an item within the pending line, or 0
// when it is not waiting (already playing, done, skipped, or unknown).
export function positionInLine(items: QueueItem[], itemID: number): number {
  return pendingLine(items).findIndex((it) => it.ID === itemID) + 1;
}

// isUpNext is the guest's own song when it heads the line — the item they need
// to get ready for. Null when the line is empty or the head belongs to someone
// else.
export function isUpNext(
  items: QueueItem[],
  guestID: number | null,
): QueueItem | null {
  const next = pendingLine(items)[0] ?? null;
  if (!next || !singsOn(next, guestID)) return null;
  return next;
}
