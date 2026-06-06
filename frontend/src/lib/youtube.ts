import { App } from "./api";

// The player runs inside an iframe served from a loopback http origin (see the
// Go embed server). Embedding YouTube directly from the wails:// app scheme is
// rejected with error 153, so we proxy through that http page and drive it via
// postMessage.

let basePromise: Promise<string> | null = null;

function embedBase(): Promise<string> {
  if (!basePromise) {
    basePromise = App.EmbedBaseURL().catch(() => "");
  }
  return basePromise as Promise<string>;
}

export interface PlayerHandlers {
  onEnded?: () => void;
  onStateChange?: (state: number) => void;
  onError?: (code: number) => void;
  onTime?: (currentSec: number, durationSec: number) => void;
}

interface PlayerOpts {
  mute?: boolean;
  fill?: boolean;
}

interface PlayerMessage {
  orpheus?: boolean;
  token?: string;
  name?: string;
  data?: unknown;
}

export class KaraokePlayer {
  private readonly iframe: HTMLIFrameElement;
  private readonly token = Math.random().toString(36).slice(2);
  private readonly ready: Promise<void>;
  private destroyed = false;
  private readonly onMessage: (e: MessageEvent) => void;

  constructor(
    target: HTMLElement,
    handlers: PlayerHandlers = {},
    opts: PlayerOpts = {},
  ) {
    this.iframe = document.createElement("iframe");
    if (opts.fill) this.iframe.className = "h-full w-full";
    this.iframe.style.border = "0";
    this.iframe.allow = "autoplay; encrypted-media; fullscreen";
    target.appendChild(this.iframe);

    let resolveReady!: () => void;
    this.ready = new Promise<void>((res) => {
      resolveReady = res;
    });

    this.onMessage = (e: MessageEvent) => {
      const m = e.data as PlayerMessage;
      if (!m || m.orpheus !== true || m.token !== this.token) return;
      switch (m.name) {
        case "ready":
          resolveReady();
          break;
        case "ended":
          handlers.onEnded?.();
          break;
        case "state":
          if (typeof m.data === "number") handlers.onStateChange?.(m.data);
          break;
        case "error":
          handlers.onError?.(typeof m.data === "number" ? m.data : -1);
          break;
        case "time": {
          const d = m.data as { current?: number; duration?: number } | null;
          handlers.onTime?.(d?.current ?? 0, d?.duration ?? 0);
          break;
        }
      }
    };
    window.addEventListener("message", this.onMessage);

    void embedBase().then((base) => {
      if (this.destroyed) return;
      if (!base) {
        handlers.onError?.(-1);
        return;
      }
      const q = new URLSearchParams({ id: this.token });
      if (opts.mute) q.set("mute", "1");
      this.iframe.src = `${base}/embed?${q.toString()}`;
    });
  }

  private post(action: string, extra: Record<string, unknown> = {}): void {
    void this.ready.then(() => {
      if (this.destroyed) return;
      this.iframe.contentWindow?.postMessage(
        { orpheus: true, token: this.token, action, ...extra },
        "*",
      );
    });
  }

  load(videoId: string): void {
    this.post("load", { videoId });
  }

  cue(videoId: string): void {
    this.post("cue", { videoId });
  }

  play(): void {
    this.post("play");
  }

  pause(): void {
    this.post("pause");
  }

  stop(): void {
    this.post("stop");
  }

  seekTo(seconds: number): void {
    this.post("seek", { seconds });
  }

  destroy(): void {
    this.destroyed = true;
    window.removeEventListener("message", this.onMessage);
    this.iframe.remove();
  }
}
