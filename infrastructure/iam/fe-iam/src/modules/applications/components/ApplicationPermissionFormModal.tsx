import { useState } from "react";
import { toast } from "sonner";

import {
  normalizeApiError,
  type NormalizedApiError,
} from "../../../api/error";
import Form from "../../../components/form/Form";
import Label from "../../../components/form/Label";
import Checkbox from "../../../components/form/input/Checkbox";
import Input from "../../../components/form/input/InputField";
import TextArea from "../../../components/form/input/TextArea";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";
import { Modal } from "../../../components/ui/modal";
import {
  createApplicationPermission,
  updateApplicationPermission,
} from "../service";
import type {
  ApplicationPermission,
  ApplicationPermissionInput,
} from "../types";

interface ApplicationPermissionFormModalProps {
  applicationId: string;
  permission?: ApplicationPermission;
  onClose: () => void;
  onSaved: () => void;
}

export default function ApplicationPermissionFormModal({
  applicationId,
  permission,
  onClose,
  onSaved,
}: ApplicationPermissionFormModalProps) {
  const [values, setValues] = useState<ApplicationPermissionInput>({
    name: permission?.name ?? "",
    description: permission?.description ?? "",
    isActive: permission?.isActive ?? true,
  });
  const [nameError, setNameError] = useState("");
  const [apiError, setApiError] = useState<NormalizedApiError | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const isEdit = Boolean(permission);

  function setField<K extends keyof ApplicationPermissionInput>(
    field: K,
    value: ApplicationPermissionInput[K],
  ) {
    setValues((current) => ({ ...current, [field]: value }));
    if (field === "name") setNameError("");
    setApiError(null);
  }

  async function handleSubmit() {
    const name = values.name.trim();
    if (!name) {
      setNameError("Permission name is required.");
      return;
    }

    setSubmitting(true);
    setApiError(null);
    const payload = {
      name,
      description: values.description.trim(),
      isActive: values.isActive,
    };

    try {
      if (permission) await updateApplicationPermission(permission.id, payload);
      else await createApplicationPermission(applicationId, payload);
      toast.success(
        `Application permission ${isEdit ? "updated" : "created"} successfully.`,
      );
      onSaved();
    } catch (requestError) {
      setApiError(normalizeApiError(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  function close() {
    if (!submitting) onClose();
  }

  return (
    <Modal isOpen onClose={close} className="m-4 max-w-[700px]">
      <div className="no-scrollbar max-h-[90vh] overflow-y-auto rounded-3xl bg-white p-5 dark:bg-gray-900 sm:p-8">
        <div className="mb-7 pr-12">
          <h2 className="text-2xl font-semibold text-gray-800 dark:text-white/90">
            {isEdit
              ? "Edit application permission"
              : "Create application permission"}
          </h2>
          <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
            Permission names are exact application-defined strings.
          </p>
        </div>

        <Form className="space-y-6" onSubmit={handleSubmit}>
          {apiError && (
            <Alert
              variant="error"
              title="Unable to save application permission"
              message={apiError.message}
            />
          )}
          <div>
            <Label htmlFor="application-permission-name">Permission name</Label>
            <Input
              id="application-permission-name"
              name="name"
              value={values.name}
              placeholder="For example: project:read"
              disabled={submitting}
              error={Boolean(nameError || apiError?.fieldErrors.name)}
              hint={nameError || apiError?.fieldErrors.name}
              onChange={(event) => setField("name", event.target.value)}
            />
          </div>
          <div>
            <Label>Description</Label>
            <TextArea
              rows={4}
              value={values.description}
              placeholder="Describe what this permission allows"
              disabled={submitting}
              error={Boolean(apiError?.fieldErrors.description)}
              hint={apiError?.fieldErrors.description}
              onChange={(value) => setField("description", value)}
            />
          </div>
          <Checkbox
            label="Status"
            checked={values.isActive}
            disabled={submitting}
            onChange={(checked) => setField("isActive", checked)}
          />
          <div className="flex justify-end gap-3">
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={submitting}
              onClick={close}
            >
              Cancel
            </Button>
            <Button type="submit" size="sm" disabled={submitting}>
              {submitting ? "Saving..." : "Save permission"}
            </Button>
          </div>
        </Form>
      </div>
    </Modal>
  );
}
