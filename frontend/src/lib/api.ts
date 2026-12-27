import { App as WailsApp } from "../../bindings/github.com/caioeverest/orpheus/internal/app";
import { HostSession } from "../../bindings/github.com/caioeverest/orpheus/internal/app/models";
import { getStoredSettings, storeSettings, type Settings } from "./settings";
import {
  mapQueueItem,
  QueueStatus,
  type QueueItem,
  type RawQueueItem,
} from "./models";

export type { Settings } from "./settings";
export { QueueStatus };
export type { QueueItem };

// Only development builds can switch to localhost.
const BAKED_API_URL = "https://orpheus.everest.codes";
const LOCAL_API_URL = "http://localhost:8080";
const DEV_BACKEND_KEY = "orpheus.devBackend";

export const IS_DEV: boolean = import.meta.env.DEV;

export type DevBackend = "prod" | "local";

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

export interface Session {
  ID: number;
  StartedAt: string;
  EndedAt: string | null;
  Active: boolean;
}

export interface SessionSummary extends Session {
  Songs: number;
  Done: number;
  Guests: number;
  Owner: string;
}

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

function setAuth(next: Auth | null): void {
  auth = next;
  try {
    if (next) localStorage.setItem(AUTH_STORE, JSON.stringify(next));
    else localStorage.removeItem(AUTH_STORE);
  } catch {
    /* storage unavailable */
  }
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

export class ApiError extends Error {
  readonly status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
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

export interface AddInput {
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

export interface Guest {
  id: number;
  name: string;
}

let creds: HostSession | null = null;

const HOST_SESSION_STORE = "orpheus.hostSession";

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

export function accessToken(): string {
  return creds?.hostToken || creds?.sessionToken || auth?.token || "";
}

// Opening another session must not overwrite this device's saved host token.
function rememberHost(host: HostSession | null): void {
  try {
    if (host) localStorage.setItem(HOST_SESSION_STORE, JSON.stringify(host));
    else localStorage.removeItem(HOST_SESSION_STORE);
  } catch {
    /* Storage can be unavailable in a private webview. */
  }
}

async function forgetSession(id: number) {
  if (loadHost()?.sessionId === id) rememberHost(null);
  if (creds?.sessionId === id) {
    creds = null;
    await WailsApp.ClearHostSession().catch(() => {});
  }
}

export function sseURL(sessionID: number, token: string): string {
  return `${API_BASE_URL}/sessions/${sessionID}/events?access_token=${encodeURIComponent(token)}`;
}

async function request<T>(
  path: string,
  { auth: useLogin, ...init }: RequestInit & { auth?: boolean } = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  const bearer = useLogin ? auth?.token : accessToken();
  if (bearer) headers.set("Authorization", `Bearer ${bearer}`);
  if (init.body) headers.set("Content-Type", "application/json");

  const res = await fetch(`${API_BASE_URL}${path}`, { ...init, headers });
  if (!res.ok) {
    if (res.status === 401 && useLogin) setAuth(null);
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

async function getSession(id: number, useLogin = false): Promise<Session> {
  return mapSession(
    await request<RawSession>(`/sessions/${id}`, { auth: useLogin }),
  );
}

export interface BackendHealth {
  status: string;
  db: string;
  mode: string;
  version: string;
}

let embedBase: Promise<string> | undefined;

export const App = {
  EmbedBaseURL: () => (embedBase ??= WailsApp.EmbedBaseURL().catch(() => "")),
  OSTTracks: () => WailsApp.OSTTracks(),
  Version: () => WailsApp.Version(),
  ApplyDisplayMode: (mode: string) => WailsApp.ApplyDisplayMode(mode),

  Health: async (): Promise<BackendHealth> => {
    const res = await fetch(`${API_BASE_URL}/healthz`);
    if (!res.ok) throw new Error(`healthz ${res.status}`);
    return (await res.json()) as BackendHealth;
  },

  SaveSettings: async (next: Settings): Promise<Settings> => {
    const saved = storeSettings(next);
    await WailsApp.ApplyIcon(saved.IconChoice);
    return saved;
  },
  SetAppIcon: (choice: string) =>
    App.SaveSettings({ ...getStoredSettings(), IconChoice: choice }),
  ApplyStoredIcon: () => WailsApp.ApplyIcon(getStoredSettings().IconChoice),

  AdoptSession: async (): Promise<Session | null> => {
    const current = await WailsApp.HostSession().catch(() => null);
    const host = current?.sessionId ? current : loadHost();
    if (!host?.sessionId) return null;
    creds = host;
    try {
      const session = await getSession(host.sessionId);
      if (session.Active) {
        if (!current?.sessionId) {
          await WailsApp.SetHostSession(host).catch(() => {});
        }
        return session;
      }
    } catch (error) {
      if (
        !(error instanceof ApiError && [401, 403, 404].includes(error.status))
      ) {
        throw error;
      }
    }
    await forgetSession(host.sessionId);
    return null;
  },
  StartSession: async (): Promise<Session> => {
    const adopted = await App.AdoptSession();
    if (adopted) return adopted;
    const fresh = await request<HostSession>("/sessions", {
      method: "POST",
      auth: true,
      body: JSON.stringify({ locale: getStoredSettings().Locale }),
    });
    creds = new HostSession(fresh);
    rememberHost(creds);
    await WailsApp.SetHostSession(creds).catch(() => {});
    return getSession(fresh.sessionId);
  },
  OpenSession: async (id: number): Promise<Session> => {
    const session = await getSession(id, true);
    if (!session.Active) throw new Error("Session ended");
    const stored = loadHost();
    creds =
      stored?.sessionId === id ? stored : new HostSession({ sessionId: id });
    await WailsApp.SetHostSession(creds).catch(() => {});
    return session;
  },
  ActiveSession: async (): Promise<Session> => {
    const held = await WailsApp.HostSession();
    if (held.sessionId <= 0) throw new Error("no active cloud session");
    creds = held;
    return getSession(held.sessionId);
  },
  EndSession: async (id: number): Promise<Session> => {
    const session = mapSession(
      await request<RawSession>(`/sessions/${id}/end`, {
        method: "POST",
        auth: true,
      }),
    );
    await forgetSession(id);
    return session;
  },
  ListSessions: async (limit?: number): Promise<SessionSummary[]> => {
    const path = limit ? `/sessions?limit=${limit}` : "/sessions";
    const page = await request<{ sessions: RawSessionSummary[] }>(path, {
      auth: true,
    });
    return (page.sessions ?? []).map(mapSummary);
  },
  QueueList: async (sessionID: number): Promise<QueueItem[]> => {
    const body = await request<{ items: RawQueueItem[] }>(
      `/sessions/${sessionID}/queue`,
    );
    return (body.items ?? []).map(mapQueueItem);
  },
  ListGuests: async (sessionID: number): Promise<Guest[]> => {
    const body = await request<{ guests: Guest[] }>(
      `/sessions/${sessionID}/guests`,
    );
    return body.guests ?? [];
  },
  AddToQueue: async (
    sessionID: number,
    input: AddInput,
  ): Promise<QueueItem> => {
    const raw = await request<RawQueueItem>(`/sessions/${sessionID}/queue`, {
      method: "POST",
      body: JSON.stringify(input),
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
  SetQueueStatus: async (
    id: number,
    status: QueueStatus.StatusPlaying | QueueStatus.StatusSkipped,
  ): Promise<void> => {
    const s = requireSession();
    const action = status === QueueStatus.StatusPlaying ? "play" : "skip";
    await request<void>(`/sessions/${s.sessionId}/queue/${id}/${action}`, {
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
    const body = await request<{ results: SearchResult[] }>(
      `/search?q=${encodeURIComponent(query)}&limit=${limit}`,
      { auth: true },
    );
    return body.results ?? [];
  },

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

interface RawSessionSummary extends RawSession {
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
    ...mapSession(raw),
    Songs: raw.songCount,
    Done: raw.doneCount,
    Guests: raw.guestCount,
    Owner: raw.owner ?? "",
  };
}
