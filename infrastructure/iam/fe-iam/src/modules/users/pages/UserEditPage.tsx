import { useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router";
import { toast } from "sonner";

import ComponentCard from "../../../components/common/ComponentCard";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import DataState from "../../../components/common/DataState";
import useUserById from "../hooks/useUserById";
import UserForm, {
  UserFormValues,
} from "../components/UserForm";
import { updateUser } from "../service";
import {
  NormalizedApiError,
  normalizeApiError,
} from "../../../api/error";
import {
  readEntityFormOrigin,
  resolveEntityFormReturnPath,
} from "../../../utils/formNavigation";

export default function UserEditPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const [searchParams] = useSearchParams();
  const formOrigin = readEntityFormOrigin(searchParams);
  const returnPath = resolveEntityFormReturnPath("/users", id, formOrigin);
  const returnLabel =
    formOrigin === "list" ? "Back to users" : "Back to user detail";
  const { user, loading, error: loadError } = useUserById(id);
  const [submitError, setSubmitError] =
    useState<NormalizedApiError | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(values: UserFormValues) {
    if (!id) return;

    setSubmitting(true);
    setSubmitError(null);

    try {
      await updateUser(id, {
        username: values.username,
        email: values.email,
      });
      toast.success("User updated successfully.");
      navigate(`/users/${id}`);
    } catch (requestError) {
      setSubmitError(normalizeApiError(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <>
      <PageMeta title="Edit User" description="Edit an IAM user." />
      <PageBreadcrumb
        pageTitle="Edit User"
        backLabel={returnLabel}
        onBack={() => navigate(returnPath)}
      />

      <ComponentCard
        title="Edit user"
        desc="Update this user's account information."
      >
        {loading ? (
          <DataState type="loading" message="Loading user..." />
        ) : loadError || !user ? (
          <DataState
            type="error"
            title="Unable to load user"
            message={loadError || "User was not found."}
            actionLabel="Back to users"
            onAction={() => navigate("/users")}
          />
        ) : (
          <UserForm
            mode="edit"
            initialValues={{ username: user.username, email: user.email }}
            submitting={submitting}
            apiError={submitError}
            onSubmit={handleSubmit}
            onCancel={() => navigate(returnPath)}
            onChange={() => setSubmitError(null)}
          />
        )}
      </ComponentCard>
    </>
  );
}
