import { useEffect, useState } from "react";
import { App } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

export default function UpdateBar() {
  const t = useT();
  const [version, setVersion] = useState("");
  const [status, setStatus] = useState<"idle" | "busy" | "error">("idle");

  useEffect(() => {
    App.AvailableUpdate()
      .then(setVersion)
      .catch(() => {});
  }, []);

  if (!version) return null;

  const install = async () => {
    setStatus("busy");
    try {
      await App.InstallUpdate();
    } catch {
      setStatus("error");
    }
  };

  const busy = status === "busy";
  const failed = status === "error";
  return (
    <div className="flex shrink-0 items-center justify-center gap-4 border-t border-white/10 bg-neutral-900 px-4 py-2 text-sm">
      {failed ? (
        <span role="alert" className="text-red-300">
          {t("update.error")}
        </span>
      ) : (
        <span role="status" className="text-neutral-200">
          {t("update.available", { version })}
        </span>
      )}
      <Button variant="primary" onClick={install} disabled={busy}>
        {t(busy ? "update.busy" : failed ? "update.retry" : "update.install")}
      </Button>
    </div>
  );
}
