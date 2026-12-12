import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { toast } from "sonner";

import Can from "../../../components/auth/Can";
import ComponentCard from "../../../components/common/ComponentCard";
import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import DetailItem from "../../../components/common/DetailItem";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import Button from "../../../components/ui/button/Button";
import Badge from "../../../components/ui/badge/Badge";
import AssignRolesModal from "../components/AssignRolesModal";
import { PERMISSIONS } from "../../../config/access";
import useUserById from "../hooks/useUserById";
import { PencilIcon, TrashBinIcon, UserIcon } from "../../../icons";
import { deleteUser } from "../service";
import { formatDateTime } from "../../../utils/date";
import { getErrorMessage } from "../../../api/error";
import { buildEntityEditPath } from "../../../utils/formNavigation";

export default function UserDetailPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { user, loading, error, reload } = useUserById(id);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [assignRolesOpen, setAssignRolesOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  async function handleDelete() {
    if (!user) return;

    setDeleting(true);
    try {
      await deleteUser(user.id);
      toast.success("User deleted successfully.");
      navigate("/users", { replace: true });
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <PageMeta title="User Detail" description="View IAM user details." />
      <PageBreadcrumb
        pageTitle="User Detail"
        backLabel="Back to users"
        onBack={() => navigate("/users")}
      />

      <ComponentCard title="User Detail">
        {loading ? (
          <DataState type="loading" message="Loading user..." />
        ) : error || !user ? (
          <DataState
            type="error"
            title="Unable to load user"
            message={error || "User was not found."}
            actionLabel="Back to users"
            onAction={() => navigate("/users")}
          />
        ) : (
          <>
            <div className="flex flex-col gap-4 border-b border-gray-100 pb-6 dark:border-gray-800 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex items-center gap-4">
                <div className="flex size-14 shrink-0 items-center justify-center rounded-full bg-brand-50 text-xl font-semibold uppercase text-brand-600 dark:bg-brand-500/15 dark:text-brand-400">
                  {user.username.charAt(0)}
                </div>
                <div>
                  <h1 className="text-xl font-semibold text-gray-800 dark:text-white/90">
                    {user.username}
                  </h1>
                  <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    {user.email}
                  </p>
                </div>
              </div>

              <div className="flex flex-wrap gap-3">
                <Can permission={PERMISSIONS.USER_UPDATE}>
                  <Button
                    size="sm"
                    startIcon={<PencilIcon className="size-4" />}
                    disabled={deleting}
                    onClick={() =>
                      navigate(buildEntityEditPath("/users", user.id, "detail"))
                    }
                  >
                    Edit
                  </Button>
                </Can>
                <Can permission={PERMISSIONS.USER_ASSIGN_ROLE}>
                  <Button
                    size="sm"
                    variant="outline"
                    startIcon={<UserIcon className="size-4" />}
                    disabled={deleting}
                    onClick={() => setAssignRolesOpen(true)}
                  >
                    Manage roles
                  </Button>
                </Can>
                <Can permission={PERMISSIONS.USER_DELETE}>
                  <Button
                    size="sm"
                    variant="danger"
                    startIcon={<TrashBinIcon className="size-4" />}
                    disabled={deleting}
                    onClick={() => setDeleteDialogOpen(true)}
                  >
                    Delete
                  </Button>
                </Can>
              </div>
            </div>

            <div className="grid grid-cols-1 gap-x-8 gap-y-6 sm:grid-cols-2 xl:grid-cols-3">
              <DetailItem label="Username" value={user.username} />
              <DetailItem label="Email" value={user.email} />
              <DetailItem label="Created at" value={formatDateTime(user.createdAt)} />
              <DetailItem label="Created by" value={user.createdBy} />
              <DetailItem label="Updated at" value={formatDateTime(user.updatedAt)} />
              <DetailItem label="Updated by" value={user.updatedBy} />
            </div>

            <div className="border-t border-gray-100 pt-6 dark:border-gray-800">
              <div className="mb-4">
                <h2 className="text-base font-medium text-gray-800 dark:text-white/90">Assigned Roles</h2>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                  Access inherited by this user through role assignments.
                </p>
              </div>
              <div className="flex flex-wrap gap-2">
                {user.roles?.length ? (
                  user.roles.map((role) => (
                    <Badge key={role.id} color="primary">{role.name}</Badge>
                  ))
                ) : (
                  <span className="text-sm text-gray-500 dark:text-gray-400">No roles assigned.</span>
                )}
              </div>
            </div>
          </>
        )}
      </ComponentCard>

      {user && assignRolesOpen && (
        <AssignRolesModal
          user={user}
          onClose={() => setAssignRolesOpen(false)}
          onSaved={() => {
            setAssignRolesOpen(false);
            reload();
          }}
        />
      )}

      <ConfirmDialog
        isOpen={deleteDialogOpen}
        title="Delete user"
        description={`Are you sure you want to delete ${user?.username ?? "this user"}? This action cannot be undone.`}
        confirmLabel="Delete user"
        submitting={deleting}
        onConfirm={handleDelete}
        onClose={() => setDeleteDialogOpen(false)}
      />
    </>
  );
}
