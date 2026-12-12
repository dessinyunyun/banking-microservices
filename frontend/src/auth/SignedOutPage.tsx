import { useEffect, useState } from "react";

import Button from "../components/ui/button/Button";
import { getSession, login, logoutFromIAM, logoutLocal } from "./oidc";

export default function SignedOutPage() {
  const [idTokenHint] = useState(() => getSession()?.idToken ?? null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState<"login" | "iam-logout" | null>(null);

  useEffect(() => {
    logoutLocal();
  }, []);

  const signInAgain = async () => {
    setError(null);
    setPending("login");
    try {
      await login();
    } catch (cause) {
      setPending(null);
      setError(cause instanceof Error ? cause.message : "Unable to start sign in.");
    }
  };

  const signOutFromIAM = async () => {
    if (!idTokenHint) {
      return;
    }
    setError(null);
    setPending("iam-logout");
    try {
      await logoutFromIAM(idTokenHint);
    } catch (cause) {
      setPending(null);
      setError(cause instanceof Error ? cause.message : "Unable to sign out from IAM.");
    }
  };

  return (
    <main className="mx-auto flex min-h-screen max-w-xl items-center p-6">
      <section className="w-full rounded-xl border border-gray-200 bg-white p-8 text-center dark:border-gray-800 dark:bg-white/[0.03]">
        <h1 className="text-xl font-semibold text-gray-900 dark:text-white">
          Signed out
        </h1>
        <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Your local application session has been cleared. Your separate central
          IAM session may still be active.
        </p>
        <div className="mt-6 flex flex-col justify-center gap-3 sm:flex-row">
          <Button disabled={pending !== null} onClick={() => void signInAgain()}>
            Sign in again
          </Button>
          <Button
            variant="outline"
            disabled={!idTokenHint || pending !== null}
            onClick={() => void signOutFromIAM()}
          >
            Sign out from IAM
          </Button>
        </div>
        {!idTokenHint && (
          <p className="mt-3 text-xs text-gray-500 dark:text-gray-400">
            IAM sign-out requires the ID token from the session that just ended.
          </p>
        )}
        {error && <p className="mt-3 text-sm text-error-500">{error}</p>}
      </section>
    </main>
  );
}
