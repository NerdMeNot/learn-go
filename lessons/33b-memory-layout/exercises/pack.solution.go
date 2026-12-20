package pack

// Session is stored by the million in a slice. Reorder its fields so that
// unsafe.Sizeof(Session{}) is as small as it can be: 32 bytes on a 64-bit
// machine. Keep every field, with its name and type.
type Session struct {
	UserID   int64 // the 8-byte fields first
	Started  int64
	Score    int32 // then 4
	Region   uint16
	Retries  uint8 // then the 1-byte fields, together
	Active   bool
	Verified bool
}
