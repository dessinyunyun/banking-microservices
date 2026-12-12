import { useEffect, useState, type ReactNode } from "react";
import { useLocation } from "react-router-dom";

import DataState from "../components/common/DataState";
import useSession from "./useSession";

interface RequireAuthenticatedProps {
  children: ReactNode;
}

export default function RequireAuthenticated({
  children,
}: RequireAuthenticatedProps) {
  const { status, login } = useSession();
  const location = useLocation();
  const [loginError, setLoginError] = useState<string | null>(null);

  useEffect(() => {
    if (status !== "anonymous") {
      return;
    }
    const returnPath = `${location.pathname}${location.search}${location.hash}`;
    void login(returnPath).catch((error: unknown) => {
      setLoginError(
        error instanceof Error
          ? error.message
          : "Unable to start IAM authorization.",
      );
    });
  }, [location.hash, location.pathname, location.search, login, status]);

  if (status === "loading") {
    return <DataState type="loading" message="Restoring session..." />;
  }

  if (status === "anonymous") {
    if (loginError) {
      return (
        <DataState
          type="error"
          title="Unable to sign in"
          message={loginError}
          actionLabel="Try again"
          onAction={() => {
            setLoginError(null);
            window.location.reload();
          }}
        />
      );
    }
    return <DataState type="loading" message="Redirecting to IAM..." />;
  }

  return <>{children}</>;
}
