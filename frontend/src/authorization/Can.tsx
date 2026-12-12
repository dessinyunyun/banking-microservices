import type { ReactNode } from "react";

import useSession from "../session/useSession";

interface CanProps {
  permission: string;
  children: ReactNode;
  fallback?: ReactNode;
}

export default function Can({ permission, children, fallback = null }: CanProps) {
  const { hasPermission } = useSession();
  return hasPermission(permission) ? children : fallback;
}
