import type { FormEvent, ReactNode } from "react";

import Label from "../form/Label";
import Input from "../form/input/InputField";
import Button from "../ui/button/Button";

interface SearchTableToolbarProps {
  search: string;
  onSearchChange: (value: string) => void;
  onApply: () => void;
  onReset: () => void;
  headerActions?: ReactNode;
  disabled?: boolean;
  label: string;
  placeholder: string;
}

export default function SearchTableToolbar({
  search,
  onSearchChange,
  onApply,
  onReset,
  headerActions,
  disabled = false,
  label,
  placeholder,
}: SearchTableToolbarProps) {
  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onApply();
  }

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5 dark:border-gray-800 dark:bg-white/[0.03]">
      <form className="space-y-4" onSubmit={handleSubmit}>
        {headerActions && (
          <div className="flex justify-end [&>*]:w-full sm:[&>*]:w-auto">
            {headerActions}
          </div>
        )}
        <div>
          <Label htmlFor="rbac-table-search">{label}</Label>
          <Input
            id="rbac-table-search"
            name="query"
            type="search"
            value={search}
            placeholder={placeholder}
            disabled={disabled}
            onChange={(event) => onSearchChange(event.target.value)}
          />
        </div>
        <div className="flex flex-col gap-3 sm:flex-row sm:justify-end">
          <Button type="submit" size="sm" variant="outline" disabled={disabled} className="w-full sm:w-auto">
            Search
          </Button>
          <Button
            type="button"
            size="sm"
            variant="danger"
            disabled={disabled}
            onClick={onReset}
            className="w-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-500 sm:w-auto"
          >
            Clear Filter
          </Button>
        </div>
      </form>
    </div>
  );
}
