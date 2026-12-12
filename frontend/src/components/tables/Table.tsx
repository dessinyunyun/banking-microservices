import { Table } from "../ui/table";

import TableHeader from "./TableHeader";
import TableBody from "./TableBody";

import { Column } from "./types";

interface Props<T> {
  columns: Column<T>[];
  data: T[];
  rowKey: keyof T;
  sortColumn?: keyof T;
  sortDirection: "asc" | "desc";
  onSort: (column: keyof T) => void;
}

export default function DataTable<T>({
  columns,
  data,
  rowKey,
  sortColumn,
  sortDirection,
  onSort,
}: Props<T>) {
  return (
    <div className="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-white/[0.05] dark:bg-white/[0.03]">
      <div className="max-w-full overflow-x-auto">
        <Table>
          <TableHeader
            columns={columns}
            sortColumn={sortColumn}
            sortDirection={sortDirection}
            onSort={onSort}
          />

          <TableBody columns={columns} data={data} rowKey={rowKey} />
        </Table>
      </div>
    </div>
  );
}
