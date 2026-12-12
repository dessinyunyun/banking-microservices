import type { FormEvent, ReactNode } from "react";

import Label from "../../../components/form/Label";
import DatePicker from "../../../components/form/date-picker";
import Input from "../../../components/form/input/InputField";
import Button from "../../../components/ui/button/Button";

interface UserTableToolbarProps {
  search: string;
  createdFrom: string;
  createdTo: string;
  onSearchChange: (value: string) => void;
  onCreatedFromChange: (value: string) => void;
  onCreatedToChange: (value: string) => void;
  onApply: () => void;
  onReset: () => void;
  headerActions?: ReactNode;
  disabled?: boolean;
  searchLabel?: string;
  searchPlaceholder?: string;
}

export default function UserTableToolbar({
  search,
  createdFrom,
  createdTo,
  onSearchChange,
  onCreatedFromChange,
  onCreatedToChange,
  onApply,
  onReset,
  headerActions,
  disabled = false,
  searchLabel = "Search",
  searchPlaceholder = "Search data",
}: UserTableToolbarProps) {
  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onApply();
  }

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5 dark:border-gray-800 dark:bg-white/[0.03]">
      <form
        className="grid w-full grid-cols-1 gap-4 md:grid-cols-3"
        onSubmit={handleSubmit}
      >
        {headerActions && (
          <div className="flex justify-end md:col-span-3 [&>*]:w-full sm:[&>*]:w-auto">{headerActions}</div>
        )}

        <div>
          <Label htmlFor="table-filter-search">{searchLabel}</Label>
          <Input
            id="table-filter-search"
            name="query"
            type="search"
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder={searchPlaceholder}
            disabled={disabled}
          />
        </div>

        <div>
          <DatePicker
            id="table-filter-created-from"
            name="createdFrom"
            label="Created from"
            placeholder="Select start date"
            value={createdFrom}
            maxDate={createdTo || undefined}
            onValueChange={onCreatedFromChange}
            disabled={disabled}
          />
        </div>

        <div>
          <DatePicker
            id="table-filter-created-to"
            name="createdTo"
            label="Created to"
            placeholder="Select end date"
            value={createdTo}
            minDate={createdFrom || undefined}
            onValueChange={onCreatedToChange}
            disabled={disabled}
          />
        </div>

        <div className="flex flex-col gap-3 sm:flex-row sm:justify-end md:col-span-3">
          <Button type="submit" size="sm" variant="outline" disabled={disabled} className="w-full sm:w-auto">
            Search
          </Button>
          <Button
            type="button"
            size="sm"
            variant="danger"
            onClick={onReset}
            disabled={disabled}
            className="w-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-500 sm:w-auto"
          >
            Clear Filter
          </Button>
        </div>
      </form>
    </div>
  );
}
