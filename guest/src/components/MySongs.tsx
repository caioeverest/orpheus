import { useState } from "react";
import type { GuestClient } from "../lib/api";
import type { QueueItem } from "../../../shared/models";
import type { T } from "../lib/i18n";
import { positionInLine } from "../lib/position";

interface Props {
  client: GuestClient;
  deviceUuid: string;
  items: QueueItem[];
  mine: QueueItem[];
  onChanged: () => void;
  t: T;
}

export default function MySongs({
  client,
  deviceUuid,
  items,
  mine,
  onChanged,
  t,
}: Props) {
  const [removingID, setRemovingID] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  const remove = async (itemID: number) => {
    setRemovingID(itemID);
    setError(null);
    try {
      await client.removeSong(deviceUuid, itemID);
      onChanged();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("mysongs.removeError"));
    } finally {
      setRemovingID(null);
    }
  };

  if (mine.length === 0) {
    return (
      <div className="px-4 pt-4 pb-28">
        <p className="mt-16 text-center text-sm text-white/40">
          {t("mysongs.empty")}
        </p>
      </div>
    );
  }

  return (
    <div className="px-4 pt-4 pb-28">
      <ul className="space-y-2">
        {mine.map((it) => {
          const pos = positionInLine(items, it.ID);
          return (
            <li
              key={it.ID}
              className="flex items-center gap-3 rounded-2xl border border-white/10 bg-white/5 p-3"
            >
              <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-fuchsia-500/20 text-sm font-bold text-fuchsia-200">
                {pos > 0 ? `#${pos}` : "—"}
              </span>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-semibold">{it.Title}</p>
                <p className="truncate text-xs text-white/50">{it.Artist}</p>
              </div>
              <button
                onClick={() => remove(it.ID)}
                disabled={removingID === it.ID}
                className="h-11 w-11 shrink-0 rounded-full bg-white/5 text-lg text-rose-300 transition active:scale-95 disabled:opacity-40"
                aria-label={t("aria.remove", { title: it.Title })}
              >
                {removingID === it.ID ? "…" : "✕"}
              </button>
            </li>
          );
        })}
      </ul>
      {error && <p className="mt-3 text-sm text-rose-400">{error}</p>}
    </div>
  );
}
