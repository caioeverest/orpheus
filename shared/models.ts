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
  };
}

export interface Guest {
  id: number;
  name: string;
}

export interface SearchResult {
  videoId: string;
  title: string;
  channel: string;
  thumbnailUrl: string;
  durationSecs: number;
  isKaraoke: boolean;
  artist?: string;
  artworkUrl?: string;
}

export interface AddSongInput {
  videoId: string;
  title: string;
  artist: string;
  artworkUrl: string;
  singerName: string;
  guestId?: number;
  companionGuestIds?: number[];
}

export interface LeaderboardEntry {
  SingerName: string;
  Songs: number;
  TotalScore: number;
  AverageScore: number;
}

export interface RawLeaderboardEntry {
  singerName: string;
  songs: number;
  totalScore: number;
  averageScore: number;
}

export function mapLeaderboardEntry(e: RawLeaderboardEntry): LeaderboardEntry {
  return {
    SingerName: e.singerName,
    Songs: e.songs,
    TotalScore: e.totalScore,
    AverageScore: e.averageScore,
  };
}

export const MAX_SINGERS = 5;
export function songDetails(result: SearchResult) {
  return {
    videoId: result.videoId,
    title: result.title,
    artist: result.artist || result.channel,
    artworkUrl: result.artworkUrl || result.thumbnailUrl,
  };
}
