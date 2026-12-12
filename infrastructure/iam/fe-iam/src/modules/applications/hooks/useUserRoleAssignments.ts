import { useCallback, useEffect, useState } from "react";

import { getErrorMessage } from "../../../api/error";
import { getUserRoleAssignments } from "../service";
import type { AuthorizationListRequest, UserRoleAssignment } from "../types";

export default function useUserRoleAssignments(
  applicationId: string,
  request: AuthorizationListRequest,
) {
  const [assignments, setAssignments] = useState<UserRoleAssignment[]>([]);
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
        const result = await getUserRoleAssignments(
          applicationId,
          { page, size, query, sortBy, sortDir },
          controller.signal,
        );
        setAssignments(result.contents);
        setTotalElements(result.totalElements);
        setTotalPages(result.totalPages);
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setAssignments([]);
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
  }, [applicationId, page, query, reloadKey, size, sortBy, sortDir]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { assignments, totalElements, totalPages, loading, error, reload };
}
