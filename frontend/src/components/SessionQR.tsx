import { useEffect, useState } from "react";
import QRCode from "qrcode";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

interface Props {
  url: string;
  onClose: () => void;
}

// Shows the cloud session join URL as a QR code so party guests can scan it
// with a phone camera and open the guest web app (Phase 6 target).
export default function SessionQR({ url, onClose }: Props) {
  const t = useT();
  const [dataURL, setDataURL] = useState("");

  useEffect(() => {
    let cancelled = false;
    QRCode.toDataURL(url, { width: 320, margin: 1 })
      .then((d) => {
        if (!cancelled) setDataURL(d);
      })
      .catch(() => {
        if (!cancelled) setDataURL("");
      });
    return () => {
      cancelled = true;
    };
  }, [url]);

  return (
    <div
      className="fixed inset-0 z-30 flex items-center justify-center bg-black/50 p-6 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="flex w-full max-w-xs flex-col items-center gap-5 rounded-3xl border border-white/10 bg-neutral-900/90 p-6 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <h2 className="text-lg font-semibold tracking-tight">
          {t("qr.title")}
        </h2>
        <p className="text-center text-sm text-neutral-400">{t("qr.hint")}</p>
        {dataURL ? (
          <img
            src={dataURL}
            alt={t("qr.title")}
            className="h-64 w-64 rounded-2xl bg-white p-3"
          />
        ) : (
          <div className="h-64 w-64 animate-pulse rounded-2xl bg-white/10" />
        )}
        <span className="w-full truncate text-center text-xs text-neutral-500">
          {url}
        </span>
        <Button variant="primary" onClick={onClose}>
          {t("leaderboard.close")}
        </Button>
      </div>
    </div>
  );
}
