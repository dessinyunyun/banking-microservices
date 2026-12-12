import { useState } from "react";
import { toast } from "sonner";

import { createRole, updateRole } from "../service";
import type { Role, RoleInput } from "../types";
import { normalizeApiError, type NormalizedApiError } from "../../../api/error";
import { Modal } from "../../../components/ui/modal";
import RoleForm from "./RoleForm";

interface RoleFormModalProps {
  role?: Role | null;
  onClose: () => void;
  onSaved: () => void;
}

export default function RoleFormModal({ role, onClose, onSaved }: RoleFormModalProps) {
  const [submitting, setSubmitting] = useState(false);
  const [apiError, setApiError] = useState<NormalizedApiError | null>(null);
  const isEdit = Boolean(role);

  async function handleSubmit(values: RoleInput) {
    setSubmitting(true);
    setApiError(null);
    try {
      if (role) {
        await updateRole(role.id, values);
      } else {
        await createRole(values);
      }
      toast.success(`Role ${isEdit ? "updated" : "created"} successfully.`);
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
            {isEdit ? "Edit role" : "Create role"}
          </h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Define the role identity here. Permissions are managed separately.
          </p>
        </div>
        <RoleForm
          initialValues={role ?? undefined}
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
