package pack

// Session is stored by the million in a slice. Reorder its fields so that
// unsafe.Sizeof(Session{}) is as small as it can be: 32 bytes on a 64-bit
// machine. Keep every field, with its name and type.
type Session struct {
	Active   bool
	UserID   int64
	Retries  uint8
	Started  int64
	Region   uint16
	Verified bool
	Score    int32
}
