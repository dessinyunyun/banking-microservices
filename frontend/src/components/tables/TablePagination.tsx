import Select from "../form/Select";
import Button from "../ui/button/Button";

const defaultPageSizeOptions = [10, 20, 50, 100].map((size) => ({
  value: String(size),
  label: String(size),
}));

interface TablePaginationProps {
  controlId?: string;
  page: number;
  pageSize: number;
  totalElements: number;
  totalPages: number;
  itemLabel?: string;
  onPageChange: (page: number) => void;
  onPageSizeChange: (size: number) => void;
}

export default function TablePagination({
  controlId = "table-page-size",
  page,
  pageSize,
  totalElements,
  totalPages,
  itemLabel = "items",
  onPageChange,
  onPageSizeChange,
}: TablePaginationProps) {
  const firstItem = (page - 1) * pageSize + 1;
  const lastItem = Math.min(page * pageSize, totalElements);

  return (
    <div className="overflow-x-auto pb-1">
      <div className="grid min-w-[720px] grid-cols-[1fr_auto_1fr] items-center gap-6">
        <p className="justify-self-start whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
          Showing {firstItem}-{lastItem} of {totalElements} {itemLabel}
        </p>

        <div className="flex items-center gap-2 justify-self-center">
          <label
            htmlFor={controlId}
            className="text-sm text-gray-500 dark:text-gray-400"
          >
            Rows
          </label>
          <div className="w-21">
            <Select
              id={controlId}
              name="size"
              value={String(pageSize)}
              options={defaultPageSizeOptions}
              onChange={(value) => onPageSizeChange(Number(value))}
            />
          </div>
        </div>

        <div className="flex items-center gap-3 justify-self-end whitespace-nowrap">
          <Button
            size="sm"
            variant="outline"
            disabled={page <= 1}
            onClick={() => onPageChange(page - 1)}
          >
            Previous
          </Button>

          <span className="text-sm text-gray-700 dark:text-gray-300">
            Page {page} of {totalPages}
          </span>

          <Button
            size="sm"
            variant="outline"
            disabled={page >= totalPages}
            onClick={() => onPageChange(page + 1)}
          >
            Next
          </Button>
        </div>
      </div>
    </div>
  );
}
