// Package jsonmutation fuzzes the JSON mutation -> NQuad conversion (set and delete).
package jsonmutation

import "github.com/dgraph-io/dgraph/v25/chunker"

func Fuzz(data []byte) int {
	_, _, errSet := chunker.ParseJSON(data, chunker.SetNquads)
	_, _, errDel := chunker.ParseJSON(data, chunker.DeleteNquads)
	if errSet != nil && errDel != nil {
		return -1
	}
	return 0
}
