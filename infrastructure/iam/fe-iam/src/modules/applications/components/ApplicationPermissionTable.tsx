import { useMemo } from "react";

import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";
import { PencilIcon, TrashBinIcon } from "../../../icons";
import type { ApplicationPermission } from "../types";

interface ApplicationPermissionTableProps {
  data: ApplicationPermission[];
  sortDirection: "asc" | "desc";
  canEdit: boolean;
  canDelete: boolean;
  onSort: () => void;
  onEdit: (permission: ApplicationPermission) => void;
  onDelete: (permission: ApplicationPermission) => void;
}

export default function ApplicationPermissionTable({
  data,
  sortDirection,
  canEdit,
  canDelete,
  onSort,
  onEdit,
  onDelete,
}: ApplicationPermissionTableProps) {
  const columns = useMemo<Column<ApplicationPermission>[]>(
    () => [
      {
        key: "name",
        dataKey: "name",
        sortKey: "name",
        title: "Permission",
        sortable: true,
        render: (permission) => (
          <div>
            <p className="font-mono font-medium text-gray-800 dark:text-white/90">
              {permission.name}
            </p>
            <p className="mt-1 max-w-md text-xs text-gray-500 dark:text-gray-400">
              {permission.description || "No description"}
            </p>
          </div>
        ),
      },
      {
        key: "roleCount",
        dataKey: "roleCount",
        title: "Roles",
        align: "center",
        render: (permission) => (
          <Badge color="info" size="sm">{permission.roleCount}</Badge>
        ),
      },
      {
        key: "isActive",
        dataKey: "isActive",
        title: "Status",
        align: "center",
        render: (permission) => (
          <Badge color={permission.isActive ? "success" : "error"} size="sm">
            {permission.isActive ? "Active" : "Inactive"}
          </Badge>
        ),
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        render: (permission) => (
          <div className="flex items-center justify-center gap-1">
            {canEdit && (
              <TableActionButton
                label={`Edit ${permission.name}`}
                onClick={() => onEdit(permission)}
              >
                <PencilIcon className="size-4" />
              </TableActionButton>
            )}
            {canDelete && (
              <TableActionButton
                label={`Delete ${permission.name}`}
                tone="danger"
                onClick={() => onDelete(permission)}
              >
                <TrashBinIcon className="size-4" />
              </TableActionButton>
            )}
          </div>
        ),
      },
    ],
    [canDelete, canEdit, onDelete, onEdit],
  );

  return (
    <DataTable
      columns={columns}
      data={data}
      rowKey="id"
      sortColumn="name"
      sortDirection={sortDirection}
      onSort={(column) => {
        if (column === "name") onSort();
      }}
    />
  );
}
