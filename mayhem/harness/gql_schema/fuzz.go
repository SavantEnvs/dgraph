// Package gqlschema fuzzes GraphQL SDL schema handling (the body of an /admin updateGQLSchema):
// parsing, validation, GraphQL schema completion and Dgraph schema generation.
package gqlschema

import "github.com/dgraph-io/dgraph/v25/graphql/schema"

func Fuzz(data []byte) int {
	h, err := schema.NewHandler(string(data), false)
	if err != nil {
		return -1
	}
	_ = h.GQLSchema()
	_ = h.DGSchema()
	return 0
}
