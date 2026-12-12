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
import PermissionFormModal from "../components/PermissionFormModal";
import Badge from "../../../components/ui/badge/Badge";
import Button from "../../../components/ui/button/Button";
import { PERMISSIONS } from "../../../config/access";
import usePermissionById from "../hooks/usePermissionById";
import { PencilIcon, TrashBinIcon } from "../../../icons";
import { deletePermission } from "../service";
import { formatDateTime } from "../../../utils/date";
import { getErrorMessage } from "../../../api/error";

export default function PermissionDetailPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { permission, loading, error, reload } = usePermissionById(id);
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  async function handleDelete() {
    if (!permission) return;
    setDeleting(true);
    try {
      await deletePermission(permission.id);
      toast.success("Permission deleted successfully.");
      navigate("/permissions", { replace: true });
    } catch (requestError) {
      toast.error(getErrorMessage(requestError));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <PageMeta title="Permission Detail" description="View an IAM permission definition." />
      <PageBreadcrumb pageTitle="Permission Detail" backLabel="Back to permissions" onBack={() => navigate("/permissions")} />
      <ComponentCard title="Permission Detail">
        {loading ? (
          <DataState type="loading" message="Loading permission..." />
        ) : error || !permission ? (
          <DataState type="error" title="Unable to load permission" message={error || "Permission was not found."} actionLabel="Back to permissions" onAction={() => navigate("/permissions")} />
        ) : (
          <>
            <div className="flex flex-col gap-4 border-b border-gray-100 pb-6 dark:border-gray-800 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <div className="flex flex-wrap items-center gap-3">
                  <h1 className="text-xl font-semibold text-gray-800 dark:text-white/90">{permission.name}</h1>
                  <Badge size="sm" color="info">{permission.module}</Badge>
                </div>
                <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">{permission.description || "No description"}</p>
              </div>
              <div className="flex gap-3">
                <Can permission={PERMISSIONS.PERMISSION_UPDATE}>
                  <Button size="sm" startIcon={<PencilIcon className="size-4" />} onClick={() => setEditing(true)}>Edit</Button>
                </Can>
                <Can permission={PERMISSIONS.PERMISSION_DELETE}>
                  <Button size="sm" variant="danger" startIcon={<TrashBinIcon className="size-4" />} onClick={() => setDeleteOpen(true)}>Delete</Button>
                </Can>
              </div>
            </div>
            <div className="grid grid-cols-1 gap-x-8 gap-y-6 sm:grid-cols-2 xl:grid-cols-3">
              <DetailItem label="Name" value={permission.name} />
              <DetailItem label="Module" value={permission.module} />
              <DetailItem label="Created at" value={formatDateTime(permission.createdAt)} />
              <DetailItem label="Created by" value={permission.createdBy} />
              <DetailItem label="Updated at" value={formatDateTime(permission.updatedAt)} />
              <DetailItem label="Updated by" value={permission.updatedBy} />
            </div>
          </>
        )}
      </ComponentCard>

      {permission && editing && (
        <PermissionFormModal permission={permission} onClose={() => setEditing(false)} onSaved={() => { setEditing(false); reload(); }} />
      )}
      <ConfirmDialog
        isOpen={deleteOpen}
        title="Delete permission"
        description={`Are you sure you want to delete ${permission?.name ?? "this permission"}? Assigned permissions cannot be deleted.`}
        confirmLabel="Delete permission"
        submitting={deleting}
        onConfirm={handleDelete}
        onClose={() => setDeleteOpen(false)}
      />
    </>
  );
}
