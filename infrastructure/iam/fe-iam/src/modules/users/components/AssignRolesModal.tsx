import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import { getRoles } from "../../roles/service";
import { getUserRoles, replaceUserRoles } from "../service";
import type { Role } from "../../roles/types";
import type { User } from "../types";
import { getErrorMessage } from "../../../api/error";
import DataState from "../../../components/common/DataState";
import Label from "../../../components/form/Label";
import Checkbox from "../../../components/form/input/Checkbox";
import Input from "../../../components/form/input/InputField";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";
import { Modal } from "../../../components/ui/modal";

interface AssignRolesModalProps {
  user: User;
  onClose: () => void;
  onSaved: () => void;
}

function selectionKey(values: Iterable<string>) {
  return [...values].sort().join("|");
}

export default function AssignRolesModal({ user, onClose, onSaved }: AssignRolesModalProps) {
  const [roles, setRoles] = useState<Role[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [initialSelection, setInitialSelection] = useState("");
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError("");
    Promise.all([
      getRoles({ page: 1, size: 100, sortBy: "createdAt", sortDir: "asc" }, controller.signal),
      getUserRoles(user.id, controller.signal),
    ])
      .then(([roleResult, relations]) => {
        const ids = new Set(relations.map((relation) => relation.roleID));
        setRoles(roleResult.contents);
        setSelected(ids);
        setInitialSelection(selectionKey(ids));
      })
      .catch((requestError) => {
        if (!controller.signal.aborted) setError(getErrorMessage(requestError));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [reloadKey, user.id]);

  const visibleRoles = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return roles;
    return roles.filter((role) =>
      `${role.name} ${role.description}`.toLowerCase().includes(query),
    );
  }, [roles, search]);
  const dirty = selectionKey(selected) !== initialSelection;

  function toggle(roleID: string, checked: boolean) {
    setSelected((current) => {
      const next = new Set(current);
      if (checked) next.add(roleID);
      else next.delete(roleID);
      return next;
    });
    setSaveError("");
  }

  async function save() {
    setSaving(true);
    setSaveError("");
    try {
      await replaceUserRoles(user.id, [...selected]);
      toast.success(`Roles for ${user.username} updated successfully.`);
      onSaved();
    } catch (requestError) {
      setSaveError(getErrorMessage(requestError));
    } finally {
      setSaving(false);
    }
  }

  const close = () => {
    if (!saving) onClose();
  };

  return (
    <Modal isOpen onClose={close} className="m-4 max-w-[720px]">
      <div className="no-scrollbar max-h-[90vh] overflow-y-auto rounded-3xl bg-white p-5 dark:bg-gray-900 sm:p-8">
        <div className="mb-6 pr-12">
          <h2 className="text-2xl font-semibold text-gray-800 dark:text-white/90">Assign roles</h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Choose the roles assigned to <span className="font-medium text-gray-700 dark:text-gray-200">{user.username}</span>.
          </p>
        </div>

        {loading ? (
          <DataState type="loading" message="Loading role assignments..." />
        ) : error ? (
          <DataState
            type="error"
            message={error}
            actionLabel="Try again"
            onAction={() => setReloadKey((key) => key + 1)}
          />
        ) : (
          <div className="space-y-5">
            {saveError && <Alert variant="error" title="Unable to assign roles" message={saveError} />}
            <div>
              <Label htmlFor="assign-role-search">Search roles</Label>
              <Input
                id="assign-role-search"
                type="search"
                value={search}
                placeholder="Search by role name or description"
                disabled={saving}
                onChange={(event) => setSearch(event.target.value)}
              />
            </div>
            <div className="max-h-[360px] space-y-2 overflow-y-auto rounded-xl border border-gray-200 p-3 dark:border-gray-800">
              {visibleRoles.length === 0 ? (
                <p className="p-5 text-center text-sm text-gray-500 dark:text-gray-400">No roles match your search.</p>
              ) : (
                visibleRoles.map((role) => (
                  <div key={role.id} className="flex items-start gap-3 rounded-lg p-3 hover:bg-gray-50 dark:hover:bg-white/[0.03]">
                    <Checkbox
                      checked={selected.has(role.id)}
                      disabled={saving}
                      onChange={(checked) => toggle(role.id, checked)}
                    />
                    <span className="min-w-0">
                      <span className="block text-sm font-medium text-gray-800 dark:text-white/90">{role.name}</span>
                      <span className="mt-1 block text-xs text-gray-500 dark:text-gray-400">{role.description || "No description"}</span>
                    </span>
                  </div>
                ))
              )}
            </div>
            <div className="flex items-center justify-between gap-4">
              <p className="text-sm text-gray-500 dark:text-gray-400">{selected.size} role(s) selected</p>
              <div className="flex gap-3">
                <Button size="sm" variant="outline" disabled={saving} onClick={close}>Cancel</Button>
                <Button size="sm" disabled={saving || !dirty} onClick={save}>
                  {saving ? "Saving..." : "Save roles"}
                </Button>
              </div>
            </div>
          </div>
        )}
      </div>
    </Modal>
  );
}
