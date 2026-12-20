package pack

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestSize(t *testing.T) {
	if got := unsafe.Sizeof(Session{}); got > 32 {
		t.Errorf("unsafe.Sizeof(Session{}) = %d, want 32 or less", got)
	}
}

func TestFieldsKept(t *testing.T) {
	want := map[string]string{
		"Active": "bool", "UserID": "int64", "Retries": "uint8", "Started": "int64",
		"Region": "uint16", "Verified": "bool", "Score": "int32",
	}
	typ := reflect.TypeFor[Session]()
	if typ.NumField() != len(want) {
		t.Fatalf("Session has %d fields, want %d", typ.NumField(), len(want))
	}
	for i := range typ.NumField() {
		f := typ.Field(i)
		if want[f.Name] != f.Type.String() {
			t.Errorf("field %s %s: not one of the original fields", f.Name, f.Type)
		}
	}
}
