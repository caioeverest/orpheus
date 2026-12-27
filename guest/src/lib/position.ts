import { QueueStatus, type QueueItem } from "../../../shared/models";

export function nowPlaying(items: QueueItem[]): QueueItem | null {
  return items.find((it) => it.Status === QueueStatus.StatusPlaying) ?? null;
}

export function pendingLine(items: QueueItem[]): QueueItem[] {
  return items
    .filter((it) => it.Status === QueueStatus.StatusQueued)
    .sort((a, b) => a.Position - b.Position);
}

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

// Positions start at 1. Zero means the song is not waiting.
export function positionInLine(items: QueueItem[], itemID: number): number {
  return pendingLine(items).findIndex((it) => it.ID === itemID) + 1;
}

export function isUpNext(
  items: QueueItem[],
  guestID: number | null,
): QueueItem | null {
  const next = pendingLine(items)[0] ?? null;
  if (!next || !singsOn(next, guestID)) return null;
  return next;
}
