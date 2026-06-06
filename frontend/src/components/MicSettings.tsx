import { useEffect, useRef, useState } from "react";
import { getMicPrefs, setMicPrefs } from "../lib/micPrefs";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

interface TestNodes {
  stream: MediaStream;
  ctx: AudioContext;
  gain: GainNode;
}

export default function MicSettings() {
  const t = useT();
  const [prefs, setPrefs] = useState(getMicPrefs);
  const [devices, setDevices] = useState<MediaDeviceInfo[]>([]);
  const [needsPermission, setNeedsPermission] = useState(false);
  const [testing, setTesting] = useState(false);
  const testRef = useRef<TestNodes | null>(null);

  const enumerate = async () => {
    try {
      const all = await navigator.mediaDevices.enumerateDevices();
      const inputs = all.filter((d) => d.kind === "audioinput");
      setDevices(inputs);
      setNeedsPermission(inputs.some((d) => d.label === ""));
    } catch {
      setNeedsPermission(true);
    }
  };

  useEffect(() => {
    enumerate();
    navigator.mediaDevices.addEventListener("devicechange", enumerate);
    return () => {
      navigator.mediaDevices.removeEventListener("devicechange", enumerate);
      stopTest();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const update = (patch: Partial<typeof prefs>) => {
    const next = setMicPrefs(patch);
    setPrefs(next);
    if (testRef.current && patch.volume !== undefined) {
      testRef.current.gain.gain.value = next.volume;
    }
    if (testing && (patch.deviceId !== undefined || patch.monitor === false)) {
      void restartTest(next.deviceId, next.volume);
    }
  };

  const grant = async () => {
    try {
      const s = await navigator.mediaDevices.getUserMedia({ audio: true });
      s.getTracks().forEach((t) => t.stop());
    } catch {
      /* denied */
    }
    await enumerate();
  };

  async function openTest(deviceId: string, volume: number) {
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: deviceId ? { deviceId: { exact: deviceId } } : true,
    });
    const Ctor: typeof AudioContext =
      window.AudioContext ??
      (window as unknown as { webkitAudioContext: typeof AudioContext })
        .webkitAudioContext;
    const ctx = new Ctor();
    await ctx.resume().catch(() => {});
    const gain = ctx.createGain();
    gain.gain.value = volume;
    ctx.createMediaStreamSource(stream).connect(gain);
    gain.connect(ctx.destination);
    testRef.current = { stream, ctx, gain };
  }

  function stopTest() {
    const t = testRef.current;
    if (!t) return;
    t.stream.getTracks().forEach((track) => track.stop());
    t.gain.disconnect();
    void t.ctx.close().catch(() => {});
    testRef.current = null;
  }

  async function restartTest(deviceId: string, volume: number) {
    stopTest();
    await openTest(deviceId, volume);
  }

  const toggleTest = async () => {
    if (testing) {
      stopTest();
      setTesting(false);
      return;
    }
    try {
      await openTest(prefs.deviceId, prefs.volume);
      setTesting(true);
      if (needsPermission) await enumerate();
    } catch {
      setNeedsPermission(true);
    }
  };

  return (
    <div className="flex flex-col gap-3">
      <label className="flex flex-col gap-1.5">
        <span className="text-xs text-neutral-400">{t("mic.title")}</span>
        <select
          value={prefs.deviceId}
          onChange={(e) => update({ deviceId: e.target.value })}
          className="w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 text-sm outline-none focus:border-emerald-400/40"
        >
          <option value="">{t("mic.systemDefault")}</option>
          {devices.map((d, i) => (
            <option key={d.deviceId || i} value={d.deviceId}>
              {d.label || t("mic.label", { n: i + 1 })}
            </option>
          ))}
        </select>
      </label>

      {needsPermission && (
        <Button className="self-start" onClick={grant}>
          {t("mic.allow")}
        </Button>
      )}

      <label className="flex items-center justify-between gap-3">
        <span className="text-xs text-neutral-400">{t("mic.monitor")}</span>
        <input
          type="checkbox"
          checked={prefs.monitor}
          onChange={(e) => update({ monitor: e.target.checked })}
          className="h-4 w-4 accent-emerald-500"
        />
      </label>

      <label className="flex flex-col gap-1.5">
        <span className="text-xs text-neutral-400">
          {t("mic.volume", { percent: Math.round(prefs.volume * 100) })}
        </span>
        <input
          type="range"
          min={0}
          max={100}
          value={Math.round(prefs.volume * 100)}
          onChange={(e) => update({ volume: Number(e.target.value) / 100 })}
          className="w-full accent-emerald-500"
        />
      </label>

      <Button
        variant={testing ? "primary" : "ghost"}
        className="self-start"
        onClick={toggleTest}
      >
        {testing ? t("mic.stopTest") : t("mic.test")}
      </Button>
      {testing && (
        <p className="text-xs text-amber-400/90">{t("mic.feedbackWarn")}</p>
      )}
    </div>
  );
}
