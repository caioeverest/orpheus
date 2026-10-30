// Pure shared models and mappers for the cloud API. Copied verbatim from the
// desktop app (frontend/src/lib/models.ts) to keep the guest bundle independent
// and lean — it must not import the heavy desktop app.

export enum QueueStatus {
  StatusQueued = "queued",
  StatusPlaying = "playing",
  StatusDone = "done",
  StatusSkipped = "skipped",
}

export interface QueueItem {
  ID: number;
  SessionID: number;
  GuestID: number | null;
  CompanionGuestIDs: number[];
  Position: number;
  VideoID: string;
  Title: string;
  Artist: string;
  ArtworkURL: string;
  SingerName: string;
  Status: QueueStatus;
  Score: number | null;
  SungAt: string | null;
}

export interface RawQueueItem {
  id: number;
  sessionId: number;
  guestId?: number | null;
  companionGuestIds?: number[] | null;
  position: number;
  videoId: string;
  title: string;
  artist: string;
  artworkUrl: string;
  singerName: string;
  status: string;
  score?: number | null;
}

export function mapQueueItem(raw: RawQueueItem): QueueItem {
  return {
    ID: raw.id,
    SessionID: raw.sessionId,
    GuestID: raw.guestId ?? null,
    CompanionGuestIDs: raw.companionGuestIds ?? [],
    Position: raw.position,
    VideoID: raw.videoId,
    Title: raw.title,
    Artist: raw.artist,
    ArtworkURL: raw.artworkUrl,
    SingerName: raw.singerName,
    Status: raw.status as QueueStatus,
    Score: raw.score ?? null,
    SungAt: null,
  };
}
