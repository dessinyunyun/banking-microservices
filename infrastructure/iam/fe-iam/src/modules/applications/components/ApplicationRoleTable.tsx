import { useMemo } from "react";

import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";
import { LockIcon, PencilIcon, TrashBinIcon } from "../../../icons";
import type { ApplicationRole } from "../types";

interface ApplicationRoleTableProps {
  data: ApplicationRole[];
  sortDirection: "asc" | "desc";
  canEdit: boolean;
  canDelete: boolean;
  canAssignPermissions: boolean;
  onSort: () => void;
  onEdit: (role: ApplicationRole) => void;
  onDelete: (role: ApplicationRole) => void;
  onManagePermissions: (role: ApplicationRole) => void;
}

export default function ApplicationRoleTable({
  data,
  sortDirection,
  canEdit,
  canDelete,
  canAssignPermissions,
  onSort,
  onEdit,
  onDelete,
  onManagePermissions,
}: ApplicationRoleTableProps) {
  const columns = useMemo<Column<ApplicationRole>[]>(
    () => [
      {
        key: "name",
        dataKey: "name",
        sortKey: "name",
        title: "Role",
        sortable: true,
        render: (role) => (
          <div>
            <p className="font-medium text-gray-800 dark:text-white/90">
              {role.name}
            </p>
            <p className="mt-1 max-w-md text-xs text-gray-500 dark:text-gray-400">
              {role.description || "No description"}
            </p>
          </div>
        ),
      },
      {
        key: "permissionCount",
        dataKey: "permissionCount",
        title: "Permissions",
        align: "center",
        render: (role) => (
          <Badge color="info" size="sm">{role.permissionCount}</Badge>
        ),
      },
      {
        key: "isActive",
        dataKey: "isActive",
        title: "Status",
        align: "center",
        render: (role) => (
          <Badge color={role.isActive ? "success" : "error"} size="sm">
            {role.isActive ? "Active" : "Inactive"}
          </Badge>
        ),
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        render: (role) => (
          <div className="flex items-center justify-center gap-1">
            {canAssignPermissions && (
              <TableActionButton
                label={`Manage permissions for ${role.name}`}
                onClick={() => onManagePermissions(role)}
              >
                <LockIcon className="size-4" />
              </TableActionButton>
            )}
            {canEdit && (
              <TableActionButton
                label={`Edit ${role.name}`}
                onClick={() => onEdit(role)}
              >
                <PencilIcon className="size-4" />
              </TableActionButton>
            )}
            {canDelete && (
              <TableActionButton
                label={`Delete ${role.name}`}
                tone="danger"
                onClick={() => onDelete(role)}
              >
                <TrashBinIcon className="size-4" />
              </TableActionButton>
            )}
          </div>
        ),
      },
    ],
    [
      canAssignPermissions,
      canDelete,
      canEdit,
      onDelete,
      onEdit,
      onManagePermissions,
    ],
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
