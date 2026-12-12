import type { ReactNode } from "react";

import Forbidden from "../pages/OtherPage/Forbidden";
import useSession from "../session/useSession";

interface RequirePermissionProps {
  permission: string;
  children: ReactNode;
}

export default function RequirePermission({ permission, children }: RequirePermissionProps) {
  const { hasPermission } = useSession();
  return hasPermission(permission) ? children : <Forbidden />;
}
