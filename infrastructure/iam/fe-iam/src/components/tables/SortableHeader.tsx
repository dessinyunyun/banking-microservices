import { ChevronDownIcon, ChevronUpIcon } from "../../icons";
import { TableCell } from "../ui/table";

interface Props {
  title: string;
  sortable?: boolean;
  align?: "start" | "center" | "end";
  direction?: "asc" | "desc" | null;
  onSort?: () => void;
}

export default function SortableHeader({
  title,
  sortable,
  align = "start",
  direction,
  onSort,
}: Props) {
  const alignment = {
    start: { cell: "text-start", content: "justify-start" },
    center: { cell: "text-center", content: "justify-center" },
    end: { cell: "text-end", content: "justify-end" },
  }[align];

  return (
    <TableCell
      isHeader
      className={`px-5 py-3 text-theme-xs font-medium text-gray-500 dark:text-gray-400 ${alignment.cell}`}
    >
      <div className={`flex items-center gap-2 ${alignment.content}`}>
        <span>{title}</span>
        {sortable && (
          <button
            type="button"
            onClick={onSort}
            className="flex size-6 flex-col items-center justify-center rounded text-gray-300 transition hover:bg-gray-100 hover:text-gray-500 focus:outline-hidden focus:ring-2 focus:ring-brand-500/20 dark:text-gray-600 dark:hover:bg-white/[0.05]"
            aria-label={`Sort by ${title}${direction ? `, currently ${direction}ending` : ""}`}
          >
            <ChevronUpIcon
              className={`-mb-0.5 size-3 ${direction === "asc" ? "text-brand-500" : ""}`}
            />
            <ChevronDownIcon
              className={`-mt-0.5 size-3 ${direction === "desc" ? "text-brand-500" : ""}`}
            />
          </button>
        )}
      </div>
    </TableCell>
  );
}
