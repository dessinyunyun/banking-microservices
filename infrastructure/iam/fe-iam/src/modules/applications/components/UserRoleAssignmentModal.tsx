import { useCallback, useEffect, useState, type FormEvent } from "react";
import { toast } from "sonner";

import {
  normalizeApiError,
  type NormalizedApiError,
} from "../../../api/error";
import DataState from "../../../components/common/DataState";
import Label from "../../../components/form/Label";
import Input from "../../../components/form/input/InputField";
import Select from "../../../components/form/Select";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";
import { Modal } from "../../../components/ui/modal";
import { getUsers } from "../../users/service";
import type { User } from "../../users/types";
import { assignUserRole, getAllApplicationRoles } from "../service";
import type { ApplicationRole } from "../types";

interface UserRoleAssignmentModalProps {
  applicationId: string;
  onClose: () => void;
  onSaved: () => void;
}

export default function UserRoleAssignmentModal({
  applicationId,
  onClose,
  onSaved,
}: UserRoleAssignmentModalProps) {
  const [roles, setRoles] = useState<ApplicationRole[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [search, setSearch] = useState("");
  const [selectedUserId, setSelectedUserId] = useState("");
  const [selectedRoleId, setSelectedRoleId] = useState("");
  const [loadingRoles, setLoadingRoles] = useState(true);
  const [loadingUsers, setLoadingUsers] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [apiError, setApiError] = useState<NormalizedApiError | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const loadUsers = useCallback(async (query: string, signal?: AbortSignal) => {
    setLoadingUsers(true);
    setLoadError("");
    try {
      const result = await getUsers(
        {
          page: 1,
          size: 20,
          query: query.trim() || undefined,
          sortBy: "createdAt",
          sortDir: "desc",
        },
        signal,
      );
      setUsers(result.contents);
      setSelectedUserId((current) =>
        result.contents.some((user) => user.id === current) ? current : "",
      );
    } catch (requestError) {
      if (!signal?.aborted) {
        setUsers([]);
        setLoadError(normalizeApiError(requestError).message);
      }
    } finally {
      if (!signal?.aborted) setLoadingUsers(false);
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      setLoadingRoles(true);
      setLoadError("");
      try {
        const result = await getAllApplicationRoles(
          applicationId,
          controller.signal,
        );
        setRoles(result.filter((role) => role.isActive));
      } catch (requestError) {
        if (!controller.signal.aborted) {
          setLoadError(normalizeApiError(requestError).message);
        }
      } finally {
        if (!controller.signal.aborted) setLoadingRoles(false);
      }
    }
    void load();
    void loadUsers("", controller.signal);
    return () => controller.abort();
  }, [applicationId, loadUsers]);

  function handleUserSearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void loadUsers(search);
  }

  async function handleSubmit() {
    if (!selectedUserId || !selectedRoleId) return;
    setSubmitting(true);
    setApiError(null);
    try {
      await assignUserRole(applicationId, selectedUserId, selectedRoleId);
      toast.success("Application role assigned to user.");
      onSaved();
    } catch (requestError) {
      setApiError(normalizeApiError(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  function close() {
    if (!submitting) onClose();
  }

  const loading = loadingRoles || loadingUsers;
  return (
    <Modal isOpen onClose={close} className="m-4 max-w-[720px]">
      <div className="no-scrollbar max-h-[90vh] overflow-y-auto rounded-3xl bg-white p-5 dark:bg-gray-900 sm:p-8">
        <div className="mb-7 pr-12">
          <h2 className="text-2xl font-semibold text-gray-800 dark:text-white/90">
            Assign user to application role
          </h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Search IAM users and select an active role owned by this application.
          </p>
        </div>

        {loadError ? (
          <DataState type="error" message={loadError} />
        ) : (
          <div className="space-y-6">
            {apiError && (
              <Alert
                variant="error"
                title="Unable to assign application role"
                message={apiError.message}
              />
            )}

            <form className="space-y-3" onSubmit={handleUserSearch}>
              <Label htmlFor="application-user-search">Search IAM users</Label>
              <div className="flex flex-col gap-3 sm:flex-row">
                <div className="flex-1">
                  <Input
                    id="application-user-search"
                    type="search"
                    value={search}
                    placeholder="Search by username or email"
                    disabled={loadingUsers || submitting}
                    onChange={(event) => setSearch(event.target.value)}
                  />
                </div>
                <Button
                  type="submit"
                  size="sm"
                  disabled={loadingUsers || submitting}
                >
                  {loadingUsers ? "Searching..." : "Search"}
                </Button>
              </div>
            </form>

            <div>
              <Label htmlFor="application-user">User</Label>
              <Select
                id="application-user"
                value={selectedUserId}
                placeholder={users.length ? "Select a user" : "No users found"}
                disabled={loading || submitting || users.length === 0}
                options={users.map((user) => ({
                  value: user.id,
                  label: `${user.username} (${user.email})`,
                }))}
                onChange={setSelectedUserId}
              />
            </div>

            <div>
              <Label htmlFor="application-role">Application role</Label>
              <Select
                id="application-role"
                value={selectedRoleId}
                placeholder={
                  roles.length ? "Select an application role" : "No active roles"
                }
                disabled={loading || submitting || roles.length === 0}
                options={roles.map((role) => ({
                  value: role.id,
                  label: role.name,
                }))}
                onChange={setSelectedRoleId}
              />
            </div>

            <div className="flex justify-end gap-3">
              <Button
                size="sm"
                variant="outline"
                disabled={submitting}
                onClick={close}
              >
                Cancel
              </Button>
              <Button
                size="sm"
                disabled={submitting || !selectedUserId || !selectedRoleId}
                onClick={() => void handleSubmit()}
              >
                {submitting ? "Assigning..." : "Assign role"}
              </Button>
            </div>
          </div>
        )}
      </div>
    </Modal>
  );
}
