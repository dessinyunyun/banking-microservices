import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { toast } from "sonner";

import ComponentCard from "../../../components/common/ComponentCard";
import DataState from "../../../components/common/DataState";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import Label from "../../../components/form/Label";
import Checkbox from "../../../components/form/input/Checkbox";
import Input from "../../../components/form/input/InputField";
import Alert from "../../../components/ui/alert/Alert";
import Badge from "../../../components/ui/badge/Badge";
import Button from "../../../components/ui/button/Button";
import useRoleById from "../hooks/useRoleById";
import { getPermissions } from "../../permissions/service";
import {
  getRolePermissions,
  replaceRolePermissions,
} from "../service";
import type { Permission } from "../../permissions/types";
import { getErrorMessage } from "../../../api/error";

function selectionKey(values: Iterable<string>) {
  return [...values].sort().join("|");
}

type ModuleBadgeColor = "primary" | "info" | "success" | "warning";

interface ModuleStyle {
  accent: string;
  badge: ModuleBadgeColor;
  header: string;
}

function getModuleStyle(module: string): ModuleStyle {
  switch (module.toLowerCase()) {
    case "user":
      return {
        accent: "bg-brand-500",
        badge: "primary",
        header: "bg-brand-50/70 dark:bg-brand-500/10",
      };
    case "role":
      return {
        accent: "bg-blue-light-500",
        badge: "info",
        header: "bg-blue-light-50/70 dark:bg-blue-light-500/10",
      };
    case "permission":
      return {
        accent: "bg-success-500",
        badge: "success",
        header: "bg-success-50/70 dark:bg-success-500/10",
      };
    default:
      return {
        accent: "bg-warning-500",
        badge: "warning",
        header: "bg-warning-50/70 dark:bg-warning-500/10",
      };
  }
}

function formatModuleName(module: string) {
  return module
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (character) => character.toUpperCase());
}

export default function RolePermissionAssignmentPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { role, loading: roleLoading, error: roleError } = useRoleById(id);
  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [initialSelection, setInitialSelection] = useState("");
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!role) return;

    const controller = new AbortController();
    setLoading(true);
    setError("");
    Promise.all([
      getPermissions(
        { page: 1, size: 100, sortBy: "createdAt", sortDir: "asc" },
        controller.signal,
      ),
      getRolePermissions(role.id, controller.signal),
    ])
      .then(([permissionResult, relations]) => {
        const ids = new Set(relations.map((relation) => relation.permissionID));
        setPermissions(permissionResult.contents);
        setSelected(ids);
        setInitialSelection(selectionKey(ids));
      })
      .catch((requestError) => {
        if (!controller.signal.aborted) {
          setError(getErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, [reloadKey, role]);

  const groupedPermissions = useMemo(() => {
    const query = search.trim().toLowerCase();
    const visiblePermissions = query
      ? permissions.filter((permission) =>
          `${permission.name} ${permission.module} ${permission.description}`
            .toLowerCase()
            .includes(query),
        )
      : permissions;

    return visiblePermissions.reduce<Record<string, Permission[]>>(
      (groups, permission) => {
        const module = permission.module || "Other";
        (groups[module] ??= []).push(permission);
        return groups;
      },
      {},
    );
  }, [permissions, search]);

  const dirty = selectionKey(selected) !== initialSelection;
  const backPath = role ? `/roles/${role.id}` : "/roles";

  function toggle(permissionID: string, checked: boolean) {
    setSelected((current) => {
      const next = new Set(current);
      if (checked) next.add(permissionID);
      else next.delete(permissionID);
      return next;
    });
    setSaveError("");
  }

  async function save() {
    if (!role) return;

    setSaving(true);
    setSaveError("");
    try {
      await replaceRolePermissions(role.id, [...selected]);
      toast.success(`Permissions for ${role.name} updated successfully.`);
      navigate(`/roles/${role.id}`, { replace: true });
    } catch (requestError) {
      setSaveError(getErrorMessage(requestError));
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      <PageMeta
        title="Assign Permissions"
        description="Manage permissions assigned to a role"
      />
      <PageBreadcrumb
        pageTitle="Assign Permissions"
        backLabel={role ? "Back to role detail" : "Back to roles"}
        onBack={() => navigate(backPath)}
      />

      {roleLoading ? (
        <DataState type="loading" message="Loading role..." />
      ) : roleError || !role ? (
        <DataState
          type="error"
          title="Unable to load role"
          message={roleError || "Role was not found."}
          actionLabel="Back to roles"
          onAction={() => navigate("/roles")}
        />
      ) : (
        <ComponentCard
          title="Assign Permissions"
          desc={`Choose the permissions granted through ${role.name}.`}
        >
          {loading ? (
            <DataState
              type="loading"
              message="Loading permission assignments..."
            />
          ) : error ? (
            <DataState
              type="error"
              message={error}
              actionLabel="Try again"
              onAction={() => setReloadKey((key) => key + 1)}
            />
          ) : (
            <div className="space-y-5">
              {saveError && (
                <Alert
                  variant="error"
                  title="Unable to assign permissions"
                  message={saveError}
                />
              )}

              <div>
                <Label htmlFor="assign-permission-search">
                  Search permissions
                </Label>
                <Input
                  id="assign-permission-search"
                  type="search"
                  value={search}
                  placeholder="Search by name, module, or description"
                  disabled={saving}
                  onChange={(event) => setSearch(event.target.value)}
                />
              </div>

              <div className="max-h-[600px] space-y-4 overflow-y-auto pr-1">
                {Object.keys(groupedPermissions).length === 0 ? (
                  <p className="p-5 text-center text-sm text-gray-500 dark:text-gray-400">
                    No permissions match your search.
                  </p>
                ) : (
                  Object.entries(groupedPermissions)
                    .sort(([left], [right]) => left.localeCompare(right))
                    .map(([module, items]) => {
                      const moduleStyle = getModuleStyle(module);
                      const selectedInModule = items.filter((permission) =>
                        selected.has(permission.id),
                      ).length;

                      return (
                        <section
                          key={module}
                          className="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-white/[0.02]"
                        >
                          <div
                            className={`flex items-center justify-between gap-3 border-b border-gray-200 px-4 py-3 dark:border-gray-800 ${moduleStyle.header}`}
                          >
                            <div className="flex items-center gap-3">
                              <span
                                className={`h-7 w-1 rounded-full ${moduleStyle.accent}`}
                                aria-hidden="true"
                              />
                              <div>
                                <h2 className="text-sm font-semibold text-gray-800 dark:text-white/90">
                                  {formatModuleName(module)} Module
                                </h2>
                                <p className="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                                  {items.length} permission(s)
                                </p>
                              </div>
                            </div>
                            <Badge size="sm" color={moduleStyle.badge}>
                              {selectedInModule}/{items.length} selected
                            </Badge>
                          </div>

                          <div className="grid grid-cols-1 gap-2 p-3 lg:grid-cols-2">
                            {items.map((permission) => {
                              const isSelected = selected.has(permission.id);

                              return (
                                <div
                                  key={permission.id}
                                  className={`flex items-start gap-3 rounded-lg border p-3 transition-colors ${
                                    isSelected
                                      ? "border-brand-200 bg-brand-50/60 dark:border-brand-500/30 dark:bg-brand-500/10"
                                      : "border-transparent bg-gray-50/70 hover:border-gray-200 hover:bg-gray-50 dark:bg-white/[0.02] dark:hover:border-gray-700 dark:hover:bg-white/[0.04]"
                                  }`}
                                >
                                  <Checkbox
                                    checked={isSelected}
                                    disabled={saving}
                                    onChange={(checked) =>
                                      toggle(permission.id, checked)
                                    }
                                  />
                                  <span className="min-w-0">
                                    <span className="block text-sm font-medium text-gray-800 dark:text-white/90">
                                      {permission.name}
                                    </span>
                                    <span className="mt-1 block text-xs leading-5 text-gray-500 dark:text-gray-400">
                                      {permission.description || "No description"}
                                    </span>
                                  </span>
                                </div>
                              );
                            })}
                          </div>
                        </section>
                      );
                    })
                )}
              </div>

              <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <p className="text-sm text-gray-500 dark:text-gray-400">
                  {selected.size} permission(s) selected
                </p>
                <div className="flex justify-end gap-3">
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={saving}
                    onClick={() => navigate(backPath)}
                  >
                    Cancel
                  </Button>
                  <Button
                    size="sm"
                    disabled={saving || !dirty}
                    onClick={save}
                  >
                    {saving ? "Saving..." : "Save permissions"}
                  </Button>
                </div>
              </div>
            </div>
          )}
        </ComponentCard>
      )}
    </>
  );
}
