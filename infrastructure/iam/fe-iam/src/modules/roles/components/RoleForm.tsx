import { useState } from "react";

import type { RoleInput } from "../types";
import type { NormalizedApiError } from "../../../api/error";
import Form from "../../../components/form/Form";
import Label from "../../../components/form/Label";
import Input from "../../../components/form/input/InputField";
import TextArea from "../../../components/form/input/TextArea";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";

interface RoleFormProps {
  initialValues?: Partial<RoleInput>;
  submitting: boolean;
  apiError?: NormalizedApiError | null;
  onSubmit: (values: RoleInput) => void | Promise<void>;
  onCancel: () => void;
  onChange?: () => void;
}

export default function RoleForm({
  initialValues,
  submitting,
  apiError,
  onSubmit,
  onCancel,
  onChange,
}: RoleFormProps) {
  const [values, setValues] = useState<RoleInput>({
    name: initialValues?.name ?? "",
    description: initialValues?.description ?? "",
  });
  const [nameError, setNameError] = useState("");

  function setField(field: keyof RoleInput, value: string) {
    setValues((current) => ({ ...current, [field]: value }));
    if (field === "name") setNameError("");
    onChange?.();
  }

  function handleSubmit() {
    const name = values.name.trim();
    if (!name) {
      setNameError("Role name is required.");
      return;
    }
    void onSubmit({ name, description: values.description.trim() });
  }

  return (
    <Form className="space-y-6" onSubmit={handleSubmit}>
      {apiError && (
        <Alert variant="error" title="Unable to save role" message={apiError.message} />
      )}
      <div className="space-y-5">
        <div>
          <Label htmlFor="role-name">Role name</Label>
          <Input
            id="role-name"
            name="name"
            value={values.name}
            placeholder="For example: content_manager"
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
            placeholder="Describe the responsibility of this role"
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
          {submitting ? "Saving..." : "Save role"}
        </Button>
      </div>
    </Form>
  );
}
