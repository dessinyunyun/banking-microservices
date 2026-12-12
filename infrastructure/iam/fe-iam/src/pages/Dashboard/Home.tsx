import { Link } from "react-router";

import PageMeta from "../../components/common/PageMeta";
import { appConfig } from "../../config/app";
import usePermission from "../../hooks/usePermission";
import { GroupIcon, LockIcon, TableIcon } from "../../icons";
import { permissionRoutes } from "../../modules/permissions/routes";
import { roleRoutes } from "../../modules/roles/routes";
import { userRoutes } from "../../modules/users/routes";
import useSession from "../../session/useSession";

const iamAreas = [
  {
    route: userRoutes[0],
    title: "Users",
    description: "Manage IAM identities and user-role assignments.",
    icon: TableIcon,
  },
  {
    route: roleRoutes[0],
    title: "Roles",
    description: "Manage roles and their permission assignments.",
    icon: GroupIcon,
  },
  {
    route: permissionRoutes[0],
    title: "Permissions",
    description: "Review and maintain the available IAM permissions.",
    icon: LockIcon,
  },
] as const;

export default function Home() {
  const { principal } = useSession();
  const { canAccess } = usePermission();
  const accessibleAreas = iamAreas.filter(({ route }) =>
    canAccess(route.access),
  );

  return (
    <>
      <PageMeta
        title="Dashboard"
        description="IAM administration dashboard."
      />
      <section className="rounded-2xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-white/[0.03] sm:p-8">
        <p className="text-sm font-medium text-brand-500">{appConfig.name}</p>
        <h1 className="mt-2 text-2xl font-semibold text-gray-900 dark:text-white sm:text-3xl">
          Identity and access administration
        </h1>
        <p className="mt-3 max-w-2xl text-sm leading-6 text-gray-500 dark:text-gray-400">
          {principal
            ? `Signed in as ${principal.username}. Manage the IAM resources available to your account.`
            : "Manage users, roles, permissions, and their assignments."}
        </p>
      </section>

      <section className="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {accessibleAreas.map(({ route, title, description, icon: Icon }) => (
          <Link
            key={route.id}
            to={route.path}
            className="group rounded-2xl border border-gray-200 bg-white p-6 transition hover:border-brand-300 hover:shadow-theme-sm dark:border-gray-800 dark:bg-white/[0.03] dark:hover:border-brand-700"
          >
            <span className="flex size-11 items-center justify-center rounded-xl bg-brand-50 text-brand-500 dark:bg-brand-500/10">
              <Icon className="size-6" />
            </span>
            <h2 className="mt-5 text-lg font-semibold text-gray-900 group-hover:text-brand-500 dark:text-white">
              {title}
            </h2>
            <p className="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">
              {description}
            </p>
          </Link>
        ))}
        {accessibleAreas.length === 0 && (
          <div className="rounded-2xl border border-gray-200 bg-white p-6 text-sm text-gray-500 dark:border-gray-800 dark:bg-white/[0.03] dark:text-gray-400 md:col-span-2 xl:col-span-3">
            No IAM administration areas are available to this account.
          </div>
        )}
      </section>
    </>
  );
}
