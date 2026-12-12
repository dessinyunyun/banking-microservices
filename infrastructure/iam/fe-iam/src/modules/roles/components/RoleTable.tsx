import { useMemo } from "react";

import { EyeIcon, LockIcon, PencilIcon, TrashBinIcon } from "../../../icons";
import type { Role, RoleSortField } from "../types";
import { formatDateTime } from "../../../utils/date";
import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";

interface RoleTableProps {
  data: Role[];
  sortBy: RoleSortField;
  sortDirection: "asc" | "desc";
  canEdit: boolean;
  canDelete: boolean;
  canAssignPermission: boolean;
  onSort: (column: RoleSortField) => void;
  onView: (role: Role) => void;
  onEdit: (role: Role) => void;
  onDelete: (role: Role) => void;
  onAssignPermission: (role: Role) => void;
}

export default function RoleTable(props: RoleTableProps) {
  const {
    data,
    sortBy,
    sortDirection,
    canEdit,
    canDelete,
    canAssignPermission,
    onSort,
    onView,
    onEdit,
    onDelete,
    onAssignPermission,
  } = props;

  const columns = useMemo<Column<Role>[]>(
    () => [
      {
        key: "name",
        dataKey: "name",
        title: "Role",
        render: (role) => (
          <div>
            <p className="font-medium text-gray-800 dark:text-white/90">{role.name}</p>
            <p className="mt-1 max-w-xs truncate text-xs text-gray-500 dark:text-gray-400">{role.description || "No description"}</p>
          </div>
        ),
      },
      {
        key: "permissionCount",
        dataKey: "permissionCount",
        title: "Permissions",
        align: "center",
        render: (role) => <Badge size="sm" color="info">{role.permissionCount}</Badge>,
      },
      {
        key: "userCount",
        dataKey: "userCount",
        title: "Users",
        align: "center",
        render: (role) => <Badge size="sm" color="light">{role.userCount}</Badge>,
      },
      {
        key: "createdAt",
        dataKey: "createdAt",
        sortKey: "createdAt",
        title: "Created",
        sortable: true,
        className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
        render: (role) => formatDateTime(role.createdAt),
      },
      {
        key: "updatedAt",
        dataKey: "updatedAt",
        sortKey: "updatedAt",
        title: "Updated",
        sortable: true,
        className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
        render: (role) => formatDateTime(role.updatedAt),
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        className: "whitespace-nowrap",
        render: (role) => (
          <div className="flex items-center justify-center gap-1">
            <TableActionButton label={`View ${role.name}`} onClick={() => onView(role)}>
              <EyeIcon className="size-4" />
            </TableActionButton>
            {canEdit && (
              <TableActionButton label={`Edit ${role.name}`} onClick={() => onEdit(role)}>
                <PencilIcon className="size-4" />
              </TableActionButton>
            )}
            {canAssignPermission && (
              <TableActionButton label={`Assign permissions to ${role.name}`} onClick={() => onAssignPermission(role)}>
                <LockIcon className="size-4" />
              </TableActionButton>
            )}
            {canDelete && (
              <TableActionButton label={`Delete ${role.name}`} tone="danger" onClick={() => onDelete(role)}>
                <TrashBinIcon className="size-4" />
              </TableActionButton>
            )}
          </div>
        ),
      },
    ],
    [canAssignPermission, canDelete, canEdit, onAssignPermission, onDelete, onEdit, onView],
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
