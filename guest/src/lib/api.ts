// Cloud HTTP client for the guest web app. Same-origin as the backend that
// serves the SPA (no CORS): the session token from the URL is the guest's
// credential, sent as the bearer token for REST and as ?access_token= for SSE.
import { mapQueueItem, type QueueItem, type RawQueueItem } from "./models";

export { mapQueueItem };
export type { QueueItem };

export interface Guest {
  id: number;
  name: string;
  deviceUuid: string;
}

export interface SearchResult {
  videoId: string;
  title: string;
  channel: string;
  thumbnailUrl: string;
  durationSecs: number;
  isKaraoke: boolean;
  karaokeScore: number;
  artist?: string;
  album?: string;
  artworkUrl?: string;
}

export interface AddSongInput {
  videoId: string;
  title: string;
  artist: string;
  artworkUrl: string;
  singerName: string;
  companionGuestIds?: number[];
}

export interface LeaderboardEntry {
  SingerName: string;
  Songs: number;
  TotalScore: number;
  AverageScore: number;
}

interface RawLeaderboardEntry {
  singerName: string;
  songs: number;
  totalScore: number;
  averageScore: number;
}

// ApiError carries the HTTP status so callers can branch on 409 (name taken)
// or 404 (not joined yet) without string matching.
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

const BASE = window.location.origin;

export class GuestClient {
  constructor(
    private readonly token: string,
    private sessionID: number,
  ) {}

  get session(): number {
    return this.sessionID;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
  ): Promise<T> {
    const res = await fetch(BASE + path, {
      method,
      headers: {
        Authorization: `Bearer ${this.token}`,
        ...(body ? { "Content-Type": "application/json" } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });
    if (!res.ok) {
      const raw = await res.text().catch(() => "");
      let message = raw;
      try {
        const parsed = JSON.parse(raw) as { error?: string };
        if (parsed?.error) message = parsed.error;
      } catch {
        /* plain-text or empty body */
      }
      throw new ApiError(message || `${method} ${path} failed`, res.status);
    }
    if (res.status === 204) return undefined as T;
    return (await res.json()) as T;
  }

  // resolve maps the URL's session token to a numeric session id so the
  // id-keyed REST endpoints can be called.
  static async resolve(
    token: string,
  ): Promise<{ sessionID: number; locale: string; active: boolean }> {
    const res = await fetch(`${BASE}/api/s/${encodeURIComponent(token)}`);
    if (!res.ok) throw new Error(`session not found (${res.status})`);
    const body = (await res.json()) as {
      sessionId: number;
      locale?: string;
      active?: boolean;
    };
    return {
      sessionID: body.sessionId,
      locale: body.locale ?? "en",
      active: body.active !== false,
    };
  }

  join(deviceUuid: string, name: string): Promise<Guest> {
    return this.request<Guest>("POST", `/sessions/${this.sessionID}/guests`, {
      deviceUuid,
      name,
    });
  }

  async search(query: string): Promise<SearchResult[]> {
    const body = await this.request<{ results: SearchResult[] }>(
      "GET",
      `/search?q=${encodeURIComponent(query)}`,
    );
    return body.results ?? [];
  }

  async listQueue(): Promise<QueueItem[]> {
    const body = await this.request<{ items: RawQueueItem[] }>(
      "GET",
      `/sessions/${this.sessionID}/queue`,
    );
    return (body.items ?? []).map(mapQueueItem);
  }

  // listGuests returns everyone who joined, typed loosely because the endpoint
  // sends a createdAt the guest views never read.
  async listGuests(): Promise<Guest[]> {
    const body = await this.request<{ guests: Guest[] }>(
      "GET",
      `/sessions/${this.sessionID}/guests`,
    );
    return body.guests ?? [];
  }

  addSong(deviceUuid: string, input: AddSongInput): Promise<RawQueueItem> {
    return this.request<RawQueueItem>(
      "POST",
      `/sessions/${this.sessionID}/queue`,
      { ...input, deviceUuid },
    );
  }

  removeSong(deviceUuid: string, itemID: number): Promise<void> {
    return this.request<void>(
      "DELETE",
      `/sessions/${this.sessionID}/queue/${itemID}?deviceUuid=${encodeURIComponent(deviceUuid)}`,
    );
  }

  // resolveGuest restores this device's guest record from the server, so "my
  // songs" survive a cleared tab even when the local entry is gone.
  async resolveGuest(deviceUuid: string): Promise<Guest | null> {
    try {
      return await this.request<Guest>(
        "GET",
        `/sessions/${this.sessionID}/guests/me?deviceUuid=${encodeURIComponent(deviceUuid)}`,
      );
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null;
      throw err;
    }
  }

  async leaderboard(): Promise<LeaderboardEntry[]> {
    const body = await this.request<{ entries: RawLeaderboardEntry[] }>(
      "GET",
      `/sessions/${this.sessionID}/leaderboard`,
    );
    return (body.entries ?? []).map((e) => ({
      SingerName: e.singerName,
      Songs: e.songs,
      TotalScore: e.totalScore,
      AverageScore: e.averageScore,
    }));
  }

  eventsURL(): string {
    return `${BASE}/sessions/${this.sessionID}/events?access_token=${encodeURIComponent(this.token)}`;
  }
}
