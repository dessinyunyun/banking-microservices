import { useCallback, useEffect, useState } from "react";

import { getUserById } from "../service";
import type { User } from "../types";
import { getErrorMessage } from "../../../api/error";

export default function useUserById(id?: string) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!id) {
      setError("User ID is missing.");
      setLoading(false);
      return;
    }

    const userId = id;
    const controller = new AbortController();

    async function loadUser() {
      setLoading(true);
      setError("");

      try {
        setUser(await getUserById(userId, controller.signal));
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setUser(null);
          setError(getErrorMessage(requestError));
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void loadUser();
    return () => controller.abort();
  }, [id, reloadKey]);

  const reload = useCallback(() => setReloadKey((key) => key + 1), []);
  return { user, loading, error, reload };
}
