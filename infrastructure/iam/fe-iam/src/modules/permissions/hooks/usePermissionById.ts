import { useCallback, useEffect, useState } from "react";

import { getPermissionById } from "../service";
import type { Permission } from "../types";
import { getErrorMessage } from "../../../api/error";

export default function usePermissionById(id?: string) {
  const [permission, setPermission] = useState<Permission | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!id) {
      setError("Permission ID is missing.");
      setLoading(false);
      return;
    }
    const controller = new AbortController();
    setLoading(true);
    setError("");
    getPermissionById(id, controller.signal)
      .then(setPermission)
      .catch((requestError) => {
        if (!controller.signal.aborted) {
          setPermission(null);
          setError(getErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [id, reloadKey]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { permission, loading, error, reload };
}
