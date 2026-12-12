import { useState } from "react";
import { useNavigate } from "react-router";

import DataState from "../../../components/common/DataState";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import SearchTableToolbar from "../../../components/tables/SearchTableToolbar";
import TablePagination from "../../../components/tables/TablePagination";
import Label from "../../../components/form/Label";
import Select from "../../../components/form/Select";
import usePagination from "../../../hooks/usePagination";
import ApplicationTable from "../components/ApplicationTable";
import useApplications from "../hooks/useApplications";
import type { ApplicationSortField } from "../types";

interface SortState { by: ApplicationSortField; direction: "asc" | "desc" }
type StatusFilter = "ALL" | "ACTIVE" | "INACTIVE";
const initialSort: SortState = { by: "name", direction: "asc" };
const statusOptions = [
  { value: "ALL", label: "All statuses" },
  { value: "ACTIVE", label: "Active" },
  { value: "INACTIVE", label: "Inactive" },
];

export default function ApplicationListPage() {
  const navigate = useNavigate();
  const {
    page,
    pageSize,
    setPage,
    setPageSize,
    resetPage,
    resetPagination,
  } = usePagination();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<StatusFilter>("ALL");
  const [isActive, setIsActive] = useState<boolean | undefined>();
  const [sort, setSort] = useState<SortState>(initialSort);
  const { applications, totalElements, totalPages, loading, error, reload } =
    useApplications({
      page,
      size: pageSize,
      query: query || undefined,
      isActive,
      sortBy: sort.by,
      sortDir: sort.direction,
    });

  function handleSort(column: ApplicationSortField) {
    resetPage();
    setSort((current) => ({ by: column, direction: column === current.by && current.direction === "asc" ? "desc" : "asc" }));
  }

  return (
    <>
      <PageMeta title="Applications" description="Manage OIDC applications." />
      <PageBreadcrumb pageTitle="Applications" />
      <div className="space-y-5 sm:space-y-6">
        <header>
          <h1 id="applications-title" className="text-2xl font-semibold text-gray-800 dark:text-white/90">Applications</h1>
          <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Manage OIDC applications.</p>
        </header>
        <SearchTableToolbar
          search={search}
          label="Search applications"
          placeholder="Search name, OAuth client_id, or audience"
          disabled={loading}
          onSearchChange={setSearch}
          onApply={() => {
            resetPage();
            setQuery(search.trim());
            setIsActive(status === "ALL" ? undefined : status === "ACTIVE");
          }}
          onReset={() => {
            setSearch("");
            setQuery("");
            setStatus("ALL");
            setIsActive(undefined);
            setSort(initialSort);
            resetPagination();
          }}
          headerActions={
            <div className="min-w-40">
              <Label htmlFor="application-status">Status</Label>
              <Select
                id="application-status"
                value={status}
                options={statusOptions}
                disabled={loading}
                onChange={(value) => {
                  if (value === "ALL" || value === "ACTIVE" || value === "INACTIVE") setStatus(value);
                }}
              />
            </div>
          }
        />

        <section aria-labelledby="applications-title" className="space-y-6 rounded-2xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-white/[0.03] sm:p-6">
          {loading ? (
            <DataState type="loading" message="Loading applications..." />
          ) : error ? (
            <DataState
              type="error"
              message={error}
              actionLabel="Try again"
              onAction={reload}
            />
          ) : applications.length === 0 ? (
            <DataState
              type="empty"
              message={
                query
                  ? "No applications match this search."
                  : "No OIDC applications are registered."
              }
            />
          ) : (
            <ApplicationTable
              data={applications}
              sortBy={sort.by}
              sortDirection={sort.direction}
              onSort={handleSort}
              onView={(application) =>
                navigate(`/applications/${application.id}`)
              }
            />
          )}

          {!loading && !error && totalElements > 0 && (
            <TablePagination
              page={page}
              pageSize={pageSize}
              totalElements={totalElements}
              totalPages={totalPages}
              itemLabel="applications"
              onPageChange={setPage}
              onPageSizeChange={setPageSize}
            />
          )}
        </section>
      </div>
    </>
  );
}
