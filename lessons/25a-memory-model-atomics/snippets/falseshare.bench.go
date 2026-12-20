package counters

import "sync/atomic"

// Packed puts the counters side by side: eight bytes each, sharing cache lines.
type Packed struct {
	n [4]atomic.Int64
}

// Padded64 gives each counter a 64-byte slot of its own.
type Padded64 struct {
	n [4]struct {
		atomic.Int64
		_ [56]byte
	}
}

// Padded128 gives each counter a 128-byte slot of its own.
type Padded128 struct {
	n [4]struct {
		atomic.Int64
		_ [120]byte
	}
}
