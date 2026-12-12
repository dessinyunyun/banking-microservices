import { useState } from "react";
import { toast } from "sonner";

import { getErrorMessage } from "../../../api/error";
import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import SearchTableToolbar from "../../../components/tables/SearchTableToolbar";
import TablePagination from "../../../components/tables/TablePagination";
import Button from "../../../components/ui/button/Button";
import usePagination from "../../../hooks/usePagination";
import usePermission from "../../../hooks/usePermission";
import { PlusIcon } from "../../../icons";
import ApplicationRoleFormModal from "../components/ApplicationRoleFormModal";
import ApplicationRoleTable from "../components/ApplicationRoleTable";
import RolePermissionModal from "../components/RolePermissionModal";
import useApplicationContext from "../hooks/useApplicationContext";
import useApplicationRoles from "../hooks/useApplicationRoles";
import {
  applicationAuthorizationPermissions,
  applicationPermissionPermissions,
  applicationRolePermissions,
} from "../permissions";
import { deleteApplicationRole } from "../service";
import type { ApplicationRole } from "../types";

export default function ApplicationRolesPage() {
  const { application } = useApplicationContext();
  const applicationId = application.id;
  const { hasPermission } = usePermission();
  const {
    page,
    pageSize,
    setPage,
    setPageSize,
    resetPage,
    resetPagination,
  } = usePagination();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [sortDir, setSortDir] = useState<"asc" | "desc">("asc");
  const [formRole, setFormRole] = useState<ApplicationRole | "create" | null>(
    null,
  );
  const [permissionRole, setPermissionRole] = useState<ApplicationRole | null>(
    null,
  );
  const [deletingRole, setDeletingRole] = useState<ApplicationRole | null>(null);
  const [deleting, setDeleting] = useState(false);
  const { roles, totalElements, totalPages, loading, error, reload } =
    useApplicationRoles(applicationId, {
      page,
      size: pageSize,
      query: query || undefined,
      sortBy: "name",
      sortDir,
    });

  async function confirmDelete() {
    if (!deletingRole) return;
    setDeleting(true);
    try {
      await deleteApplicationRole(deletingRole.id);
      toast.success("Application role deleted successfully.");
      setDeletingRole(null);
      if (roles.length === 1 && page > 1) setPage(page - 1);
      else reload();
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  const canManagePermissions =
    hasPermission(applicationAuthorizationPermissions.assign) &&
    hasPermission(applicationPermissionPermissions.read);

  return (
    <>
      <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div><h2 id="application-roles-title" className="text-xl font-semibold text-gray-800 dark:text-white/90">Application Roles</h2><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Roles and their permissions are scoped to this application only.</p></div>
        {hasPermission(applicationRolePermissions.create) && <Button size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={() => setFormRole("create")}>Create role</Button>}
      </header>
      <SearchTableToolbar
        search={search}
        label="Search application roles"
        placeholder="Search role name or description"
        disabled={loading}
        onSearchChange={setSearch}
        onApply={() => {
          resetPage();
          setQuery(search.trim());
        }}
        onReset={() => {
          setSearch("");
          setQuery("");
          setSortDir("asc");
          resetPagination();
        }}
      />

      <section aria-labelledby="application-roles-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
        {loading ? (
          <DataState type="loading" message="Loading application roles..." />
        ) : error ? (
          <DataState
            type="error"
            message={error}
            actionLabel="Try again"
            onAction={reload}
          />
        ) : roles.length === 0 ? (
          <DataState
            type="empty"
            message={
              query
                ? "No application roles match this search."
                : "This application has no roles."
            }
          />
        ) : (
          <ApplicationRoleTable
            data={roles}
            sortDirection={sortDir}
            canEdit={hasPermission(applicationRolePermissions.update)}
            canDelete={hasPermission(applicationRolePermissions.delete)}
            canAssignPermissions={canManagePermissions}
            onSort={() => {
              resetPage();
              setSortDir((current) => (current === "asc" ? "desc" : "asc"));
            }}
            onEdit={setFormRole}
            onDelete={setDeletingRole}
            onManagePermissions={setPermissionRole}
          />
        )}

        {!loading && !error && totalElements > 0 && (
          <TablePagination
            page={page}
            pageSize={pageSize}
            totalElements={totalElements}
            totalPages={totalPages}
            itemLabel="roles"
            onPageChange={setPage}
            onPageSizeChange={setPageSize}
          />
        )}
      </section>

      {formRole && (
        <ApplicationRoleFormModal
          applicationId={applicationId}
          role={formRole === "create" ? undefined : formRole}
          onClose={() => setFormRole(null)}
          onSaved={() => {
            setFormRole(null);
            reload();
          }}
        />
      )}
      {permissionRole && (
        <RolePermissionModal
          applicationId={applicationId}
          role={permissionRole}
          onClose={() => setPermissionRole(null)}
          onChanged={reload}
        />
      )}
      <ConfirmDialog
        isOpen={deletingRole !== null}
        title="Delete application role"
        description={`Delete ${deletingRole?.name ?? "this role"}? Its active permission and user assignments will be removed and are not restored automatically if the role is recreated.`}
        confirmLabel="Delete role"
        submitting={deleting}
        onConfirm={confirmDelete}
        onClose={() => setDeletingRole(null)}
      />
    </>
  );
}
