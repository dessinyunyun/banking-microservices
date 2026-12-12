import { useCallback, useEffect, useState } from "react";

import { getRoles } from "../service";
import type { Role, RoleListRequest } from "../types";
import { getErrorMessage } from "../../../api/error";

export default function useRoleList(request: RoleListRequest) {
  const [roles, setRoles] = useState<Role[]>([]);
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
        const result = await getRoles(
          { page, size, query, sortBy, sortDir },
          controller.signal,
        );
        setRoles(result.contents);
        setTotalElements(result.totalElements);
        setTotalPages(result.totalPages);
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setRoles([]);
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
  return { roles, totalElements, totalPages, loading, error, reload };
}
