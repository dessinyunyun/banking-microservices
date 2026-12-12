import { useMemo } from "react";

import { EyeIcon, PencilIcon, TrashBinIcon, UserIcon } from "../../../icons";
import { User } from "../types";
import { formatDateTime } from "../../../utils/date";
import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import { Column } from "../../../components/tables/types";
import Badge from "../../../components/ui/badge/Badge";

const baseColumns: Column<User>[] = [
  {
    key: "username",
    dataKey: "username",
    title: "User",
    render: (user) => (
      <div className="flex items-center gap-3">
        <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-50 font-medium uppercase text-brand-600 dark:bg-brand-500/15 dark:text-brand-400">
          {user.username.charAt(0)}
        </div>
        <span className="font-medium text-gray-800 dark:text-white/90">
          {user.username}
        </span>
      </div>
    ),
  },
  {
    key: "roles",
    dataKey: "roles",
    title: "Roles",
    render: (user) => (
      <div className="flex min-w-44 flex-wrap gap-1.5">
        {user.roles?.length ? (
          <>
            {user.roles.slice(0, 2).map((role) => (
              <Badge key={role.id} size="sm" color="primary">
                {role.name}
              </Badge>
            ))}
            {user.roles.length > 2 && (
              <Badge size="sm" color="light">+{user.roles.length - 2}</Badge>
            )}
          </>
        ) : (
          <span className="text-sm text-gray-400">No roles</span>
        )}
      </div>
    ),
  },
  {
    key: "createdAt",
    dataKey: "createdAt",
    sortKey: "createdAt",
    title: "Created",
    sortable: true,
    className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
    render: (user) => formatDateTime(user.createdAt),
  },
  {
    key: "updatedAt",
    dataKey: "updatedAt",
    sortKey: "updatedAt",
    title: "Updated",
    sortable: true,
    className: "whitespace-nowrap text-gray-500 dark:text-gray-400",
    render: (user) => formatDateTime(user.updatedAt),
  },
];

interface UserTableProps {
  data: User[];
  sortBy: "createdAt" | "updatedAt";
  sortDirection: "asc" | "desc";
  canEdit: boolean;
  canDelete: boolean;
  canAssignRole: boolean;
  onSort: (column: "createdAt" | "updatedAt") => void;
  onView: (user: User) => void;
  onEdit: (user: User) => void;
  onDelete: (user: User) => void;
  onAssignRole: (user: User) => void;
}

export default function UserTable({
  data,
  sortBy,
  sortDirection,
  canEdit,
  canDelete,
  canAssignRole,
  onSort,
  onView,
  onEdit,
  onDelete,
  onAssignRole,
}: UserTableProps) {
  const columns = useMemo<Column<User>[]>(() => {
    return [
      ...baseColumns,
      {
        key: "actions",
        title: "Actions",
        align: "center",
        className: "whitespace-nowrap",
        render: (user) => (
          <div className="flex items-center justify-center gap-1">
            <TableActionButton
              label={`View ${user.username}`}
              onClick={() => onView(user)}
            >
              <EyeIcon className="size-4" />
            </TableActionButton>
            {canEdit && (
              <TableActionButton
                label={`Edit ${user.username}`}
                onClick={() => onEdit(user)}
              >
                <PencilIcon className="size-4" />
              </TableActionButton>
            )}
            {canAssignRole && (
              <TableActionButton
                label={`Assign role to ${user.username}`}
                onClick={() => onAssignRole(user)}
              >
                <UserIcon className="size-4" />
              </TableActionButton>
            )}
            {canDelete && (
              <TableActionButton
                label={`Delete ${user.username}`}
                tone="danger"
                onClick={() => onDelete(user)}
              >
                <TrashBinIcon className="size-4" />
              </TableActionButton>
            )}
          </div>
        ),
      },
    ];
  }, [
    canAssignRole,
    canDelete,
    canEdit,
    onAssignRole,
    onDelete,
    onEdit,
    onView,
  ]);

  return (
    <DataTable
      columns={columns}
      data={data}
      rowKey="id"
      sortColumn={sortBy}
      sortDirection={sortDirection}
      onSort={(column) => {
        if (column === "createdAt" || column === "updatedAt") {
          onSort(column);
        }
      }}
    />
  );
}
