package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// User is the whole schema of this project.
type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
	}
}
