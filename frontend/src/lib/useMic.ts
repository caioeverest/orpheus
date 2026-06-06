import { useCallback, useRef, useState } from "react";
import type { PerfSample } from "./scoring";
import { getMicPrefs } from "./micPrefs";

export type MicPermission = "idle" | "granted" | "denied";

export interface MicController {
  permission: MicPermission;
  start: () => Promise<boolean>;
  stop: () => PerfSample[];
}

const SAMPLE_INTERVAL_MS = 40;
const FFT_SIZE = 2048;
const RMS_GATE = 0.01;
const MIN_HZ = 70;
const MAX_HZ = 1100;

export function useMic(): MicController {
  const [permission, setPermission] = useState<MicPermission>("idle");
  const streamRef = useRef<MediaStream | null>(null);
  const ctxRef = useRef<AudioContext | null>(null);
  const analyserRef = useRef<AnalyserNode | null>(null);
  const monitorRef = useRef<GainNode | null>(null);
  const bufRef = useRef<Float32Array<ArrayBuffer>>(
    new Float32Array(new ArrayBuffer(FFT_SIZE * 4)),
  );
  const samplesRef = useRef<PerfSample[]>([]);
  const timerRef = useRef<number | null>(null);
  const startedAtRef = useRef(0);
  const samplingRef = useRef(false);

  const teardown = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearInterval(timerRef.current);
      timerRef.current = null;
    }
    analyserRef.current?.disconnect();
    analyserRef.current = null;
    monitorRef.current?.disconnect();
    monitorRef.current = null;
    streamRef.current?.getTracks().forEach((t) => t.stop());
    streamRef.current = null;
    void ctxRef.current?.close().catch(() => {});
    ctxRef.current = null;
    samplingRef.current = false;
  }, []);

  const start = useCallback(async () => {
    if (samplingRef.current) return true;
    try {
      const prefs = getMicPrefs();
      const stream = await navigator.mediaDevices.getUserMedia({
        audio: prefs.deviceId ? { deviceId: { exact: prefs.deviceId } } : true,
      });
      const Ctor: typeof AudioContext =
        window.AudioContext ??
        (window as unknown as { webkitAudioContext: typeof AudioContext })
          .webkitAudioContext;
      const ctx = new Ctor();
      await ctx.resume().catch(() => {});
      const analyser = ctx.createAnalyser();
      analyser.fftSize = FFT_SIZE;
      const source = ctx.createMediaStreamSource(stream);
      source.connect(analyser);
      if (prefs.monitor) {
        const gain = ctx.createGain();
        gain.gain.value = prefs.volume;
        source.connect(gain);
        gain.connect(ctx.destination);
        monitorRef.current = gain;
      }

      streamRef.current = stream;
      ctxRef.current = ctx;
      analyserRef.current = analyser;
      samplesRef.current = [];
      startedAtRef.current = performance.now();
      samplingRef.current = true;
      setPermission("granted");

      timerRef.current = window.setInterval(() => {
        const a = analyserRef.current;
        if (!a) return;
        const buf = bufRef.current;
        a.getFloatTimeDomainData(buf);
        const rms = rmsOf(buf);
        const freqHz = rms < RMS_GATE ? null : detectPitch(buf, ctx.sampleRate);
        samplesRef.current.push({
          tMs: performance.now() - startedAtRef.current,
          freqHz,
          rms,
        });
      }, SAMPLE_INTERVAL_MS);
      return true;
    } catch {
      setPermission("denied");
      teardown();
      return false;
    }
  }, [teardown]);

  const stop = useCallback(() => {
    const collected = samplesRef.current;
    samplesRef.current = [];
    teardown();
    return collected;
  }, [teardown]);

  return { permission, start, stop };
}

function rmsOf(buf: Float32Array): number {
  let sum = 0;
  for (let i = 0; i < buf.length; i++) sum += buf[i] * buf[i];
  return Math.sqrt(sum / buf.length);
}

function corr(buf: Float32Array, lag: number): number {
  let sum = 0;
  for (let i = 0; i < buf.length - lag; i++) sum += buf[i] * buf[i + lag];
  return sum;
}

function detectPitch(buf: Float32Array, sampleRate: number): number | null {
  const zeroLag = corr(buf, 0);
  if (zeroLag <= 0) return null;

  const minLag = Math.floor(sampleRate / MAX_HZ);
  const maxLag = Math.min(Math.floor(sampleRate / MIN_HZ), buf.length - 1);
  let bestLag = -1;
  let best = 0;
  for (let lag = minLag; lag <= maxLag; lag++) {
    const sum = corr(buf, lag);
    if (sum > best) {
      best = sum;
      bestLag = lag;
    }
  }
  if (bestLag <= 0 || best < zeroLag * 0.3) return null;

  const x1 = corr(buf, bestLag - 1);
  const x3 = corr(buf, bestLag + 1);
  const denom = x1 + x3 - 2 * best;
  const shift = denom !== 0 ? (0.5 * (x1 - x3)) / denom : 0;
  const freq = sampleRate / (bestLag + shift);
  if (freq < MIN_HZ || freq > MAX_HZ) return null;
  return freq;
}
