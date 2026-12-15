package indexkeys

import "sync"

// Ordinary map keys must not be interpreted as constant array indexes.
func ordinaryMaps() {
	strings := make(map[string]string)
	strings["transaction_timeout"] = "10s"

	booleans := make(map[bool]int)
	booleans[true] = 1

	floats := make(map[float64]int)
	floats[1.5] = 1

	complexes := make(map[complex128]int)
	complexes[1i] = 1
}

// Untyped numeric constants representable as int are valid array indexes,
// even when their constant kind is not Int.
func numericArrayIndexes() {
	var integers [2]sync.Map
	integers[1].Store("x", 1)
	integerCopy := integers[1] // want "syncmapcopy: sync.Map is copied after first use"
	_ = integerCopy

	var floats [2]sync.Map
	floats[1.0].Store("x", 1)
	floatCopy := floats[1.0] // want "syncmapcopy: sync.Map is copied after first use"
	_ = floatCopy

	var complexes [2]sync.Map
	complexes[1+0i].Store("x", 1)
	complexCopy := complexes[1+0i] // want "syncmapcopy: sync.Map is copied after first use"
	_ = complexCopy
}
