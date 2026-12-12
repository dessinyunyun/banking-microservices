import { TableBody, TableRow, TableCell } from "../ui/table";

import { Column } from "./types";

interface Props<T> {
  columns: Column<T>[];
  data: T[];
  rowKey: keyof T;
}

export default function TableBodyComponent<T>({
  columns,
  data,
  rowKey,
}: Props<T>) {
  const alignmentClasses = {
    start: "text-start",
    center: "text-center",
    end: "text-end",
  } as const;

  return (
    <TableBody className="divide-y divide-gray-100 dark:divide-white/[0.05]">
      {data.map((row) => (
        <TableRow key={String(row[rowKey])}>
          {columns.map((column) => (
            <TableCell
              key={String(column.key)}
              className={`px-5 py-4 text-theme-sm ${alignmentClasses[column.align ?? "start"]} ${column.className ?? ""}`}
            >
              {column.render
                ? column.render(row)
                : column.dataKey
                  ? String(row[column.dataKey])
                  : null}
            </TableCell>
          ))}
        </TableRow>
      ))}
    </TableBody>
  );
}
