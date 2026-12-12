import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import PermissionFormModal from "../components/PermissionFormModal";
import PermissionTable from "../components/PermissionTable";
import SearchTableToolbar from "../../../components/tables/SearchTableToolbar";
import TablePagination from "../../../components/tables/TablePagination";
import Button from "../../../components/ui/button/Button";
import { PERMISSIONS } from "../../../config/access";
import usePagination from "../../../hooks/usePagination";
import usePermission from "../../../hooks/usePermission";
import usePermissionList from "../hooks/usePermissionList";
import { PlusIcon } from "../../../icons";
import { deletePermission } from "../service";
import type { Permission, PermissionSortField } from "../types";
import { getErrorMessage } from "../../../api/error";

interface SortState { by: PermissionSortField; direction: "asc" | "desc" }
const initialSort: SortState = { by: "createdAt", direction: "desc" };

export default function PermissionListPage() {
  const navigate = useNavigate();
  const { can } = usePermission();
  const { page, pageSize, setPage, setPageSize, resetPage, resetPagination } = usePagination();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortState>(initialSort);
  const [formPermission, setFormPermission] = useState<Permission | "create" | null>(null);
  const [deletingPermission, setDeletingPermission] = useState<Permission | null>(null);
  const [deleting, setDeleting] = useState(false);
  const { permissions, totalElements, totalPages, loading, error, reload } = usePermissionList({
    page,
    size: pageSize,
    query: query || undefined,
    sortBy: sort.by,
    sortDir: sort.direction,
  });

  function handleSort(column: PermissionSortField) {
    resetPage();
    setSort((current) => ({ by: column, direction: column === current.by && current.direction === "asc" ? "desc" : "asc" }));
  }

  async function confirmDelete() {
    if (!deletingPermission) return;
    setDeleting(true);
    try {
      await deletePermission(deletingPermission.id);
      toast.success("Permission deleted successfully.");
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
      <PageMeta title="Permissions" description="Manage IAM permission definitions." />
      <PageBreadcrumb pageTitle="Permissions" />
      <div className="space-y-5 sm:space-y-6">
        <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div><h1 id="permissions-title" className="text-2xl font-semibold text-gray-800 dark:text-white/90">Permissions</h1><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage IAM permission definitions.</p></div>
          {can(PERMISSIONS.PERMISSION_CREATE) && <Button size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={() => setFormPermission("create")}>Add permission</Button>}
        </header>
        <SearchTableToolbar
          search={search}
          label="Search permissions"
          placeholder="Search by permission name or module"
          disabled={loading}
          onSearchChange={setSearch}
          onApply={() => {
            resetPage();
            setQuery(search.trim());
          }}
          onReset={() => {
            setSearch("");
            setQuery("");
            setSort(initialSort);
            resetPagination();
          }}
        />
        <section aria-labelledby="permissions-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
          {loading ? (
            <DataState type="loading" message="Loading permissions..." />
          ) : error ? (
            <DataState type="error" message={error} actionLabel="Try again" onAction={reload} />
          ) : permissions.length === 0 ? (
            <DataState type="empty" message="No permissions found." />
          ) : (
            <PermissionTable
              data={permissions}
              sortBy={sort.by}
              sortDirection={sort.direction}
              canEdit={can(PERMISSIONS.PERMISSION_UPDATE)}
              canDelete={can(PERMISSIONS.PERMISSION_DELETE)}
              onSort={handleSort}
              onView={(permission) => navigate(`/permissions/${permission.id}`)}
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
      </div>

      {formPermission && (
        <PermissionFormModal
          permission={formPermission === "create" ? undefined : formPermission}
          onClose={() => setFormPermission(null)}
          onSaved={() => {
            setFormPermission(null);
            reload();
          }}
        />
      )}
      <ConfirmDialog
        isOpen={deletingPermission !== null}
        title="Delete permission"
        description={`Are you sure you want to delete ${deletingPermission?.name ?? "this permission"}? Assigned permissions cannot be deleted.`}
        confirmLabel="Delete permission"
        submitting={deleting}
        onConfirm={confirmDelete}
        onClose={() => setDeletingPermission(null)}
      />
    </>
  );
}
