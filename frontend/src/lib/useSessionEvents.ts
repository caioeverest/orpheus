import { useEffect } from "react";
import { Events } from "@wailsio/runtime";

export function useSessionEvents(onChange: () => void): void {
  useEffect(() => {
    const off = [
      Events.On("queue:changed", () => onChange()),
      Events.On("session:changed", () => onChange()),
    ];
    return () => off.forEach((fn) => fn());
  }, [onChange]);
}
