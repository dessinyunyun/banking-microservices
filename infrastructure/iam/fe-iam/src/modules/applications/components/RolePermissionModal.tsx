import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import { getErrorMessage } from "../../../api/error";
import DataState from "../../../components/common/DataState";
import Label from "../../../components/form/Label";
import Checkbox from "../../../components/form/input/Checkbox";
import Input from "../../../components/form/input/InputField";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";
import { Modal } from "../../../components/ui/modal";
import {
  assignRolePermission,
  getAllApplicationPermissions,
  getAllRolePermissions,
  removeRolePermission,
} from "../service";
import type { ApplicationPermission, ApplicationRole } from "../types";

interface RolePermissionModalProps {
  applicationId: string;
  role: ApplicationRole;
  onClose: () => void;
  onChanged: () => void;
}

export default function RolePermissionModal({
  applicationId,
  role,
  onClose,
  onChanged,
}: RolePermissionModalProps) {
  const [permissions, setPermissions] = useState<ApplicationPermission[]>([]);
  const [assignedIds, setAssignedIds] = useState<Set<string>>(new Set());
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [mutationError, setMutationError] = useState("");
  const [pendingPermissionId, setPendingPermissionId] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      setLoading(true);
      setError("");
      try {
        const [available, assigned] = await Promise.all([
          getAllApplicationPermissions(applicationId, controller.signal),
          getAllRolePermissions(role.id, controller.signal),
        ]);
        setPermissions(available);
        setAssignedIds(
          new Set(assigned.map((assignment) => assignment.permissionId)),
        );
      } catch (requestError) {
        if (!controller.signal.aborted) setError(getErrorMessage(requestError));
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => controller.abort();
  }, [applicationId, role.id]);

  const filteredPermissions = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return permissions;
    return permissions.filter(
      (permission) =>
        permission.name.toLowerCase().includes(query) ||
        permission.description.toLowerCase().includes(query),
    );
  }, [permissions, search]);

  async function toggle(permissionId: string, shouldAssign: boolean) {
    setPendingPermissionId(permissionId);
    setMutationError("");
    try {
      if (shouldAssign) await assignRolePermission(role.id, permissionId);
      else await removeRolePermission(role.id, permissionId);

      setAssignedIds((current) => {
        const next = new Set(current);
        if (shouldAssign) next.add(permissionId);
        else next.delete(permissionId);
        return next;
      });
      onChanged();
      toast.success(
        shouldAssign ? "Permission assigned." : "Permission removed.",
      );
    } catch (requestError) {
      setMutationError(getErrorMessage(requestError));
    } finally {
      setPendingPermissionId("");
    }
  }

  function close() {
    if (!pendingPermissionId) onClose();
  }

  return (
    <Modal isOpen onClose={close} className="m-4 max-w-[820px]">
      <div className="no-scrollbar max-h-[90vh] overflow-y-auto rounded-3xl bg-white p-5 dark:bg-gray-900 sm:p-8">
        <div className="mb-7 pr-12">
          <h2 className="text-2xl font-semibold text-gray-800 dark:text-white/90">
            Permissions for {role.name}
          </h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Each checkbox uses the backend's explicit assign or remove endpoint.
          </p>
        </div>

        {loading ? (
          <DataState type="loading" message="Loading role permissions..." />
        ) : error ? (
          <DataState type="error" message={error} />
        ) : (
          <div className="space-y-5">
            {mutationError && (
              <Alert
                variant="error"
                title="Permission assignment failed"
                message={mutationError}
              />
            )}
            <div>
              <Label htmlFor="role-permission-search">Search permissions</Label>
              <Input
                id="role-permission-search"
                type="search"
                value={search}
                placeholder="Search exact permission names"
                disabled={Boolean(pendingPermissionId)}
                onChange={(event) => setSearch(event.target.value)}
              />
            </div>

            {permissions.length === 0 ? (
              <DataState
                type="empty"
                message="This application has no permissions to assign."
              />
            ) : filteredPermissions.length === 0 ? (
              <DataState
                type="empty"
                message="No application permissions match this search."
              />
            ) : (
              <div className="divide-y divide-gray-100 overflow-hidden rounded-xl border border-gray-200 dark:divide-gray-800 dark:border-gray-800">
                {filteredPermissions.map((permission) => (
                  <div
                    key={permission.id}
                    className="flex items-start gap-3 px-4 py-4 dark:bg-white/[0.02]"
                  >
                    <Checkbox
                      checked={assignedIds.has(permission.id)}
                      disabled={
                        Boolean(pendingPermissionId) || !permission.isActive
                      }
                      onChange={(checked) => void toggle(permission.id, checked)}
                    />
                    <div className="min-w-0 flex-1">
                      <p className="font-mono text-sm font-medium text-gray-800 dark:text-white/90">
                        {permission.name}
                      </p>
                      <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {permission.description || "No description"}
                        {!permission.isActive && " (inactive)"}
                      </p>
                    </div>
                    {pendingPermissionId === permission.id && (
                      <span className="text-xs text-gray-500 dark:text-gray-400">
                        Saving...
                      </span>
                    )}
                  </div>
                ))}
              </div>
            )}

            <div className="flex items-center justify-between gap-4">
              <p className="text-sm text-gray-500 dark:text-gray-400">
                {assignedIds.size} permission(s) assigned
              </p>
              <Button
                size="sm"
                variant="outline"
                disabled={Boolean(pendingPermissionId)}
                onClick={close}
              >
                Done
              </Button>
            </div>
          </div>
        )}
      </div>
    </Modal>
  );
}
