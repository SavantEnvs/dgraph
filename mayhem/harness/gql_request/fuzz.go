// Package gqlrequest fuzzes the GraphQL request path of the /graphql endpoint: the JSON request body is
// decoded the way graphql/admin getRequest does for Content-Type application/json, then
// schema.Operation (gqlparser parse, validation, variable coercion, fragment expansion) runs against a fixed
// schema that is built once and only read afterwards.
package gqlrequest

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/dgraph-io/dgraph/v25/graphql/schema"
	// The validation rules register themselves on import; the server links them in from dgraph/cmd/alpha.
	_ "github.com/dgraph-io/gqlparser/v2/validator/rules"
)

const sdl = `
interface Character {
	id: ID!
	name: String! @search(by: [exact])
	friends: [Character] @hasInverse(field: friends)
}
type Human implements Character {
	starships: [Starship]
	totalCredits: Float
}
type Droid implements Character {
	primaryFunction: String
}
type Starship {
	id: ID!
	name: String! @search(by: [term])
	length: Float
}
union SearchResult = Human | Droid | Starship
enum Episode { NEWHOPE EMPIRE JEDI }
type Review {
	id: ID!
	episode: Episode @search
	stars: Int @search
	comment: String @search(by: [fulltext])
	at: DateTime @search
}
`

var gqlSchema schema.Schema

func init() {
	h, err := schema.NewHandler(sdl, false)
	if err != nil {
		panic(err)
	}
	// The handler's generated schema is what the server's request resolver is built from.
	gqlSchema, err = schema.FromString(h.GQLSchema(), 0)
	if err != nil {
		panic(err)
	}
}

func Fuzz(data []byte) int {
	req := &schema.Request{}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(req); err != nil {
		return -1
	}
	op, err := gqlSchema.Operation(req)
	if err != nil {
		return 0
	}
	// The resolver factory routes __schema, __type and __typename to the introspection resolver, which never
	// calls the argument accessors (those fields have no schema Definition); only the other root fields are
	// read here, the way the query and mutation resolvers read them.
	walk := func(f schema.Field) {
		if strings.HasPrefix(f.Name(), "__") {
			return
		}
		_ = f.Name()
		_ = f.Alias()
		_ = f.Arguments()
		_ = f.Skip()
		_ = f.Include()
	}
	for _, q := range op.Queries() {
		walk(q)
	}
	for _, m := range op.Mutations() {
		walk(m)
	}
	_ = op.CacheControl()
	return 0
}
