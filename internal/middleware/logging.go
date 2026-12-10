package middleware

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

// LogOperation writes one log line per GraphQL request:
// the operation type and name, ok or error, and how long it took.
// Register it with server.AroundResponses(middleware.LogOperation).
func LogOperation(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
	start := time.Now()
	resp := next(ctx)

	if !graphql.HasOperationContext(ctx) {
		return resp
	}
	opCtx := graphql.GetOperationContext(ctx)
	if opCtx.Operation == nil {
		return resp // request didn't parse, nothing to name
	}

	// Unnamed operations like `{ users { id } }` fall back to the first field.
	name := opCtx.Operation.Name
	if name == "" && len(opCtx.Operation.SelectionSet) > 0 {
		if field, ok := opCtx.Operation.SelectionSet[0].(*ast.Field); ok {
			name = field.Name
		}
	}

	// Skip the playground's schema fetch (introspection fields start with "__").
	if name == "IntrospectionQuery" || strings.HasPrefix(name, "__") {
		return resp
	}

	duration := time.Since(start).Round(time.Millisecond)
	if resp != nil && len(resp.Errors) > 0 {
		log.Printf("%-8s %-20s error  %v  %s", opCtx.Operation.Operation, name, duration, resp.Errors[0].Message)
	} else {
		log.Printf("%-8s %-20s ok     %v", opCtx.Operation.Operation, name, duration)
	}

	return resp
}
