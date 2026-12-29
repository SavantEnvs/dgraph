// Package rdfparse fuzzes the N-Quad/RDF parser used by RDF mutations, live and bulk load.
package rdfparse

import "github.com/dgraph-io/dgraph/v25/chunker"

func Fuzz(data []byte) int {
	if _, _, err := chunker.ParseRDFs(data); err != nil {
		return -1
	}
	return 0
}
