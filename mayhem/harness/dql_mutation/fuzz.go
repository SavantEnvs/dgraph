// Package dqlmutation fuzzes the DQL mutation/upsert block parser.
package dqlmutation

import "github.com/dgraph-io/dgraph/v25/dql"

func Fuzz(data []byte) int {
	if _, err := dql.ParseMutation(string(data)); err != nil {
		return -1
	}
	return 0
}
