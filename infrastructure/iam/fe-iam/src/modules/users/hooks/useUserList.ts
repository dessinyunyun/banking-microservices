import { useCallback, useEffect, useState } from "react";

import { getUsers } from "../service";
import type { User, UserListRequest } from "../types";
import { getErrorMessage } from "../../../api/error";

export default function useUserList(request: UserListRequest) {
  const [users, setUsers] = useState<User[]>([]);
  const [totalElements, setTotalElements] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  const {
    page,
    size,
    query,
    createdFrom,
    createdTo,
    sortBy,
    sortDir,
  } = request;

  useEffect(() => {
    const controller = new AbortController();

    async function loadUsers() {
      setLoading(true);
      setError("");

      try {
        const result = await getUsers(
          { page, size, query, createdFrom, createdTo, sortBy, sortDir },
          controller.signal,
        );

        setUsers(result.contents);
        setTotalElements(result.totalElements);
        setTotalPages(result.totalPages);
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setUsers([]);
          setTotalElements(0);
          setTotalPages(0);
          setError(getErrorMessage(requestError));
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void loadUsers();
    return () => controller.abort();
  }, [
    createdFrom,
    createdTo,
    page,
    query,
    reloadKey,
    size,
    sortBy,
    sortDir,
  ]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);

  return { users, totalElements, totalPages, loading, error, reload };
}
