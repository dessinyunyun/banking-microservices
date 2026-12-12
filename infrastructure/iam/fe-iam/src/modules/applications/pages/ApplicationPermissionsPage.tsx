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
import ApplicationPermissionFormModal from "../components/ApplicationPermissionFormModal";
import ApplicationPermissionTable from "../components/ApplicationPermissionTable";
import useApplicationContext from "../hooks/useApplicationContext";
import useApplicationPermissions from "../hooks/useApplicationPermissions";
import { applicationPermissionPermissions } from "../permissions";
import { deleteApplicationPermission } from "../service";
import type { ApplicationPermission } from "../types";

export default function ApplicationPermissionsPage() {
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
  const [formPermission, setFormPermission] = useState<
    ApplicationPermission | "create" | null
  >(null);
  const [deletingPermission, setDeletingPermission] =
    useState<ApplicationPermission | null>(null);
  const [deleting, setDeleting] = useState(false);
  const { permissions, totalElements, totalPages, loading, error, reload } =
    useApplicationPermissions(applicationId, {
      page,
      size: pageSize,
      query: query || undefined,
      sortBy: "name",
      sortDir,
    });

  async function confirmDelete() {
    if (!deletingPermission) return;
    setDeleting(true);
    try {
      await deleteApplicationPermission(deletingPermission.id);
      toast.success("Application permission deleted successfully.");
      setDeletingPermission(null);
      if (permissions.length === 1 && page > 1) setPage(page - 1);
      else reload();
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div><h2 id="application-permissions-title" className="text-xl font-semibold text-gray-800 dark:text-white/90">Application Permissions</h2><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Permission names are exact strings; no wildcard or hierarchy is implied.</p></div>
        {hasPermission(applicationPermissionPermissions.create) && <Button size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={() => setFormPermission("create")}>Create permission</Button>}
      </header>
      <SearchTableToolbar
        search={search}
        label="Search application permissions"
        placeholder="Search exact permission name or description"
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

      <section aria-labelledby="application-permissions-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
        {loading ? (
          <DataState type="loading" message="Loading application permissions..." />
        ) : error ? (
          <DataState
            type="error"
            message={error}
            actionLabel="Try again"
            onAction={reload}
          />
        ) : permissions.length === 0 ? (
          <DataState
            type="empty"
            message={
              query
                ? "No application permissions match this search."
                : "This application has no permissions."
            }
          />
        ) : (
          <ApplicationPermissionTable
            data={permissions}
            sortDirection={sortDir}
            canEdit={hasPermission(applicationPermissionPermissions.update)}
            canDelete={hasPermission(applicationPermissionPermissions.delete)}
            onSort={() => {
              resetPage();
              setSortDir((current) => (current === "asc" ? "desc" : "asc"));
            }}
            onEdit={setFormPermission}
            onDelete={setDeletingPermission}
          />
        )}

        {!loading && !error && totalElements > 0 && (
          <TablePagination
            page={page}
            pageSize={pageSize}
            totalElements={totalElements}
            totalPages={totalPages}
            itemLabel="permissions"
            onPageChange={setPage}
            onPageSizeChange={setPageSize}
          />
        )}
      </section>

      {formPermission && (
        <ApplicationPermissionFormModal
          applicationId={applicationId}
          permission={
            formPermission === "create" ? undefined : formPermission
          }
          onClose={() => setFormPermission(null)}
          onSaved={() => {
            setFormPermission(null);
            reload();
          }}
        />
      )}
      <ConfirmDialog
        isOpen={deletingPermission !== null}
        title="Delete application permission"
        description={`Delete ${deletingPermission?.name ?? "this permission"}? Its active role assignments will be removed and are not restored automatically if the permission is recreated.`}
        confirmLabel="Delete permission"
        submitting={deleting}
        onConfirm={confirmDelete}
        onClose={() => setDeletingPermission(null)}
      />
    </>
  );
}
