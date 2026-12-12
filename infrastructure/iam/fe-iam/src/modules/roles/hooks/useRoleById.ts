import { useCallback, useEffect, useState } from "react";

import { getRoleById } from "../service";
import type { Role } from "../types";
import { getErrorMessage } from "../../../api/error";

export default function useRoleById(id?: string) {
  const [role, setRole] = useState<Role | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!id) {
      setError("Role ID is missing.");
      setLoading(false);
      return;
    }
    const controller = new AbortController();
    setLoading(true);
    setError("");
    getRoleById(id, controller.signal)
      .then(setRole)
      .catch((requestError) => {
        if (!controller.signal.aborted) {
          setRole(null);
          setError(getErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [id, reloadKey]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { role, loading, error, reload };
}
