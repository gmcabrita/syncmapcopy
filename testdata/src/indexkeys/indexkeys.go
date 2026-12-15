package indexkeys

import "sync"

func nonIntegerMapKeys() {
	strings := make(map[string]string)
	strings["transaction_timeout"] = "10s"

	booleans := make(map[bool]int)
	booleans[true] = 1

	floats := make(map[float64]int)
	floats[1] = 1
	floats[1.5] = 1

	complexes := make(map[complex128]int)
	complexes[1i] = 1
}

func mapKeysOfDifferentTypes() {
	var used sync.Map
	used.Store("x", 1)

	maps := make(map[any]sync.Map)
	maps[1.0] = used // want "syncmapcopy: sync.Map is copied after first use"
	fresh := maps[1]
	_ = fresh
}

func constantArrayIndexes() {
	var maps [2]sync.Map
	maps[1].Store("x", 1)
	used := maps[1.0] // want "syncmapcopy: sync.Map is copied after first use"
	fresh := maps[0]
	_, _ = used, fresh
}
