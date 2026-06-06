import { App } from "./api";

// Intermission tracks are served by the local embed server (see internal/embed).
let basePromise: Promise<string> | null = null;
let listPromise: Promise<string[]> | null = null;

function base(): Promise<string> {
  if (!basePromise) basePromise = App.EmbedBaseURL().catch(() => "");
  return basePromise;
}

function list(): Promise<string[]> {
  if (!listPromise) {
    listPromise = App.OSTTracks().catch(() => []);
  }
  return listPromise;
}

// OstPlayer plays a random snippet of an intermission track for the gap between
// songs. It seeks to a random offset so the same clip isn't heard every time.
export class OstPlayer {
  private readonly audio = new Audio();

  constructor() {
    this.audio.volume = 0.6;
  }

  async playRandom(seconds: number): Promise<void> {
    const b = await base();
    if (!b) return;
    const tracks = await list();
    if (tracks.length === 0) return;

    const name = tracks[Math.floor(Math.random() * tracks.length)];
    this.audio.src = `${b}/ost/${encodeURIComponent(name)}`;
    this.audio.onloadedmetadata = () => {
      const dur = Number.isFinite(this.audio.duration)
        ? this.audio.duration
        : 0;
      const maxStart = Math.max(0, dur - seconds);
      this.audio.currentTime = maxStart > 0 ? Math.random() * maxStart : 0;
      void this.audio.play().catch(() => {});
    };
    this.audio.load();
  }

  stop(): void {
    this.audio.onloadedmetadata = null;
    this.audio.pause();
  }
}
