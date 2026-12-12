import { useCallback, useEffect, useState } from "react";

import { getErrorMessage } from "../../../api/error";
import { getApplication } from "../service";
import type { Application } from "../types";

export default function useApplication(applicationId: string) {
  const [application, setApplication] = useState<Application | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        setApplication(await getApplication(applicationId, controller.signal));
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setApplication(null);
          setError(getErrorMessage(requestError));
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void load();
    return () => controller.abort();
  }, [applicationId, reloadKey]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { application, loading, error, reload };
}

