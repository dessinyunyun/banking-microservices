import { useMemo } from "react";

import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";
import { EyeIcon } from "../../../icons";
import type { Application, ApplicationSortField } from "../types";

interface ApplicationTableProps {
  data: Application[];
  sortBy: ApplicationSortField;
  sortDirection: "asc" | "desc";
  onSort: (column: ApplicationSortField) => void;
  onView: (application: Application) => void;
}

export default function ApplicationTable({
  data,
  sortBy,
  sortDirection,
  onSort,
  onView,
}: ApplicationTableProps) {
  const columns = useMemo<Column<Application>[]>(
    () => [
      {
        key: "name",
        dataKey: "name",
        sortKey: "name",
        title: "Application",
        sortable: true,
        render: (application) => (
          <div>
            <p className="font-medium text-gray-800 dark:text-white/90">
              {application.name}
            </p>
            <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
              Database ID: {application.id}
            </p>
          </div>
        ),
      },
      {
        key: "clientId",
        dataKey: "clientId",
        sortKey: "clientId",
        title: "OAuth client_id",
        sortable: true,
        className: "font-mono text-sm text-gray-600 dark:text-gray-300",
      },
      {
        key: "accessTokenAudience",
        dataKey: "accessTokenAudience",
        title: "Access-token audience",
        className: "font-mono text-sm text-gray-600 dark:text-gray-300",
      },
      {
        key: "isActive",
        dataKey: "isActive",
        title: "Status",
        align: "center",
        render: (application) => (
          <Badge color={application.isActive ? "success" : "error"} size="sm">
            {application.isActive ? "Active" : "Inactive"}
          </Badge>
        ),
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        render: (application) => (
          <TableActionButton
            label={`Open ${application.name}`}
            onClick={() => onView(application)}
          >
            <EyeIcon className="size-4" />
          </TableActionButton>
        ),
      },
    ],
    [onView],
  );

  return (
    <DataTable
      columns={columns}
      data={data}
      rowKey="id"
      sortColumn={sortBy}
      sortDirection={sortDirection}
      onSort={(column) => {
        if (column === "name" || column === "clientId") onSort(column);
      }}
    />
  );
}
