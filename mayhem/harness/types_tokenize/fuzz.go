// Package typestokenize fuzzes value conversion (types.Convert from the wire form of a mutation value)
// and index tokenization (tok.BuildTokens), the way the indexing code calls them: the value is converted
// to the tokenizer's own type first.
package typestokenize

import (
	"github.com/dgraph-io/dgraph/v25/tok"
	"github.com/dgraph-io/dgraph/v25/types"
)

// Names of the registered system tokenizers. data[0] picks one, data[1] picks the source type.
var names = []string{"bigfloat", "geo", "int", "float", "year", "month", "day", "hour",
	"exact", "bool", "trigram", "hash", "term", "fulltext", "sha256"}

var from = []types.TypeID{types.BinaryID, types.StringID, types.DefaultID}

func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	tz, ok := tok.GetTokenizer(names[int(data[0])%len(names)])
	if !ok {
		return -1
	}
	tid, ok := types.TypeForName(tz.Type())
	if !ok {
		return -1
	}
	v, err := types.Convert(types.Val{Tid: from[int(data[1])%len(from)], Value: data[2:]}, tid)
	if err != nil {
		return -1
	}
	if _, err := tok.BuildTokens(v.Value, tz); err != nil {
		return -1
	}
	return 0
}
