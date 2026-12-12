import { createContext } from "react";

export interface BreadcrumbRoot {
  label: string;
  path: string;
}

export interface ShellContextValue {
  breadcrumbRoot: BreadcrumbRoot;
}

export const ShellContext = createContext<ShellContextValue | null>(null);
