import { useEffect, useState } from "react";
import type { GuestClient } from "../lib/api";
import {
  enablePush,
  pushAvailability,
  pushPermission,
  type PushOutcome,
} from "../lib/push";

interface Props {
  client: GuestClient;
  guestID: number;
  deviceUuid: string;
}

type State =
  | { kind: "available" }
  | { kind: "working" }
  | { kind: "subscribed" }
  | { kind: "denied" }
  | { kind: "ios" }
  | { kind: "unsupported" }
  | { kind: "error" };

function initialState(): State {
  const availability = pushAvailability();
  if (availability === "ios-install-required") return { kind: "ios" };
  if (availability === "unsupported") return { kind: "unsupported" };
  if (pushPermission() === "granted") return { kind: "subscribed" };
  if (pushPermission() === "denied") return { kind: "denied" };
  return { kind: "available" };
}

const outcomeState: Record<PushOutcome, State> = {
  subscribed: { kind: "subscribed" },
  denied: { kind: "denied" },
  unsupported: { kind: "unsupported" },
  "ios-install-required": { kind: "ios" },
  error: { kind: "error" },
};

// NotifyButton lets a guest opt into the Web Push "you're up next" cue. On iOS
// (no push outside a home-screen install) it shows the install hint instead.
export default function NotifyButton({ client, guestID, deviceUuid }: Props) {
  const [state, setState] = useState<State>(initialState);

  useEffect(() => {
    setState(initialState());
  }, [guestID]);

  const subscribe = async () => {
    setState({ kind: "working" });
    const outcome = await enablePush(client, guestID, deviceUuid);
    setState(outcomeState[outcome]);
  };

  if (state.kind === "ios") {
    return (
      <Note>
        📲 To get buzzed when you're up, tap{" "}
        <span className="font-semibold">Share → Add to Home Screen</span>, then
        open Orpheus from your home screen. Until then we'll flash a banner
        in-app.
      </Note>
    );
  }
  if (state.kind === "unsupported") {
    return (
      <Note>
        This browser can't send lock-screen alerts — keep this tab open and
        we'll flash a banner when you're next.
      </Note>
    );
  }
  if (state.kind === "subscribed") {
    return <Note tone="ok">🔔 You'll get a buzz right before your turn.</Note>;
  }
  if (state.kind === "denied") {
    return (
      <Note>
        Notifications are blocked. Enable them in your browser settings to get
        buzzed before your turn.
      </Note>
    );
  }

  return (
    <div>
      <button
        onClick={subscribe}
        disabled={state.kind === "working"}
        className="flex h-12 w-full items-center justify-center gap-2 rounded-2xl bg-fuchsia-500/90 text-base font-semibold text-white transition active:scale-[0.98] disabled:opacity-50"
      >
        {state.kind === "working" ? "Enabling…" : "🔔 Notify me when I'm up"}
      </button>
      {state.kind === "error" && (
        <p className="mt-2 text-xs text-rose-400">
          Couldn't enable notifications. Try again.
        </p>
      )}
    </div>
  );
}

function Note({
  children,
  tone = "muted",
}: {
  children: React.ReactNode;
  tone?: "muted" | "ok";
}) {
  return (
    <p
      className={`rounded-2xl border px-4 py-3 text-xs leading-relaxed ${
        tone === "ok"
          ? "border-fuchsia-400/30 bg-fuchsia-500/10 text-fuchsia-100"
          : "border-white/10 bg-white/5 text-white/60"
      }`}
    >
      {children}
    </p>
  );
}
