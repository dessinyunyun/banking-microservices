export type EntityFormOrigin = "list" | "detail";

const ORIGIN_QUERY_PARAM = "from";

function normalizeBasePath(basePath: string) {
  return basePath.replace(/\/+$/, "");
}

export function buildEntityEditPath(
  basePath: string,
  id: string,
  origin: EntityFormOrigin,
) {
  const path = normalizeBasePath(basePath);
  const params = new URLSearchParams({ [ORIGIN_QUERY_PARAM]: origin });
  return `${path}/${encodeURIComponent(id)}/edit?${params.toString()}`;
}

export function readEntityFormOrigin(
  searchParams: URLSearchParams,
): EntityFormOrigin {
  return searchParams.get(ORIGIN_QUERY_PARAM) === "list" ? "list" : "detail";
}

export function resolveEntityFormReturnPath(
  basePath: string,
  id: string | undefined,
  origin: EntityFormOrigin,
) {
  const path = normalizeBasePath(basePath);
  if (origin === "list" || !id) return path;
  return `${path}/${encodeURIComponent(id)}`;
}
