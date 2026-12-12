import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import ComponentCard from "../../../components/common/ComponentCard";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import UserForm, {
  UserFormValues,
} from "../components/UserForm";
import { createUser } from "../service";
import {
  NormalizedApiError,
  normalizeApiError,
} from "../../../api/error";

export default function UserCreatePage() {
  const navigate = useNavigate();
  const [submitting, setSubmitting] = useState(false);
  const [apiError, setApiError] = useState<NormalizedApiError | null>(null);

  async function handleSubmit(values: UserFormValues) {
    setSubmitting(true);
    setApiError(null);

    try {
      await createUser(values);
      toast.success("User created successfully.");
      navigate("/users");
    } catch (requestError) {
      setApiError(normalizeApiError(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <>
      <PageMeta title="Create User" description="Create an IAM user." />
      <PageBreadcrumb pageTitle="Create User" />

      <ComponentCard
        title="Create user"
        desc="Add a new user account to the system."
      >
        <UserForm
          mode="create"
          submitting={submitting}
          apiError={apiError}
          onSubmit={handleSubmit}
          onCancel={() => navigate("/users")}
          onChange={() => setApiError(null)}
        />
      </ComponentCard>
    </>
  );
}
