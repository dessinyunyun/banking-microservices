import { useCallback, useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import PageMeta from "../../../components/common/PageMeta";
import TablePagination from "../../../components/tables/TablePagination";
import UserTable from "../components/UserTable";
import UserTableToolbar from "../components/UserTableToolbar";
import Button from "../../../components/ui/button/Button";
import AssignRolesModal from "../components/AssignRolesModal";
import { PERMISSIONS } from "../../../config/access";
import usePagination from "../../../hooks/usePagination";
import usePermission from "../../../hooks/usePermission";
import useUserList from "../hooks/useUserList";
import { PlusIcon } from "../../../icons";
import { deleteUser } from "../service";
import type { User, UserListRequest, UserSortField } from "../types";
import { getErrorMessage } from "../../../api/error";
import { buildEntityEditPath } from "../../../utils/formNavigation";

interface FilterInput { search: string; createdFrom: string; createdTo: string }
type AppliedFilters = Pick<UserListRequest, "query" | "createdFrom" | "createdTo">;
interface SortState { by: UserSortField; direction: "asc" | "desc" }
const initialFilterInput: FilterInput = { search: "", createdFrom: "", createdTo: "" };
const initialSort: SortState = { by: "createdAt", direction: "desc" };

export default function UserListPage() {
  const navigate = useNavigate();
  const { can } = usePermission();
  const canCreate = can(PERMISSIONS.USER_CREATE);
  const canEdit = can(PERMISSIONS.USER_UPDATE);
  const canDelete = can(PERMISSIONS.USER_DELETE);
  const canAssignRole = can(PERMISSIONS.USER_ASSIGN_ROLE);
  const {
    page,
    pageSize,
    setPage,
    setPageSize,
    resetPage,
    resetPagination,
  } = usePagination();

  const [filterInput, setFilterInput] = useState<FilterInput>(initialFilterInput);
  const [filters, setFilters] = useState<AppliedFilters>({});
  const [sort, setSort] = useState<SortState>(initialSort);
  const [assigningUser, setAssigningUser] = useState<User | null>(null);
  const [deletingUser, setDeletingUser] = useState<User | null>(null);
  const [deleting, setDeleting] = useState(false);

  const { users, totalElements, totalPages, loading, error, reload } =
    useUserList({
      page,
      size: pageSize,
      ...filters,
      sortBy: sort.by,
      sortDir: sort.direction,
    });

  function handleFilter() {
    resetPage();
    setFilters({
      query: filterInput.search.trim() || undefined,
      createdFrom: filterInput.createdFrom || undefined,
      createdTo: filterInput.createdTo || undefined,
    });
  }

  function handleReset() {
    setFilterInput(initialFilterInput);
    setFilters({});
    setSort(initialSort);
    resetPagination();
  }

  function handleSort(column: UserSortField) {
    resetPage();

    setSort((current) => ({ by: column, direction: column === current.by && current.direction === "asc" ? "desc" : "asc" }));
  }

  const handleCreate = useCallback(() => {
    navigate("/users/create");
  }, [navigate]);

  const handleView = useCallback(
    (user: User) => {
      navigate(`/users/${user.id}`);
    },
    [navigate],
  );

  function handleEdit(user: User) {
    navigate(buildEntityEditPath("/users", user.id, "list"));
  }

  function handleDelete(user: User) {
    setDeletingUser(user);
  }

  async function handleConfirmDelete() {
    if (!deletingUser) return;

    setDeleting(true);

    try {
      await deleteUser(deletingUser.id);
      toast.success("User deleted successfully.");
      setDeletingUser(null);

      if (users.length === 1 && page > 1) {
        setPage(page - 1);
      } else {
        reload();
      }
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  const handleAssignRole = useCallback((user: User) => {
    setAssigningUser(user);
  }, []);

  return (
    <>
      <PageMeta title="Users" description="Manage IAM users." />
      <PageBreadcrumb pageTitle="Users" />
      <div className="space-y-5 sm:space-y-6">
        <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div><h1 id="users-title" className="text-2xl font-semibold text-gray-800 dark:text-white/90">Users</h1><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage IAM users.</p></div>
          {canCreate && <Button type="button" size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={handleCreate}>Add user</Button>}
        </header>
        <UserTableToolbar
          search={filterInput.search}
          createdFrom={filterInput.createdFrom}
          createdTo={filterInput.createdTo}
          onSearchChange={(search) => setFilterInput((current) => ({ ...current, search }))}
          onCreatedFromChange={(createdFrom) => setFilterInput((current) => ({ ...current, createdFrom }))}
          onCreatedToChange={(createdTo) => setFilterInput((current) => ({ ...current, createdTo }))}
          onApply={handleFilter}
          onReset={handleReset}
          disabled={loading}
          searchLabel="Search users"
          searchPlaceholder="Search by username or email"
        />

        <section aria-labelledby="users-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
          {loading ? (
            <DataState type="loading" message="Loading users..." />
          ) : error ? (
            <DataState
              type="error"
              message={error}
              actionLabel="Try again"
              onAction={reload}
            />
          ) : users.length === 0 ? (
            <DataState type="empty" message="No users found." />
          ) : (
            <UserTable
              data={users}
              sortBy={sort.by}
              sortDirection={sort.direction}
              canEdit={canEdit}
              canDelete={canDelete}
              canAssignRole={canAssignRole}
              onSort={handleSort}
              onView={handleView}
              onEdit={handleEdit}
              onDelete={handleDelete}
              onAssignRole={handleAssignRole}
            />
          )}

          {!loading && !error && totalElements > 0 && (
            <TablePagination
              page={page}
              pageSize={pageSize}
              totalElements={totalElements}
              totalPages={totalPages}
              itemLabel="users"
              onPageChange={setPage}
              onPageSizeChange={setPageSize}
            />
          )}
        </section>
      </div>

      {assigningUser && (
        <AssignRolesModal
          user={assigningUser}
          onClose={() => setAssigningUser(null)}
          onSaved={() => {
            setAssigningUser(null);
            reload();
          }}
        />
      )}

      <ConfirmDialog
        isOpen={deletingUser !== null}
        title="Delete user"
        description={`Are you sure you want to delete ${deletingUser?.username ?? "this user"}? This action cannot be undone.`}
        confirmLabel="Delete user"
        submitting={deleting}
        onConfirm={handleConfirmDelete}
        onClose={() => setDeletingUser(null)}
      />
    </>
  );
}
