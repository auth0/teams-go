# Change Log

## [v1.0.0-beta.0](https://github.com/auth0/teams-go/tree/v1.0.0-beta.0) (2026-12-14)

**Added**
- feat: add the `Tenants` client with `List`, `Create`, `Get` and `Delete`, and a nested `Tenants.Members` client with `List` [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add the `Members` client with `List` and `Get`, and a nested `Members.Tenants` client with `List` [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add the `Environments` client with `List`, which returns the host environment identifiers used by `Members.Tenants.List` [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add `client.New(teamSlug, opts...)`, which derives the base URL `https://{teamSlug}.teams.auth0.com` and handles authentication, token refresh and telemetry. All requests use the Teams API v1 (`/api/v1`) prefix [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add `option.WithToken` for a static bearer token and `option.WithTokenSource` for a custom `oauth2.TokenSource`. [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add typed error bodies for 400, 401, 403, 404, 409, 429 and 500 responses, a `GetBody()` accessor on every API error type, and `ServiceUnavailableError` for 503 responses [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: add `TeamMemberRoleResponseEnum`, used for `role` in member responses [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
- feat: `CreateTenantsResponseContent` returns `tenant_id`, `tenant_name`, `domain`, `environment_tag`, `locality`, `environment`, `created_at` and `management_client` [\#13](https://github.com/auth0/teams-go/pull/13) ([developerkunal](https://github.com/developerkunal))
