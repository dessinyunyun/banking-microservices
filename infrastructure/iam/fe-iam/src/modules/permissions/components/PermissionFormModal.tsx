import { useState } from "react";
import { toast } from "sonner";

import {
  createPermission,
  updatePermission,
} from "../service";
import type { Permission, PermissionInput } from "../types";
import { normalizeApiError, type NormalizedApiError } from "../../../api/error";
import { Modal } from "../../../components/ui/modal";
import PermissionForm from "./PermissionForm";

interface PermissionFormModalProps {
  permission?: Permission | null;
  onClose: () => void;
  onSaved: () => void;
}

export default function PermissionFormModal({
  permission,
  onClose,
  onSaved,
}: PermissionFormModalProps) {
  const [submitting, setSubmitting] = useState(false);
  const [apiError, setApiError] = useState<NormalizedApiError | null>(null);
  const isEdit = Boolean(permission);

  async function handleSubmit(values: PermissionInput) {
    setSubmitting(true);
    setApiError(null);
    try {
      if (permission) await updatePermission(permission.id, values);
      else await createPermission(values);
      toast.success(`Permission ${isEdit ? "updated" : "created"} successfully.`);
      onSaved();
    } catch (requestError) {
      setApiError(normalizeApiError(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  const close = () => {
    if (!submitting) onClose();
  };

  return (
    <Modal isOpen onClose={close} className="m-4 max-w-[700px]">
      <div className="no-scrollbar max-h-[90vh] overflow-y-auto rounded-3xl bg-white p-5 dark:bg-gray-900 sm:p-8">
        <div className="mb-7 pr-12">
          <h2 className="text-2xl font-semibold text-gray-800 dark:text-white/90">
            {isEdit ? "Edit permission" : "Create permission"}
          </h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Permission names use the module:action convention.
          </p>
        </div>
        <PermissionForm
          initialValues={permission ?? undefined}
          submitting={submitting}
          apiError={apiError}
          onSubmit={handleSubmit}
          onCancel={close}
          onChange={() => setApiError(null)}
        />
      </div>
    </Modal>
  );
}
