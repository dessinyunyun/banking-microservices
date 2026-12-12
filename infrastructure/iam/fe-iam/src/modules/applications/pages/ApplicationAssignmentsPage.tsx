import { useState } from "react";
import { toast } from "sonner";

import { getErrorMessage } from "../../../api/error";
import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import SearchTableToolbar from "../../../components/tables/SearchTableToolbar";
import TablePagination from "../../../components/tables/TablePagination";
import Button from "../../../components/ui/button/Button";
import { PERMISSIONS } from "../../../config/access";
import usePagination from "../../../hooks/usePagination";
import usePermission from "../../../hooks/usePermission";
import { PlusIcon } from "../../../icons";
import UserRoleAssignmentModal from "../components/UserRoleAssignmentModal";
import UserRoleAssignmentTable from "../components/UserRoleAssignmentTable";
import useApplicationContext from "../hooks/useApplicationContext";
import useUserRoleAssignments from "../hooks/useUserRoleAssignments";
import {
  applicationAuthorizationPermissions,
  applicationRolePermissions,
} from "../permissions";
import { removeUserRole } from "../service";
import type { UserRoleAssignment } from "../types";

export default function ApplicationAssignmentsPage() {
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
  const [assigning, setAssigning] = useState(false);
  const [removingAssignment, setRemovingAssignment] =
    useState<UserRoleAssignment | null>(null);
  const [removing, setRemoving] = useState(false);
  const { assignments, totalElements, totalPages, loading, error, reload } =
    useUserRoleAssignments(applicationId, {
      page,
      size: pageSize,
      query: query || undefined,
      sortBy: "createdAt",
      sortDir: "desc",
    });
  const canMutate = hasPermission(applicationAuthorizationPermissions.assign);
  const canSearchUsers = hasPermission(PERMISSIONS.USER_READ);
  const canReadApplicationRoles = hasPermission(applicationRolePermissions.read);

  async function confirmRemove() {
    if (!removingAssignment) return;
    setRemoving(true);
    try {
      await removeUserRole(applicationId, removingAssignment.id);
      toast.success("Application role assignment removed.");
      setRemovingAssignment(null);
      if (assignments.length === 1 && page > 1) setPage(page - 1);
      else reload();
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setRemoving(false);
    }
  }

  return (
    <>
      <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div><h2 id="application-assignments-title" className="text-xl font-semibold text-gray-800 dark:text-white/90">User Assignments</h2><p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Users receive roles only from the current application.</p></div>
        {canMutate && canSearchUsers && canReadApplicationRoles && <Button size="sm" className="w-full shrink-0 sm:w-auto" startIcon={<PlusIcon className="size-4" />} onClick={() => setAssigning(true)}>Assign user</Button>}
      </header>
      <SearchTableToolbar
        search={search}
        label="Search user assignments"
        placeholder="Search username, email, or application role"
        disabled={loading}
        onSearchChange={setSearch}
        onApply={() => {
          resetPage();
          setQuery(search.trim());
        }}
        onReset={() => {
          setSearch("");
          setQuery("");
          resetPagination();
        }}
      />

      <section aria-labelledby="application-assignments-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
        {canMutate && (!canSearchUsers || !canReadApplicationRoles) && (
          <p className="rounded-lg bg-warning-50 px-4 py-3 text-sm text-warning-700 dark:bg-warning-500/10 dark:text-warning-400">
            Assigning users also requires user:read and application_role:read so
            both bounded selections can be loaded safely.
          </p>
        )}
        {loading ? (
          <DataState type="loading" message="Loading user assignments..." />
        ) : error ? (
          <DataState
            type="error"
            message={error}
            actionLabel="Try again"
            onAction={reload}
          />
        ) : assignments.length === 0 ? (
          <DataState
            type="empty"
            message={
              query
                ? "No user assignments match this search."
                : "No users are assigned to application roles."
            }
          />
        ) : (
          <UserRoleAssignmentTable
            data={assignments}
            canRemove={canMutate}
            onRemove={setRemovingAssignment}
          />
        )}

        {!loading && !error && totalElements > 0 && (
          <TablePagination
            page={page}
            pageSize={pageSize}
            totalElements={totalElements}
            totalPages={totalPages}
            itemLabel="assignments"
            onPageChange={setPage}
            onPageSizeChange={setPageSize}
          />
        )}
      </section>

      {assigning && (
        <UserRoleAssignmentModal
          applicationId={applicationId}
          onClose={() => setAssigning(false)}
          onSaved={() => {
            setAssigning(false);
            reload();
          }}
        />
      )}
      <ConfirmDialog
        isOpen={removingAssignment !== null}
        title="Remove application role"
        description={`Remove ${removingAssignment?.roleName ?? "this role"} from ${removingAssignment?.username ?? "this user"}?`}
        confirmLabel="Remove assignment"
        submitting={removing}
        onConfirm={confirmRemove}
        onClose={() => setRemovingAssignment(null)}
      />
    </>
  );
}
