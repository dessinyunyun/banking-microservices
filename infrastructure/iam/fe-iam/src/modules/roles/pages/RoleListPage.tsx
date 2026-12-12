import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import RoleFormModal from "../components/RoleFormModal";
import RoleTable from "../components/RoleTable";
import SearchTableToolbar from "../../../components/tables/SearchTableToolbar";
import TablePagination from "../../../components/tables/TablePagination";
import Button from "../../../components/ui/button/Button";
import { PERMISSIONS } from "../../../config/access";
import usePagination from "../../../hooks/usePagination";
import usePermission from "../../../hooks/usePermission";
import useRoleList from "../hooks/useRoleList";
import { PlusIcon } from "../../../icons";
import { deleteRole } from "../service";
import type { Role, RoleSortField } from "../types";
import { getErrorMessage } from "../../../api/error";

interface SortState { by: RoleSortField; direction: "asc" | "desc" }
const initialSort: SortState = { by: "createdAt", direction: "desc" };

export default function RoleListPage() {
  const navigate = useNavigate();
  const { can } = usePermission();
  const { page, pageSize, setPage, setPageSize, resetPage, resetPagination } = usePagination();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortState>(initialSort);
  const [formRole, setFormRole] = useState<Role | "create" | null>(null);
  const [deletingRole, setDeletingRole] = useState<Role | null>(null);
  const [deleting, setDeleting] = useState(false);
  const { roles, totalElements, totalPages, loading, error, reload } = useRoleList({
    page,
    size: pageSize,
    query: query || undefined,
    sortBy: sort.by,
    sortDir: sort.direction,
  });

  function handleSort(column: RoleSortField) {
    resetPage();
    setSort((current) => ({ by: column, direction: column === current.by && current.direction === "asc" ? "desc" : "asc" }));
  }

  async function confirmDelete() {
    if (!deletingRole) return;
    setDeleting(true);
    try {
      await deleteRole(deletingRole.id);
      toast.success("Role deleted successfully.");
      setDeletingRole(null);
      if (roles.length === 1 && page > 1) setPage(page - 1);
      else reload();
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <PageMeta title="Roles" description="Manage IAM roles and permissions." />
      <PageBreadcrumb pageTitle="Roles" />
      <div className="space-y-5 sm:space-y-6">
        <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div><h1 id="roles-title" className="text-2xl font-semibold text-gray-800 dark:text-white/90">Roles</h1><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage IAM roles and permissions.</p></div>
          {can(PERMISSIONS.ROLE_CREATE) && <Button size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={() => setFormRole("create")}>Add role</Button>}
        </header>
        <SearchTableToolbar
          search={search}
          label="Search roles"
          placeholder="Search by role name"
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
        <section aria-labelledby="roles-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
          {loading ? (
            <DataState type="loading" message="Loading roles..." />
          ) : error ? (
            <DataState type="error" message={error} actionLabel="Try again" onAction={reload} />
          ) : roles.length === 0 ? (
            <DataState type="empty" message="No roles found." />
          ) : (
            <RoleTable
              data={roles}
              sortBy={sort.by}
              sortDirection={sort.direction}
              canEdit={can(PERMISSIONS.ROLE_UPDATE)}
              canDelete={can(PERMISSIONS.ROLE_DELETE)}
              canAssignPermission={can(PERMISSIONS.ROLE_ASSIGN_PERMISSION)}
              onSort={handleSort}
              onView={(role) => navigate(`/roles/${role.id}`)}
              onEdit={setFormRole}
              onDelete={setDeletingRole}
              onAssignPermission={(role) =>
                navigate(`/roles/${role.id}/permissions`)
              }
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
      </div>

      {formRole && (
        <RoleFormModal
          role={formRole === "create" ? undefined : formRole}
          onClose={() => setFormRole(null)}
          onSaved={() => {
            setFormRole(null);
            reload();
          }}
        />
      )}
      <ConfirmDialog
        isOpen={deletingRole !== null}
        title="Delete role"
        description={`Are you sure you want to delete ${deletingRole?.name ?? "this role"}? Assigned roles cannot be deleted.`}
        confirmLabel="Delete role"
        submitting={deleting}
        onConfirm={confirmDelete}
        onClose={() => setDeletingRole(null)}
      />
    </>
  );
}
