import { useMemo } from "react";

import DataTable from "../../../components/tables/Table";
import TableActionButton from "../../../components/tables/TableActionButton";
import type { Column } from "../../../components/tables/types";
import { TrashBinIcon } from "../../../icons";
import type { UserRoleAssignment } from "../types";

interface UserRoleAssignmentTableProps {
  data: UserRoleAssignment[];
  canRemove: boolean;
  onRemove: (assignment: UserRoleAssignment) => void;
}

export default function UserRoleAssignmentTable({
  data,
  canRemove,
  onRemove,
}: UserRoleAssignmentTableProps) {
  const columns = useMemo<Column<UserRoleAssignment>[]>(
    () => [
      {
        key: "username",
        dataKey: "username",
        title: "User",
        className: "font-medium text-gray-800 dark:text-white/90",
      },
      {
        key: "roleName",
        dataKey: "roleName",
        title: "Application role",
        className: "font-mono text-sm text-gray-600 dark:text-gray-300",
      },
      {
        key: "actions",
        title: "Actions",
        align: "center",
        render: (assignment) =>
          canRemove ? (
            <TableActionButton
              label={`Remove ${assignment.roleName} from ${assignment.username}`}
              tone="danger"
              onClick={() => onRemove(assignment)}
            >
              <TrashBinIcon className="size-4" />
            </TableActionButton>
          ) : null,
      },
    ],
    [canRemove, onRemove],
  );

  return (
    <DataTable
      columns={columns}
      data={data}
      rowKey="id"
      sortDirection="asc"
      onSort={() => undefined}
    />
  );
}
