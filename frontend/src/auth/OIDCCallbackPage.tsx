import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import DataState from "../components/common/DataState";
import { handleCallback } from "./oidc";

export default function OIDCCallbackPage() {
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    void handleCallback()
      .then((result) => navigate(result.returnPath, { replace: true }))
      .catch((reason: unknown) => {
        setError(
          reason instanceof Error
            ? reason.message
            : "Unable to complete IAM authorization.",
        );
      });
  }, [navigate]);

  if (error) {
    return (
      <main className="mx-auto max-w-xl p-6">
        <DataState
          type="error"
          title="Sign-in failed"
          message={error}
          actionLabel="Start again"
          onAction={() => navigate("/", { replace: true })}
        />
      </main>
    );
  }

  return (
    <main className="mx-auto max-w-xl p-6">
      <DataState type="loading" message="Completing IAM sign-in..." />
    </main>
  );
}
