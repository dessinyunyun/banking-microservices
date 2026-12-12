import { useCallback, useEffect, useState } from "react";

import { getPermissions } from "../service";
import type {
  Permission,
  PermissionListRequest,
} from "../types";
import { getErrorMessage } from "../../../api/error";

export default function usePermissionList(request: PermissionListRequest) {
  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [totalElements, setTotalElements] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);
  const { page, size, query, sortBy, sortDir } = request;

  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        const result = await getPermissions(
          { page, size, query, sortBy, sortDir },
          controller.signal,
        );
        setPermissions(result.contents);
        setTotalElements(result.totalElements);
        setTotalPages(result.totalPages);
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setPermissions([]);
          setTotalElements(0);
          setTotalPages(0);
          setError(getErrorMessage(requestError));
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void load();
    return () => controller.abort();
  }, [page, query, reloadKey, size, sortBy, sortDir]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return {
    permissions,
    totalElements,
    totalPages,
    loading,
    error,
    reload,
  };
}
