import type { ReactNode } from "react";
import { Navigate } from "react-router-dom";

import DataState from "../components/common/DataState";
import useSession from "./useSession";

interface RequireAuthenticatedProps {
  children: ReactNode;
}

export default function RequireAuthenticated({
  children,
}: RequireAuthenticatedProps) {
  const { isAuthenticated, loading } = useSession();

  if (loading) {
    return <DataState type="loading" message="Restoring session..." />;
  }

  if (!isAuthenticated) {
    return <Navigate to="/signin" replace />;
  }

  return <>{children}</>;
}
