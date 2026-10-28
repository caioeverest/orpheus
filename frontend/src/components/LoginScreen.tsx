import { useState } from "react";
import { App, type AuthUser } from "../lib/api";
import { useT } from "../lib/i18n";
import Button from "./ui/Button";

interface Props {
  // The signed-in user, when their account still requires a password change.
  user: AuthUser | null;
  onLoggedIn: (user: AuthUser) => void;
}

const MIN_PASSWORD_LEN = 8;

export default function LoginScreen({ user, onLoggedIn }: Props) {
  const t = useT();
  const forced = user?.MustChangePassword === true;

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const submitLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      onLoggedIn(await App.Login(username.trim(), password));
    } catch {
      setError(t("login.failed"));
    } finally {
      setBusy(false);
    }
  };

  const submitChange = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (next.length < MIN_PASSWORD_LEN) {
      setError(t("login.tooShort"));
      return;
    }
    if (next !== confirm) {
      setError(t("login.mismatch"));
      return;
    }
    setBusy(true);
    try {
      await App.ChangePassword(password, next);
      if (user) onLoggedIn({ ...user, MustChangePassword: false });
    } catch {
      setError(t("login.changeFailed"));
    } finally {
      setBusy(false);
    }
  };

  const field =
    "w-full rounded-xl border border-white/10 bg-black/30 px-3 py-2 text-sm text-neutral-100 outline-none focus:border-emerald-400/60";

  return (
    <div className="flex h-full items-center justify-center p-6">
      <form
        onSubmit={forced ? submitChange : submitLogin}
        className="flex w-full max-w-sm flex-col gap-4 rounded-3xl border border-white/10 bg-neutral-900/80 p-7 shadow-2xl backdrop-blur"
      >
        <div className="flex flex-col gap-1">
          <h1 className="text-xl font-semibold tracking-tight">Orpheus</h1>
          <p className="text-xs text-neutral-400">
            {forced ? t("login.changeSubtitle") : t("login.subtitle")}
          </p>
        </div>

        {forced ? (
          <>
            <label className="flex flex-col gap-1.5 text-xs text-neutral-400">
              {t("login.currentPassword")}
              <input
                type="password"
                className={field}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
                required
              />
            </label>
            <label className="flex flex-col gap-1.5 text-xs text-neutral-400">
              {t("login.newPassword")}
              <input
                type="password"
                className={field}
                value={next}
                onChange={(e) => setNext(e.target.value)}
                autoComplete="new-password"
                required
              />
            </label>
            <label className="flex flex-col gap-1.5 text-xs text-neutral-400">
              {t("login.confirm")}
              <input
                type="password"
                className={field}
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                autoComplete="new-password"
                required
              />
            </label>
          </>
        ) : (
          <>
            <label className="flex flex-col gap-1.5 text-xs text-neutral-400">
              {t("login.username")}
              <input
                className={field}
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                autoComplete="username"
                autoFocus
                required
              />
            </label>
            <label className="flex flex-col gap-1.5 text-xs text-neutral-400">
              {t("login.password")}
              <input
                type="password"
                className={field}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
                required
              />
            </label>
          </>
        )}

        {error && <p className="text-xs text-red-300">{error}</p>}

        <Button type="submit" variant="primary" disabled={busy}>
          {forced
            ? busy
              ? t("login.changing")
              : t("login.changePassword")
            : busy
              ? t("login.signingIn")
              : t("login.signIn")}
        </Button>
      </form>
    </div>
  );
}
