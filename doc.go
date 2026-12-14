// Package teams provides a Go client for the Auth0 Teams API.
//
// This SDK handles authentication, automatic token management, retries with
// exponential backoff, and telemetry out of the box.
//
// # Client Initialization
//
// Create a client using [client.New] with your team slug and one of the
// supported authentication options:
//
//	c, err := client.New(
//	    "acme", // team slug
//	    option.WithToken(token),
//	)
//
// Two authentication modes are supported (mutually exclusive):
//
//   - Custom Token Source — [option.WithTokenSource]
//   - Static Token — [option.WithToken]
//
// # Resource Hierarchy
//
// The top-level client exposes API resources through a nested structure:
//
//	c.Members              // List and get members
//	c.Members.Tenants      // Tenant membership for a member
//	c.Tenants              // List, create, get, and delete tenants
//	c.Tenants.Members      // Member management scoped to a tenant
//	c.Environments         // List tenant environments
//
// # Error Handling
//
// All API methods return typed errors that can be inspected with [errors.As]:
//
//	var notFound *teams.NotFoundError
//	if errors.As(err, &notFound) {
//	    fmt.Println(notFound.Body)
//	}
//
// Available error types: [BadRequestError], [UnauthorizedError],
// [ForbiddenError], [NotFoundError], [ConflictError], [TooManyRequestsError],
// [InternalServerError].
//
// # Pointer Helpers
//
// Helper functions like [String], [Bool], [Int], and [Time] create pointers
// to primitive values for use with optional request fields.
package teams
