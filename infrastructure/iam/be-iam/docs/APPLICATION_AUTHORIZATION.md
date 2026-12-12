# Application-scoped authorization administration

The IAM service keeps two authorization domains separate:

- legacy `roles`, `permissions`, `user_has_roles`, and `role_has_permissions`
  authorize administrators to operate IAM APIs;
- `oidc_client_roles`, `oidc_client_permissions`,
  `oidc_client_role_has_permissions`, and `user_has_oidc_client_roles` define
  the claims issued to one registered OIDC application.

Registered OIDC protocol metadata is read-only through this API. Dynamic
client registration and secret management are intentionally outside this
contract.

## Routes

All routes below are under `/api/v1`, require legacy IAM authentication, and
are protected by the corresponding legacy administration permission.

| Method and path | Legacy permission |
| --- | --- |
| `GET /oidc-clients` | `application:read` |
| `GET /oidc-clients/:clientID` | `application:read` |
| `GET /oidc-clients/:clientID/roles` | `application_role:read` |
| `POST /oidc-clients/:clientID/roles` | `application_role:create` |
| `GET /oidc-client-roles/:roleID` | `application_role:read` |
| `PUT /oidc-client-roles/:roleID` | `application_role:update` |
| `DELETE /oidc-client-roles/:roleID` | `application_role:delete` |
| `GET /oidc-clients/:clientID/permissions` | `application_permission:read` |
| `POST /oidc-clients/:clientID/permissions` | `application_permission:create` |
| `GET /oidc-client-permissions/:permissionID` | `application_permission:read` |
| `PUT /oidc-client-permissions/:permissionID` | `application_permission:update` |
| `DELETE /oidc-client-permissions/:permissionID` | `application_permission:delete` |
| `GET /oidc-client-roles/:roleID/permissions` | `application_role:read` |
| `POST /oidc-client-roles/:roleID/permissions` | `application_authorization:assign` |
| `DELETE /oidc-client-roles/:roleID/permissions/:permissionID` | `application_authorization:assign` |
| `GET /oidc-clients/:clientID/user-role-assignments` | `application:read` |
| `POST /oidc-clients/:clientID/user-role-assignments` | `application_authorization:assign` |
| `DELETE /oidc-clients/:clientID/user-role-assignments/:assignmentID` | `application_authorization:assign` |

List routes use the existing pagination, search, and sorting query contract.
Relationship responses are bounded: role-permission rows expose the permission
name, and user-role rows expose the username and role name without returning a
nested user or application graph.

## Invariants and lifecycle

- A role and permission each belong to exactly one OIDC client and cannot be
  reparented by update.
- A role may receive only permissions owned by the same client.
- A user-role assignment must reference an existing user, an enabled client,
  and a role owned by that client.
- Recreating a previously soft-deleted role, permission, or relationship
  restores the historical row and preserves its ID and creation audit fields.
- Deleting a role also soft-deletes its permission and user relationships.
  Deleting a permission soft-deletes its role relationships. Restoring the
  parent does not silently restore the removed access.
- Semantic ownership checks live in the service. Composite foreign keys and
  unique constraints remain the final structural protection against races.

Application permission names are exact strings. This API does not define
wildcards, role hierarchy, policy expressions, replace-all assignment, or a
generic relationship framework.
