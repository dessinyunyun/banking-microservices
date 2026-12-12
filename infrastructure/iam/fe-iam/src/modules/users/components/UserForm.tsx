import { useState } from "react";

import type { NormalizedApiError } from "../../../api/error";
import Form from "../../../components/form/Form";
import Label from "../../../components/form/Label";
import Input from "../../../components/form/input/InputField";
import Alert from "../../../components/ui/alert/Alert";
import Button from "../../../components/ui/button/Button";

export interface UserFormValues {
  username: string;
  email: string;
  password: string;
}

interface UserFormProps {
  mode: "create" | "edit";
  initialValues?: Partial<UserFormValues>;
  submitting: boolean;
  apiError?: NormalizedApiError | null;
  onSubmit: (values: UserFormValues) => void | Promise<void>;
  onCancel: () => void;
  onChange?: () => void;
}

interface UserFormErrors {
  username?: string;
  email?: string;
  password?: string;
}

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export default function UserForm({
  mode,
  initialValues,
  submitting,
  apiError,
  onSubmit,
  onCancel,
  onChange,
}: UserFormProps) {
  const [values, setValues] = useState<UserFormValues>({
    username: initialValues?.username ?? "",
    email: initialValues?.email ?? "",
    password: initialValues?.password ?? "",
  });
  const [errors, setErrors] = useState<UserFormErrors>({});

  function updateField(field: keyof UserFormValues, value: string) {
    setValues((current) => ({ ...current, [field]: value }));
    setErrors((current) => ({ ...current, [field]: undefined }));
    onChange?.();
  }

  function validate() {
    const nextErrors: UserFormErrors = {};
    const username = values.username.trim();
    const email = values.email.trim();

    if (!username) nextErrors.username = "Username is required.";

    if (!email) {
      nextErrors.email = "Email is required.";
    } else if (!emailPattern.test(email)) {
      nextErrors.email = "Enter a valid email address.";
    }

    if (mode === "create" && values.password.length < 6) {
      nextErrors.password = "Password must contain at least 6 characters.";
    }

    setErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  }

  function handleSubmit() {
    if (!validate()) return;

    void onSubmit({
      username: values.username.trim(),
      email: values.email.trim(),
      password: values.password,
    });
  }

  return (
    <Form className="space-y-6" onSubmit={handleSubmit}>
      {apiError && (
        <Alert
          variant="error"
          title="Unable to save user"
          message={apiError.message}
        />
      )}

      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
        <div>
          <Label htmlFor="user-form-username">Username</Label>
          <Input
            id="user-form-username"
            name="username"
            value={values.username}
            placeholder="Enter username"
            onChange={(event) => updateField("username", event.target.value)}
            error={Boolean(errors.username ?? apiError?.fieldErrors.username)}
            hint={errors.username ?? apiError?.fieldErrors.username}
            disabled={submitting}
          />
        </div>

        <div>
          <Label htmlFor="user-form-email">Email</Label>
          <Input
            id="user-form-email"
            name="email"
            type="email"
            value={values.email}
            placeholder="Enter email address"
            onChange={(event) => updateField("email", event.target.value)}
            error={Boolean(errors.email ?? apiError?.fieldErrors.email)}
            hint={errors.email ?? apiError?.fieldErrors.email}
            disabled={submitting}
          />
        </div>

        {mode === "create" && (
          <div className="sm:col-span-2">
            <Label htmlFor="user-form-password">Password</Label>
            <Input
              id="user-form-password"
              name="password"
              type="password"
              value={values.password}
              placeholder="Minimum 6 characters"
              onChange={(event) => updateField("password", event.target.value)}
              error={Boolean(errors.password ?? apiError?.fieldErrors.password)}
              hint={errors.password ?? apiError?.fieldErrors.password}
              disabled={submitting}
            />
          </div>
        )}
      </div>

      <div className="flex flex-wrap justify-end gap-3">
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={onCancel}
          disabled={submitting}
        >
          Cancel
        </Button>
        <Button type="submit" size="sm" disabled={submitting}>
          {submitting
            ? "Saving..."
            : mode === "create"
              ? "Create user"
              : "Save changes"}
        </Button>
      </div>
    </Form>
  );
}
