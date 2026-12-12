import { TableHeader, TableRow } from "../ui/table";

import SortableHeader from "./SortableHeader";
import { Column } from "./types";

interface Props<T> {
  columns: Column<T>[];

  sortColumn?: keyof T;

  sortDirection: "asc" | "desc";

  onSort: (column: keyof T) => void;
}

export default function TableHeaderComponent<T>({
  columns,
  sortColumn,
  sortDirection,
  onSort,
}: Props<T>) {
  return (
    <TableHeader className="border-b border-gray-100 dark:border-white/[0.05]">
      <TableRow>
        {columns.map((column) => (
          <SortableHeader
            key={String(column.key)}
            title={column.title}
            sortable={column.sortable}
            align={column.align}
            direction={sortColumn === column.sortKey ? sortDirection : null}
            onSort={
              column.sortKey ? () => onSort(column.sortKey as keyof T) : undefined
            }
          />
        ))}
      </TableRow>
    </TableHeader>
  );
}
