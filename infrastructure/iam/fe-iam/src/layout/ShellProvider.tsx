import type { ReactNode } from "react";

import { ShellContext, type BreadcrumbRoot } from "./shell-context";

interface ShellProviderProps {
  breadcrumbRoot: BreadcrumbRoot;
  children: ReactNode;
}

export default function ShellProvider({
  breadcrumbRoot,
  children,
}: ShellProviderProps) {
  return (
    <ShellContext.Provider value={{ breadcrumbRoot }}>
      {children}
    </ShellContext.Provider>
  );
}
