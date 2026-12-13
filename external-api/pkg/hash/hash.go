// Package hash は、文字列から決まる値 (同じ文字列なら常に同じ値) を作る。
package hash

import "hash/fnv"

func String(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}
