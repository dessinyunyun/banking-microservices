import { useCallback, useEffect, useState } from "react";

import { getErrorMessage } from "../../../api/error";
import { getApplications } from "../service";
import type { Application, ApplicationListRequest } from "../types";

export default function useApplications(request: ApplicationListRequest) {
  const [applications, setApplications] = useState<Application[]>([]);
  const [totalElements, setTotalElements] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);
  const { isActive, page, size, query, sortBy, sortDir } = request;

  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        const result = await getApplications(
          { isActive, page, size, query, sortBy, sortDir },
          controller.signal,
        );
        setApplications(result.contents);
        setTotalElements(result.totalElements);
        setTotalPages(result.totalPages);
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setApplications([]);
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
  }, [isActive, page, query, reloadKey, size, sortBy, sortDir]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { applications, totalElements, totalPages, loading, error, reload };
}
