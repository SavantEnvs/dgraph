// Package schemaparse fuzzes the DQL schema parser (predicates, indexes, tokenizers, types).
package schemaparse

import "github.com/dgraph-io/dgraph/v25/schema"

func Fuzz(data []byte) int {
	if _, err := schema.ParseWithNamespace(string(data), 0); err != nil {
		return -1
	}
	return 0
}
