import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { toast } from "sonner";

import Can from "../../../components/auth/Can";
import ComponentCard from "../../../components/common/ComponentCard";
import ConfirmDialog from "../../../components/common/ConfirmDialog";
import DataState from "../../../components/common/DataState";
import DetailItem from "../../../components/common/DetailItem";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import RoleFormModal from "../components/RoleFormModal";
import DataTable from "../../../components/tables/Table";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";
import Button from "../../../components/ui/button/Button";
import { PERMISSIONS } from "../../../config/access";
import useRoleById from "../hooks/useRoleById";
import { LockIcon, PencilIcon, TrashBinIcon } from "../../../icons";
import {
  deleteRole,
  getRolePermissions,
  getRoleUsers,
} from "../service";
import type { RolePermissionRelation, RoleUserRelation } from "../types";
import { formatDateTime } from "../../../utils/date";
import { getErrorMessage } from "../../../api/error";

export default function RoleDetailPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { role, loading, error, reload } = useRoleById(id);
  const [permissions, setPermissions] = useState<RolePermissionRelation[]>([]);
  const [users, setUsers] = useState<RoleUserRelation[]>([]);
  const [relationsLoading, setRelationsLoading] = useState(true);
  const [relationsError, setRelationsError] = useState("");
  const [relationsReloadKey, setRelationsReloadKey] = useState(0);
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    setRelationsLoading(true);
    setRelationsError("");
    Promise.all([
      getRolePermissions(id, controller.signal),
      getRoleUsers(id, controller.signal),
    ])
      .then(([permissionRelations, userRelations]) => {
        setPermissions(permissionRelations);
        setUsers(userRelations);
      })
      .catch((requestError) => {
        if (!controller.signal.aborted) setRelationsError(getErrorMessage(requestError));
      })
      .finally(() => {
        if (!controller.signal.aborted) setRelationsLoading(false);
      });
    return () => controller.abort();
  }, [id, relationsReloadKey]);

  const permissionColumns = useMemo<Column<RolePermissionRelation>[]>(
    () => [
      {
        key: "permission",
        title: "Permission",
        render: (relation) => (
          <div>
            <p className="font-medium text-gray-800 dark:text-white/90">{relation.permission.name}</p>
            <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">{relation.permission.description || "No description"}</p>
          </div>
        ),
      },
      {
        key: "module",
        title: "Module",
        render: (relation) => <Badge size="sm" color="info">{relation.permission.module}</Badge>,
      },
    ],
    [],
  );
  const userColumns = useMemo<Column<RoleUserRelation>[]>(
    () => [
      {
        key: "user",
        title: "User",
        render: (relation) => (
          <div>
            <span className="block font-medium text-gray-800 dark:text-white/90">{relation.user.username}</span>
            <span className="mt-1 block text-xs text-gray-500 dark:text-gray-400">{relation.user.email}</span>
          </div>
        ),
      },
      {
        key: "createdAt",
        dataKey: "createdAt",
        title: "Assigned at",
        className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
        render: (relation) => formatDateTime(relation.createdAt),
      },
    ],
    [],
  );

  async function handleDelete() {
    if (!role) return;
    setDeleting(true);
    try {
      await deleteRole(role.id);
      toast.success("Role deleted successfully.");
      navigate("/roles", { replace: true });
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <PageMeta title="Role Detail" description="View IAM role assignments and details." />
      <PageBreadcrumb pageTitle="Role Detail" backLabel="Back to roles" onBack={() => navigate("/roles")} />
      {loading ? (
        <DataState type="loading" message="Loading role..." />
      ) : error || !role ? (
        <DataState type="error" title="Unable to load role" message={error || "Role was not found."} actionLabel="Back to roles" onAction={() => navigate("/roles")} />
      ) : (
        <div className="space-y-5 sm:space-y-6">
          <ComponentCard title="Role Detail">
            <div className="flex flex-col gap-4 border-b border-gray-100 pb-6 dark:border-gray-800 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <h1 className="text-xl font-semibold text-gray-800 dark:text-white/90">{role.name}</h1>
                <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">{role.description || "No description"}</p>
              </div>
              <div className="flex flex-wrap gap-3">
                <Can permission={PERMISSIONS.ROLE_UPDATE}>
                  <Button size="sm" startIcon={<PencilIcon className="size-4" />} onClick={() => setEditing(true)}>Edit</Button>
                </Can>
                <Can permission={PERMISSIONS.ROLE_ASSIGN_PERMISSION}>
                  <Button
                    size="sm"
                    variant="outline"
                    startIcon={<LockIcon className="size-4" />}
                    onClick={() => navigate(`/roles/${role.id}/permissions`)}
                  >
                    Manage permissions
                  </Button>
                </Can>
                <Can permission={PERMISSIONS.ROLE_DELETE}>
                  <Button size="sm" variant="danger" startIcon={<TrashBinIcon className="size-4" />} onClick={() => setDeleteOpen(true)}>Delete</Button>
                </Can>
              </div>
            </div>
            <div className="grid grid-cols-1 gap-x-8 gap-y-6 sm:grid-cols-2 xl:grid-cols-3">
              <DetailItem label="Assigned users" value={role.userCount} />
              <DetailItem label="Permissions" value={role.permissionCount} />
              <DetailItem label="Created at" value={formatDateTime(role.createdAt)} />
              <DetailItem label="Created by" value={role.createdBy} />
              <DetailItem label="Updated at" value={formatDateTime(role.updatedAt)} />
              <DetailItem label="Updated by" value={role.updatedBy} />
            </div>
          </ComponentCard>

          {relationsLoading ? (
            <DataState type="loading" message="Loading role assignments..." />
          ) : relationsError ? (
            <DataState type="error" message={relationsError} actionLabel="Try again" onAction={() => setRelationsReloadKey((key) => key + 1)} />
          ) : (
            <>
              <ComponentCard title="Assigned Permissions" desc={`${permissions.length} permission(s) currently granted through this role.`}>
                {permissions.length ? (
                  <DataTable columns={permissionColumns} data={permissions} rowKey="id" sortDirection="asc" onSort={() => undefined} />
                ) : (
                  <DataState type="empty" message="No permissions assigned to this role." />
                )}
              </ComponentCard>
              <ComponentCard title="Assigned Users" desc={`${users.length} user(s) currently have this role.`}>
                {users.length ? (
                  <DataTable columns={userColumns} data={users} rowKey="id" sortDirection="asc" onSort={() => undefined} />
                ) : (
                  <DataState type="empty" message="No users assigned to this role." />
                )}
              </ComponentCard>
            </>
          )}
        </div>
      )}

      {role && editing && (
        <RoleFormModal role={role} onClose={() => setEditing(false)} onSaved={() => { setEditing(false); reload(); }} />
      )}
      <ConfirmDialog
        isOpen={deleteOpen}
        title="Delete role"
        description={`Are you sure you want to delete ${role?.name ?? "this role"}? Assigned roles cannot be deleted.`}
        confirmLabel="Delete role"
        submitting={deleting}
        onConfirm={handleDelete}
        onClose={() => setDeleteOpen(false)}
      />
    </>
  );
}
