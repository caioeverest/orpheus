import { useState } from "react";

interface Props {
  onJoin: (name: string) => Promise<void>;
}

export default function NameCapture({ onJoin }: Props) {
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = name.trim();
    if (!trimmed || busy) return;
    setBusy(true);
    setError(null);
    try {
      await onJoin(trimmed);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not join");
      setBusy(false);
    }
  };

  return (
    <div className="flex min-h-full flex-col justify-center px-6 py-12">
      <div className="mx-auto w-full max-w-sm">
        <h1 className="text-center text-4xl font-extrabold tracking-tight">
          🎤 Orpheus
        </h1>
        <p className="mt-3 text-center text-base text-white/60">
          Join the party and queue your songs.
        </p>

        <form onSubmit={submit} className="mt-10 space-y-4">
          <label
            htmlFor="name"
            className="block text-sm font-medium text-white/70"
          >
            What should we call you?
          </label>
          <input
            id="name"
            autoFocus
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Your name"
            maxLength={40}
            className="h-14 w-full rounded-2xl border border-white/10 bg-white/5 px-4 text-lg transition outline-none focus:border-fuchsia-400/60 focus:bg-white/10"
          />
          {error && <p className="text-sm text-rose-400">{error}</p>}
          <button
            type="submit"
            disabled={busy || !name.trim()}
            className="h-14 w-full rounded-2xl bg-fuchsia-500 text-lg font-semibold text-white transition active:scale-[0.98] disabled:opacity-40"
          >
            {busy ? "Joining…" : "Let's sing"}
          </button>
        </form>
      </div>
    </div>
  );
}
