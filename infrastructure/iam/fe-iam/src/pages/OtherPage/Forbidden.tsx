import { Link } from "react-router";

import PageMeta from "../../components/common/PageMeta";

export default function Forbidden() {
  return (
    <>
      <PageMeta
        title="Access Denied"
        description="You do not have permission to access this page"
      />
      <div className="flex min-h-[60vh] flex-col items-center justify-center px-6 text-center">
        <p className="text-sm font-semibold uppercase tracking-wider text-brand-500">
          Error 403
        </p>
        <h1 className="mt-3 text-3xl font-bold text-gray-900 dark:text-white">
          Access denied
        </h1>
        <p className="mt-3 max-w-md text-gray-500 dark:text-gray-400">
          Your account does not have the required role or permission to view
          this page.
        </p>
        <Link
          to="/"
          className="mt-6 inline-flex items-center justify-center rounded-lg bg-brand-500 px-5 py-3 text-sm font-medium text-white hover:bg-brand-600"
        >
          Back to dashboard
        </Link>
      </div>
    </>
  );
}
