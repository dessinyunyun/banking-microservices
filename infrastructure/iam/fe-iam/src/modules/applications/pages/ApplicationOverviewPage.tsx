import ComponentCard from "../../../components/common/ComponentCard";
import DetailItem from "../../../components/common/DetailItem";
import Badge from "../../../components/ui/badge/Badge";
import useApplicationContext from "../hooks/useApplicationContext";

function ValueList({ values, empty }: { values: string[]; empty: string }) {
  return values.length ? (
    <div className="flex flex-col gap-2">
      {values.map((value) => (
        <code
          key={value}
          className="break-all rounded-lg bg-gray-50 px-3 py-2 text-xs text-gray-700 dark:bg-white/[0.04] dark:text-gray-300"
        >
          {value}
        </code>
      ))}
    </div>
  ) : (
    <p className="text-sm text-gray-400">{empty}</p>
  );
}

export default function ApplicationOverviewPage() {
  const { application } = useApplicationContext();

  return (
    <>
      <ComponentCard
        title="OIDC Registration"
        desc="Protocol metadata is read-only in this administration phase."
      >
        <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-3">
          <DetailItem label="Application name" value={application.name} />
          <DetailItem label="Database application ID" value={application.id} />
          <DetailItem label="OAuth client_id" value={application.clientId} />
          <DetailItem
            label="Access-token audience"
            value={application.accessTokenAudience}
          />
          <div>
            <p className="mb-2 text-xs text-gray-500 dark:text-gray-400">
              Status
            </p>
            <Badge color={application.isActive ? "success" : "error"} size="sm">
              {application.isActive ? "Active" : "Inactive"}
            </Badge>
          </div>
        </div>
      </ComponentCard>

      <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
        <ComponentCard title="Redirect URIs">
          <ValueList
            values={application.redirectUris}
            empty="No redirect URIs registered."
          />
        </ComponentCard>
        <ComponentCard title="Post-logout redirect URIs">
          <ValueList
            values={application.postLogoutRedirectUris}
            empty="No post-logout redirect URIs registered."
          />
        </ComponentCard>
      </div>

      <ComponentCard title="Allowed scopes">
        {application.allowedScopes.length ? (
          <div className="flex flex-wrap gap-2">
            {application.allowedScopes.map((scope) => (
              <Badge key={scope} color="light" size="sm">
                {scope}
              </Badge>
            ))}
          </div>
        ) : (
          <p className="text-sm text-gray-400">No scopes registered.</p>
        )}
      </ComponentCard>
    </>
  );
}
