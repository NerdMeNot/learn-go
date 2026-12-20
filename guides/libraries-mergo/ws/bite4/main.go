package main

import (
	"fmt"
	"reflect"
	"time"

	"dario.cat/mergo"
)

type Job struct {
	Name     string
	Deadline time.Time
}

// timeFiller is the fix from the README: say how to merge a time.Time.
type timeFiller struct{}

func (timeFiller) Transformer(t reflect.Type) func(dst, src reflect.Value) error {
	if t != reflect.TypeFor[time.Time]() {
		return nil
	}
	return func(dst, src reflect.Value) error {
		if dst.CanSet() && dst.Interface().(time.Time).IsZero() {
			dst.Set(src)
		}
		return nil
	}
}

func main() {
	friday := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	defaults := Job{Name: "report", Deadline: friday}

	// 1. A job with no deadline gets the default one.
	a := Job{Name: "backup"}
	mergo.Merge(&a, defaults)
	fmt.Println("no option:       ", a)

	// 2. Applying a change that only mentions the name, with WithOverride.
	b := Job{Name: "backup", Deadline: friday}
	mergo.Merge(&b, Job{Name: "backup-2"}, mergo.WithOverride)
	fmt.Println("with override:   ", b)

	// 3. The transformer.
	c := Job{Name: "backup"}
	mergo.Merge(&c, defaults, mergo.WithTransformers(timeFiller{}))
	fmt.Println("with transformer:", c)
}
