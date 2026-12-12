export type AccessClaim =
  | { type: "permission"; value: string }
  | { type: "role"; value: string };

export interface AccessPolicy {
  /** At least one claim must match. */
  anyOf?: readonly AccessClaim[];
  /** Every claim must match. */
  allOf?: readonly AccessClaim[];
}
