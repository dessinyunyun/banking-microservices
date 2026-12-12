import { useState } from "react";

import type { PermissionInput } from "../types";
import type { NormalizedApiError } from "../../../api/error";
import Form from "../../../components/form/Form";
import Label from "../../../components/form/Label";
import Input from "../../../components/form/input/InputField";
import TextArea from "../../../components/form/input/TextArea";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";

interface PermissionFormProps {
  initialValues?: Partial<PermissionInput>;
  submitting: boolean;
  apiError?: NormalizedApiError | null;
  onSubmit: (values: PermissionInput) => void | Promise<void>;
  onCancel: () => void;
  onChange?: () => void;
}

export default function PermissionForm(props: PermissionFormProps) {
  const { initialValues, submitting, apiError, onSubmit, onCancel, onChange } = props;
  const [values, setValues] = useState<PermissionInput>({
    name: initialValues?.name ?? "",
    module: initialValues?.module ?? "",
    description: initialValues?.description ?? "",
  });
  const [errors, setErrors] = useState<Partial<Record<keyof PermissionInput, string>>>({});

  function setField(field: keyof PermissionInput, value: string) {
    setValues((current) => ({ ...current, [field]: value }));
    setErrors((current) => ({ ...current, [field]: undefined }));
    onChange?.();
  }

  function handleSubmit() {
    const nextErrors: Partial<Record<keyof PermissionInput, string>> = {};
    if (!values.name.trim()) nextErrors.name = "Permission name is required.";
    if (!values.module.trim()) nextErrors.module = "Module is required.";
    setErrors(nextErrors);
    if (Object.keys(nextErrors).length) return;
    void onSubmit({
      name: values.name.trim(),
      module: values.module.trim(),
      description: values.description.trim(),
    });
  }

  return (
    <Form className="space-y-6" onSubmit={handleSubmit}>
      {apiError && (
        <Alert variant="error" title="Unable to save permission" message={apiError.message} />
      )}
      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
        <div>
          <Label htmlFor="permission-name">Permission name</Label>
          <Input
            id="permission-name"
            name="name"
            value={values.name}
            placeholder="For example: user:read"
            disabled={submitting}
            error={Boolean(errors.name || apiError?.fieldErrors.name)}
            hint={errors.name || apiError?.fieldErrors.name}
            onChange={(event) => setField("name", event.target.value)}
          />
        </div>
        <div>
          <Label htmlFor="permission-module">Module</Label>
          <Input
            id="permission-module"
            name="module"
            value={values.module}
            placeholder="For example: user"
            disabled={submitting}
            error={Boolean(errors.module || apiError?.fieldErrors.module)}
            hint={errors.module || apiError?.fieldErrors.module}
            onChange={(event) => setField("module", event.target.value)}
          />
        </div>
        <div className="sm:col-span-2">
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
      </div>
      <div className="flex justify-end gap-3">
        <Button type="button" size="sm" variant="outline" disabled={submitting} onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" size="sm" disabled={submitting}>
          {submitting ? "Saving..." : "Save permission"}
        </Button>
      </div>
    </Form>
  );
}
