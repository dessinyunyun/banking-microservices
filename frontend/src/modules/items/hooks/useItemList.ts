import { useCallback, useEffect, useState } from "react";
import { getErrorMessage } from "../../../api/error";
import type { PaginatedResponse } from "../../../api/types";
import { getItems } from "../service";
import type { Item } from "../types";
export default function useItemList(page: number, size: number) {
  const [result, setResult] = useState<PaginatedResponse<Item> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);
  const reload = useCallback(() => setRevision(value => value + 1), []);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setError(""); setResult(null);
    getItems(page, size, controller.signal)
      .then(value => { if (!controller.signal.aborted) setResult(value); })
      .catch(error => { if (!controller.signal.aborted) setError(getErrorMessage(error)); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [page, size, revision]);
  return { result, loading, error, reload };
}
