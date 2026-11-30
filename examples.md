# Examples

## Authentication

The recommended entry point is `client.New(teamSlug, opts...)`. It manages
Auth0 authentication, automatic token refresh, and telemetry.

### Custom token source

Supply your own `oauth2.TokenSource` when you manage tokens elsewhere (for example, a
shared in-process token cache).

```go
import "golang.org/x/oauth2"

var src oauth2.TokenSource = myTokenSource()

c, err := client.New(
    "acme",
    option.WithTokenSource(src),
)
```

### Static bearer token

Use a pre-obtained access token directly. The SDK does not refresh static tokens.

```go
c, err := client.New(
    "acme",
    option.WithToken("<token>"),
)
```

## URL derivation

| Value    | Default                                  |
| -------- | ---------------------------------------- |
| Base URL | `https://{teamSlug}.teams.auth0.com`     |
| Audience | `https://{teamSlug}.teams.auth0.com/api` |

The base URL deliberately omits the `/api` suffix because the generated endpoints prepend
it. The audience includes `/api` because that is the value the Teams API validates.

The base URL can be overridden with `option.WithBaseURL(...)`.

## Telemetry

By default the SDK sends an `Auth0-Client` header containing the SDK name, version, and Go
runtime version. You can add custom environment entries or disable the header entirely.

```go
// Add a custom entry to the Auth0-Client telemetry header.
c, err := client.New(
    "acme",
    option.WithToken("<token>"),
    option.WithAuth0ClientEnvEntry("myapp", "2.0.0"),
)

// Disable the Auth0-Client header.
c, err = client.New(
    "acme",
    option.WithToken("<token>"),
    option.WithNoAuth0ClientInfo(),
)
```

## Debug logging

`option.WithDebug(true)` logs each request and response, with sensitive headers (such as
`Authorization`) redacted.

```go
c, err := client.New(
    "acme",
    option.WithToken("<token>"),
    option.WithDebug(true),
)
```
