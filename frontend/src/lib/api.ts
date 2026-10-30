// Cloud HTTP client for the desktop thin player. The desktop no longer embeds
// the Go backend: the queue, search, sessions, scoring, and leaderboard all
// live in the cloud and are reached over HTTP/SSE here. Only host-local
// concerns (embed origin, window chrome, app icon, shared session creds) still
// go through the Wails-bound service.
import { App as WailsApp } from "../../bindings/github.com/caioeverest/orpheus/internal/app";
import { HostSession } from "../../bindings/github.com/caioeverest/orpheus/internal/app/models";
import { getStoredSettings, storeSettings } from "./settings";
import {
  mapQueueItem,
  QueueStatus,
  type QueueItem,
  type RawQueueItem,
} from "./models";

export { mapQueueItem, QueueStatus };
export type { QueueItem, RawQueueItem };

// The production cloud address is baked into the binary so a distributed desktop
// app reaches the backend with zero configuration — a non-technical user never
// sets anything. Release builds ALWAYS use the baked address (env var only as a
// fallback if it is left blank). In a dev build you can pick between this baked
// production backend and a local server from Settings → Status; the choice
// persists in localStorage. To permanently repoint a release, edit the constant.
const BAKED_API_URL = "https://orpheus.everest.codes";
const LOCAL_API_URL = "http://localhost:8080";
const DEV_BACKEND_KEY = "orpheus.devBackend";

export const IS_DEV: boolean = import.meta.env.DEV;

export type DevBackend = "prod" | "local";

// Dev-only backend selection (defaults to local for the usual dev loop).
export function devBackend(): DevBackend {
  if (!IS_DEV) return "prod";
  try {
    return localStorage.getItem(DEV_BACKEND_KEY) === "prod" ? "prod" : "local";
  } catch {
    return "local";
  }
}

export function setDevBackend(choice: DevBackend): void {
  try {
    localStorage.setItem(DEV_BACKEND_KEY, choice);
  } catch {
    /* storage unavailable */
  }
  window.location.reload();
}

function resolveBaseURL(): string {
  if (IS_DEV) {
    return devBackend() === "prod" ? BAKED_API_URL : LOCAL_API_URL;
  }
  return BAKED_API_URL || import.meta.env.VITE_ORPHEUS_API_URL || "";
}

export const API_BASE_URL: string = resolveBaseURL().replace(/\/$/, "");

// ---- shared models (mirror the backend camelCase JSON) ----

export interface Session {
  ID: number;
  StartedAt: string;
  EndedAt: string | null;
  Active: boolean;
}

export interface SessionSummary {
  ID: number;
  StartedAt: string;
  EndedAt: string | null;
  Active: boolean;
  Songs: number;
  Done: number;
  Guests: number;
  Owner: string;
}

// ---- login identity ----

export interface AuthUser {
  ID: number;
  Username: string;
  Role: "user" | "admin";
  MustChangePassword: boolean;
}

interface Auth {
  token: string;
  user: AuthUser;
}

// The login token is persisted so a desktop restart keeps the user signed in.
const AUTH_STORE = "orpheus.auth";

function loadAuth(): Auth | null {
  try {
    const raw = localStorage.getItem(AUTH_STORE);
    return raw ? (JSON.parse(raw) as Auth) : null;
  } catch {
    return null;
  }
}

let auth: Auth | null = loadAuth();

export function getAuth(): Auth | null {
  return auth;
}

export function setAuth(next: Auth | null): void {
  auth = next;
  try {
    if (next) localStorage.setItem(AUTH_STORE, JSON.stringify(next));
    else localStorage.removeItem(AUTH_STORE);
  } catch {
    /* storage unavailable */
  }
}

export function clearAuth(): void {
  setAuth(null);
}

interface RawUser {
  id: number;
  username: string;
  role: "user" | "admin";
  mustChangePassword: boolean;
}

function mapUser(raw: RawUser): AuthUser {
  return {
    ID: raw.id,
    Username: raw.username,
    Role: raw.role,
    MustChangePassword: raw.mustChangePassword,
  };
}

// ApiError carries the HTTP status so callers can react to 401/403.
export class ApiError extends Error {
  readonly status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export interface VideoCandidate {
  VideoID: string;
  Title: string;
  Channel: string;
  ThumbnailURL: string;
  Duration: number;
  IsKaraoke: boolean;
  KaraokeScore: number;
}

export interface TrackMetadata {
  Title: string;
  Artist: string;
  Album: string;
  ArtworkURL: string;
}

export interface SearchResult {
  Candidate: VideoCandidate;
  Metadata: TrackMetadata;
}

export interface LeaderboardEntry {
  SingerName: string;
  Songs: number;
  TotalScore: number;
  AverageScore: number;
}

export interface Guest {
  ID: number;
  Name: string;
  DeviceUUID: string;
  CreatedAt: string;
}

interface RawGuest {
  id: number;
  name: string;
  deviceUuid: string;
  createdAt: string;
}

export function mapGuest(raw: RawGuest): Guest {
  return {
    ID: raw.id,
    Name: raw.name,
    DeviceUUID: raw.deviceUuid,
    CreatedAt: raw.createdAt,
  };
}

export class AddInput {
  VideoID = "";
  Title = "";
  Artist = "";
  ArtworkURL = "";
  SingerName = "";
  // Set when the host attributes the song to a guest already in the session.
  GuestID: number | null = null;
  // The other guests sharing the song; empty for a solo performance.
  CompanionGuestIDs: number[] = [];
  constructor(source: Partial<AddInput> = {}) {
    Object.assign(this, source);
  }
}

export interface Settings {
  GapSeconds: number;
  CountdownSeconds: number;
  PreloadCount: number;
  EndTrimSeconds: number;
  DisplayMode: string;
  IconChoice: string;
  Locale: string;
}

// Settings is exported as a value too so existing callers can `new Settings(..)`.
export const Settings = class {
  constructor(source: Partial<Settings> = {}) {
    Object.assign(this, getStoredSettings(), source);
  }
} as unknown as { new (source?: Partial<Settings>): Settings };

// ---- raw backend payloads ----

interface RawSearchResult {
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

function mapSearchResult(raw: RawSearchResult): SearchResult {
  return {
    Candidate: {
      VideoID: raw.videoId,
      Title: raw.title,
      Channel: raw.channel,
      ThumbnailURL: raw.thumbnailUrl,
      Duration: raw.durationSecs * 1e9,
      IsKaraoke: raw.isKaraoke,
      KaraokeScore: raw.karaokeScore,
    },
    Metadata: {
      Title: raw.title,
      Artist: raw.artist ?? "",
      Album: raw.album ?? "",
      ArtworkURL: raw.artworkUrl ?? "",
    },
  };
}

// ---- active session credentials (shared across windows via the Go host) ----

let creds: HostSession | null = null;

// The host session is persisted so a desktop restart keeps the open session for
// this device (the localStorage entry is the device's identity) instead of
// spinning up a new one.
const HOST_SESSION_STORE = "orpheus.hostSession";

function storeHost(h: HostSession): void {
  try {
    localStorage.setItem(HOST_SESSION_STORE, JSON.stringify(h));
  } catch {
    /* storage unavailable — fall back to in-memory only */
  }
}

function loadHost(): HostSession | null {
  try {
    const raw = localStorage.getItem(HOST_SESSION_STORE);
    return raw ? new HostSession(JSON.parse(raw)) : null;
  } catch {
    return null;
  }
}

export function activeCreds(): HostSession | null {
  return creds;
}

// accessToken is the credential session-scoped REST and SSE calls present: the
// session's own host token when this device holds one, otherwise the login
// token, which the backend also accepts for the session's owner (or an admin).
export function accessToken(): string {
  return creds?.hostToken || creds?.sessionToken || auth?.token || "";
}

// setCreds persists by default — the stored entry is the device's identity.
// A session opened from the lobby is run-only instead, so the device keeps
// hosting (and remembering) the session it created.
function setCreds(next: HostSession | null, persist = true) {
  creds = next;
  if (!persist) return;
  if (next) storeHost(next);
  else {
    try {
      localStorage.removeItem(HOST_SESSION_STORE);
    } catch {
      /* ignore */
    }
  }
}

export function sseURL(sessionID: number, token: string): string {
  return `${API_BASE_URL}/sessions/${sessionID}/events?access_token=${encodeURIComponent(token)}`;
}

// ---- fetch helpers ----

// `auth: true` sends the login token; `bearer` overrides both for a one-off
// host-token call. Without either, the active session's own credential is used.
async function request<T>(
  path: string,
  init: RequestInit & { auth?: boolean; bearer?: string } = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  const bearer = init.bearer ?? (init.auth ? auth?.token : accessToken());
  if (bearer) headers.set("Authorization", `Bearer ${bearer}`);
  if (init.body) headers.set("Content-Type", "application/json");

  const res = await fetch(`${API_BASE_URL}${path}`, { ...init, headers });
  if (!res.ok) {
    if (res.status === 401 && init.auth) clearAuth();
    throw new ApiError(
      `${init.method ?? "GET"} ${path} failed: ${res.status}`,
      res.status,
    );
  }
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

function requireSession(): HostSession {
  if (!creds || creds.sessionId <= 0) {
    throw new Error("no active cloud session");
  }
  return creds;
}

async function getSession(id: number): Promise<Session> {
  return mapSession(await request<RawSession>(`/sessions/${id}`));
}

// ---- App facade: cloud (fetch) + native (Wails) under one surface ----

export interface BackendHealth {
  status: string;
  db: string;
  mode: string;
  version: string;
}

export const App = {
  // native passthroughs
  EmbedBaseURL: () => WailsApp.EmbedBaseURL(),
  OSTTracks: () => WailsApp.OSTTracks(),
  Version: () => WailsApp.Version(),
  ApplyDisplayMode: (mode: string) => WailsApp.ApplyDisplayMode(mode),

  // backend status probe for the Settings → Status view
  Health: async (): Promise<BackendHealth> => {
    const res = await fetch(`${API_BASE_URL}/healthz`);
    if (!res.ok) throw new Error(`healthz ${res.status}`);
    return (await res.json()) as BackendHealth;
  },

  // settings live in localStorage; only the icon swap is native
  GetSettings: async (): Promise<Settings> => getStoredSettings(),
  SaveSettings: async (next: Settings): Promise<Settings> => {
    const saved = storeSettings(next);
    await WailsApp.ApplyIcon(saved.IconChoice);
    return saved;
  },
  SetAppIcon: async (choice: string): Promise<Settings> => {
    const saved = storeSettings({ ...getStoredSettings(), IconChoice: choice });
    await WailsApp.ApplyIcon(choice);
    return saved;
  },
  ApplyStoredIcon: async (): Promise<void> => {
    await WailsApp.ApplyIcon(getStoredSettings().IconChoice);
  },

  // cloud session lifecycle
  // AdoptSession reuses an existing open session (in-process or persisted) for
  // this device; it never creates one. Returns null when nothing is open.
  AdoptSession: async (): Promise<Session | null> => {
    // 1. Reuse the in-memory session shared across windows in this process.
    const existing = await WailsApp.HostSession().catch(
      () => new HostSession({ sessionId: 0 }),
    );
    if (existing.sessionId > 0) {
      setCreds(existing);
      return getSession(existing.sessionId);
    }
    // 2. Reuse a persisted session for this device if it is still open.
    const stored = loadHost();
    if (stored && stored.sessionId > 0) {
      setCreds(stored);
      try {
        const sess = await getSession(stored.sessionId);
        if (sess.Active) {
          await WailsApp.SetHostSession(new HostSession(stored)).catch(
            () => {},
          );
          return sess;
        }
      } catch {
        /* stored session is gone — clear the dead credentials */
      }
      setCreds(null);
    }
    return null;
  },
  StartSession: async (): Promise<Session> => {
    const adopted = await App.AdoptSession();
    if (adopted) return adopted;
    // No open session for this device: create a new one.
    const fresh = await request<HostSession>("/sessions", {
      method: "POST",
      auth: true,
      body: JSON.stringify({ locale: getStoredSettings().Locale }),
    });
    setCreds(fresh);
    await WailsApp.SetHostSession(new HostSession(fresh)).catch(() => {});
    return getSession(fresh.sessionId);
  },
  // OpenSession switches the desktop to a session this user already owns. The
  // login token is enough for its owner (or an admin), so no host token is
  // needed. The switch is replaced in-process and in the Go host session (so
  // every window follows) but is never persisted: the device keeps remembering
  // the session it created across restarts.
  OpenSession: async (id: number): Promise<Session> => {
    const held = new HostSession({ sessionId: id });
    setCreds(held, false);
    await WailsApp.SetHostSession(held).catch(() => {});
    return getSession(id);
  },
  ActiveSession: async (): Promise<Session> => {
    const held = await WailsApp.HostSession();
    if (held.sessionId <= 0) throw new Error("no active cloud session");
    setCreds(held);
    return getSession(held.sessionId);
  },
  EndSession: async (id: number): Promise<Session> => {
    // The login token closes any session the user owns (or any session, for an
    // admin).
    const sess = mapSession(
      await request<RawSession>(`/sessions/${id}/end`, {
        method: "POST",
        auth: true,
      }),
    );
    if (creds?.sessionId === id) {
      setCreds(null);
      await WailsApp.ClearHostSession().catch(() => {});
    }
    return sess;
  },
  ListSessions: async (limit?: number): Promise<SessionSummary[]> => {
    const path = limit ? `/sessions?limit=${limit}` : "/sessions";
    const page = await request<{ sessions: RawSessionSummary[] }>(path, {
      auth: true,
    });
    return (page.sessions ?? []).map(mapSummary);
  },
  // The cloud API has no session reactivation; "restart" ensures an active
  // session and resumes playback against it (see Sessions.tsx).
  RestartSession: async (): Promise<Session> => App.StartSession(),

  // queue
  QueueList: async (sessionID: number): Promise<QueueItem[]> => {
    const body = await request<{ items: RawQueueItem[] }>(
      `/sessions/${sessionID}/queue`,
    );
    return (body.items ?? []).map(mapQueueItem);
  },
  ListGuests: async (sessionID: number): Promise<Guest[]> => {
    const body = await request<{ guests: RawGuest[] }>(
      `/sessions/${sessionID}/guests`,
    );
    return (body.guests ?? []).map(mapGuest);
  },
  AddToQueue: async (
    sessionID: number,
    input: AddInput,
  ): Promise<QueueItem> => {
    const raw = await request<RawQueueItem>(`/sessions/${sessionID}/queue`, {
      method: "POST",
      body: JSON.stringify({
        videoId: input.VideoID,
        title: input.Title,
        artist: input.Artist,
        artworkUrl: input.ArtworkURL,
        singerName: input.SingerName,
        ...(input.GuestID !== null ? { guestId: input.GuestID } : {}),
        ...(input.CompanionGuestIDs.length > 0
          ? { companionGuestIds: input.CompanionGuestIDs }
          : {}),
      }),
    });
    return mapQueueItem(raw);
  },
  ReorderQueue: async (
    sessionID: number,
    orderedIDs: number[],
  ): Promise<void> => {
    await request<void>(`/sessions/${sessionID}/queue/reorder`, {
      method: "POST",
      body: JSON.stringify({ orderedIds: orderedIDs }),
    });
  },
  RemoveFromQueue: async (id: number): Promise<void> => {
    const s = requireSession();
    await request<void>(`/sessions/${s.sessionId}/queue/${id}`, {
      method: "DELETE",
    });
  },
  // Host queue controls. "done" has no dedicated endpoint; a finished song is
  // marked done by recording its score, so an un-scored finish is skipped.
  SetQueueStatus: async (id: number, status: string): Promise<void> => {
    const s = requireSession();
    const verb = status === QueueStatus.StatusPlaying ? "play" : "skip";
    await request<void>(`/sessions/${s.sessionId}/queue/${id}/${verb}`, {
      method: "POST",
    });
  },
  SetScore: async (id: number, score: number): Promise<void> => {
    const s = requireSession();
    await request<void>(`/sessions/${s.sessionId}/queue/${id}/score`, {
      method: "POST",
      body: JSON.stringify({ score }),
    });
  },

  Leaderboard: async (
    sessionID: number,
    useAuth = false,
  ): Promise<LeaderboardEntry[]> => {
    const body = await request<{ entries: RawLeaderboardEntry[] }>(
      `/sessions/${sessionID}/leaderboard`,
      { auth: useAuth },
    );
    return (body.entries ?? []).map((e) => ({
      SingerName: e.singerName,
      Songs: e.songs,
      TotalScore: e.totalScore,
      AverageScore: e.averageScore,
    }));
  },

  Search: async (query: string, limit: number): Promise<SearchResult[]> => {
    const body = await request<{ results: RawSearchResult[] }>(
      `/search?q=${encodeURIComponent(query)}&limit=${limit}`,
      { auth: true },
    );
    return (body.results ?? []).map(mapSearchResult);
  },

  // ---- auth ----
  Login: async (username: string, password: string): Promise<AuthUser> => {
    const res = await request<{ token: string; user: RawUser }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    });
    const user = mapUser(res.user);
    setAuth({ token: res.token, user });
    return user;
  },
  Logout: async (): Promise<void> => {
    try {
      await request<void>("/auth/logout", { method: "POST", auth: true });
    } finally {
      setAuth(null);
    }
  },
  // Me returns the current user, or null when no token is stored. A rejected
  // token clears the stored auth and also returns null.
  Me: async (): Promise<AuthUser | null> => {
    if (!auth?.token) return null;
    try {
      const res = await request<{ user: RawUser }>("/auth/me", { auth: true });
      const user = mapUser(res.user);
      setAuth({ token: auth.token, user });
      return user;
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return null;
      throw e;
    }
  },
  ChangePassword: async (
    oldPassword: string,
    newPassword: string,
  ): Promise<void> => {
    await request<void>("/auth/change-password", {
      method: "POST",
      auth: true,
      body: JSON.stringify({ oldPassword, newPassword }),
    });
    if (auth)
      setAuth({ ...auth, user: { ...auth.user, MustChangePassword: false } });
  },
};

interface RawSession {
  id: number;
  startedAt: string;
  endedAt?: string | null;
  active: boolean;
}

function mapSession(raw: RawSession): Session {
  return {
    ID: raw.id,
    StartedAt: raw.startedAt,
    EndedAt: raw.endedAt ?? null,
    Active: raw.active,
  };
}

interface RawSessionSummary {
  id: number;
  startedAt: string;
  endedAt?: string | null;
  active: boolean;
  songCount: number;
  doneCount: number;
  guestCount: number;
  owner?: string;
}

interface RawLeaderboardEntry {
  singerName: string;
  songs: number;
  totalScore: number;
  averageScore: number;
}

function mapSummary(raw: RawSessionSummary): SessionSummary {
  return {
    ID: raw.id,
    StartedAt: raw.startedAt,
    EndedAt: raw.endedAt ?? null,
    Active: raw.active,
    Songs: raw.songCount,
    Done: raw.doneCount,
    Guests: raw.guestCount,
    Owner: raw.owner ?? "",
  };
}

// ---- presentation helpers (unchanged behaviour) ----

export function resultArtwork(r: SearchResult): string {
  return r.Metadata.ArtworkURL || r.Candidate.ThumbnailURL;
}

export function resultTitle(r: SearchResult): string {
  return r.Metadata.Title || r.Candidate.Title;
}

export function resultArtist(r: SearchResult): string {
  return r.Metadata.Artist || r.Candidate.Channel;
}

export function formatDuration(ns: number): string {
  const total = Math.max(0, Math.round(ns / 1e9));
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}
