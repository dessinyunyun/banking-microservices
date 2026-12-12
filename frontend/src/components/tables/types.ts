import React from "react";

export interface Column<T> {
  key: string;
  title: string;

  sortable?: boolean;
  sortKey?: keyof T;
  dataKey?: keyof T;

  align?: "start" | "center" | "end";
  className?: string;

  render?: (row: T) => React.ReactNode;
}
