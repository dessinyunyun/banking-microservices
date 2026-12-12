import { Navigate } from "react-router-dom";
import { ReactNode } from "react";
import usePermission from "../hooks/usePermission";
import type { AccessPolicy } from "../types/access";

interface Props {
  access?: AccessPolicy;
  children: ReactNode;
}

export default function PermissionRoute({ access, children }: Props) {
  const { canAccess } = usePermission();

  if (!canAccess(access)) {
    return <Navigate to="/403" replace />;
  }

  return <>{children}</>;
}
