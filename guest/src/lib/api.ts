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
      const detail = await res.text().catch(() => "");
      throw new Error(`${method} ${path} failed (${res.status}): ${detail}`);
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

  addSong(deviceUuid: string, input: AddSongInput): Promise<RawQueueItem> {
    return this.request<RawQueueItem>(
      "POST",
      `/sessions/${this.sessionID}/queue`,
      { ...input, deviceUuid },
    );
  }

  subscribePush(
    guestID: number,
    deviceUuid: string,
    sub: {
      endpoint?: string;
      keys?: { p256dh?: string; auth?: string };
    },
  ): Promise<void> {
    return this.request<void>(
      "POST",
      `/sessions/${this.sessionID}/guests/${guestID}/push`,
      {
        deviceUuid,
        endpoint: sub.endpoint,
        keys: { p256dh: sub.keys?.p256dh, auth: sub.keys?.auth },
      },
    );
  }

  removeSong(deviceUuid: string, itemID: number): Promise<void> {
    return this.request<void>(
      "DELETE",
      `/sessions/${this.sessionID}/queue/${itemID}?deviceUuid=${encodeURIComponent(deviceUuid)}`,
    );
  }

  eventsURL(): string {
    return `${BASE}/sessions/${this.sessionID}/events?access_token=${encodeURIComponent(this.token)}`;
  }
}
