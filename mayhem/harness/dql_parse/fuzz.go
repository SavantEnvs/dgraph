// Package dqlparse fuzzes the DQL query parser (the text of /query and /mutate DQL requests).
package dqlparse

import "github.com/dgraph-io/dgraph/v25/dql"

func Fuzz(data []byte) int {
	if _, err := dql.Parse(dql.Request{Str: string(data)}); err != nil {
		return -1
	}
	return 0
}
