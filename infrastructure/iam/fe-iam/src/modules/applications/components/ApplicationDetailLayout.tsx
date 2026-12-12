import { NavLink, Outlet, useNavigate, useParams } from "react-router";

import DataState from "../../../components/common/DataState";
import PageBreadcrumb from "../../../components/common/PageBreadCrumb";
import PageMeta from "../../../components/common/PageMeta";
import Badge from "../../../components/ui/badge/Badge";
import usePermission from "../../../hooks/usePermission";
import useApplication from "../hooks/useApplication";
import {
  applicationPermissionPermissions,
  applicationRolePermissions,
} from "../permissions";

export default function ApplicationDetailLayout() {
  const navigate = useNavigate();
  const { applicationId = "" } = useParams();
  const { hasPermission } = usePermission();
  const { application, loading, error, reload } = useApplication(applicationId);

  if (loading) {
    return <DataState type="loading" message="Loading application..." />;
  }
  if (error || !application) {
    return (
      <DataState
        type="error"
        message={error || "Application not found."}
        actionLabel="Try again"
        onAction={reload}
      />
    );
  }

  const basePath = `/applications/${application.id}`;
  const tabs = [
    { id: "overview", label: "Overview", path: basePath, end: true, visible: true },
    {
      id: "roles",
      label: "Roles",
      path: `${basePath}/roles`,
      end: false,
      visible: hasPermission(applicationRolePermissions.read),
    },
    {
      id: "permissions",
      label: "Permissions",
      path: `${basePath}/permissions`,
      end: false,
      visible: hasPermission(applicationPermissionPermissions.read),
    },
    {
      id: "assignments",
      label: "User Assignments",
      path: `${basePath}/assignments`,
      end: false,
      visible: true,
    },
  ] as const;

  return (
    <>
      <PageMeta
        title={`${application.name} | Applications`}
        description={`Manage authorization for ${application.name}.`}
      />
      <PageBreadcrumb
        pageTitle={application.name}
        backLabel="Applications"
        onBack={() => navigate("/applications")}
      />

      <div className="space-y-5 sm:space-y-6">
        <div className="rounded-2xl border border-gray-200 bg-white px-5 py-5 dark:border-gray-800 dark:bg-white/[0.03] sm:px-6">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <div className="flex flex-wrap items-center gap-3">
                <h1 className="text-xl font-semibold text-gray-800 dark:text-white/90">
                  {application.name}
                </h1>
                <Badge color={application.isActive ? "success" : "error"} size="sm">
                  {application.isActive ? "Active" : "Inactive"}
                </Badge>
              </div>
              <p className="mt-2 font-mono text-sm text-gray-500 dark:text-gray-400">
                OAuth client_id: {application.clientId}
              </p>
            </div>
          </div>

          <nav
            aria-label="Application sections"
            className="mt-6 flex gap-1 overflow-x-auto border-b border-gray-200 dark:border-gray-800"
          >
            {tabs
              .filter((tab) => tab.visible)
              .map((tab) => (
                <NavLink
                  key={tab.id}
                  to={tab.path}
                  end={tab.end}
                  className={({ isActive }) =>
                    `whitespace-nowrap border-b-2 px-4 py-3 text-sm font-medium transition-colors ${
                      isActive
                        ? "border-brand-500 text-brand-600 dark:text-brand-400"
                        : "border-transparent text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-white/90"
                    }`
                  }
                >
                  {tab.label}
                </NavLink>
              ))}
          </nav>
        </div>

        <Outlet context={{ application }} />
      </div>
    </>
  );
}
