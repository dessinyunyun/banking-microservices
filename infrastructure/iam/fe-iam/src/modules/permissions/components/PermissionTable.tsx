import { useMemo } from "react";

import { EyeIcon, PencilIcon, TrashBinIcon } from "../../../icons";
import type {
  Permission,
  PermissionSortField,
} from "../types";
import { formatDateTime } from "../../../utils/date";
import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";

interface PermissionTableProps {
  data: Permission[];
  sortBy: PermissionSortField;
  sortDirection: "asc" | "desc";
  canEdit: boolean;
  canDelete: boolean;
  onSort: (column: PermissionSortField) => void;
  onView: (permission: Permission) => void;
  onEdit: (permission: Permission) => void;
  onDelete: (permission: Permission) => void;
}

export default function PermissionTable(props: PermissionTableProps) {
  const { data, sortBy, sortDirection, canEdit, canDelete, onSort, onView, onEdit, onDelete } = props;
  const columns = useMemo<Column<Permission>[]>(
    () => [
      {
        key: "name",
        dataKey: "name",
        title: "Permission",
        render: (permission) => (
          <div>
            <p className="font-medium text-gray-800 dark:text-white/90">{permission.name}</p>
            <p className="mt-1 max-w-sm truncate text-xs text-gray-500 dark:text-gray-400">{permission.description || "No description"}</p>
          </div>
        ),
      },
      {
        key: "module",
        dataKey: "module",
        title: "Module",
        render: (permission) => <Badge size="sm" color="info">{permission.module}</Badge>,
      },
      {
        key: "createdAt",
        dataKey: "createdAt",
        sortKey: "createdAt",
        title: "Created",
        sortable: true,
        className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
        render: (permission) => formatDateTime(permission.createdAt),
      },
      {
        key: "updatedAt",
        dataKey: "updatedAt",
        sortKey: "updatedAt",
        title: "Updated",
        sortable: true,
        className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
        render: (permission) => formatDateTime(permission.updatedAt),
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        className: "whitespace-nowrap",
        render: (permission) => (
          <div className="flex items-center justify-center gap-1">
            <TableActionButton label={`View ${permission.name}`} onClick={() => onView(permission)}>
              <EyeIcon className="size-4" />
            </TableActionButton>
            {canEdit && (
              <TableActionButton label={`Edit ${permission.name}`} onClick={() => onEdit(permission)}>
                <PencilIcon className="size-4" />
              </TableActionButton>
            )}
            {canDelete && (
              <TableActionButton label={`Delete ${permission.name}`} tone="danger" onClick={() => onDelete(permission)}>
                <TrashBinIcon className="size-4" />
              </TableActionButton>
            )}
          </div>
        ),
      },
    ],
    [canDelete, canEdit, onDelete, onEdit, onView],
  );

  return (
    <DataTable
      columns={columns}
      data={data}
      rowKey="id"
      sortColumn={sortBy}
      sortDirection={sortDirection}
      onSort={(column) => {
        if (column === "createdAt" || column === "updatedAt") onSort(column);
      }}
    />
  );
}
