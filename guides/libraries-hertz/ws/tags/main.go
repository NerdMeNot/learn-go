package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/config"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/hertz/pkg/route"
)

type GinHabit struct {
	Email string `json:"email" binding:"required"`
}

type HertzRequired struct {
	Email string `json:"email,required"`
}

type HertzRule struct {
	Email string `json:"email" vd:"len($)>0"`
}

func try[T any](name string) {
	r := route.NewEngine(config.NewOptions(nil))
	r.POST("/signup", func(ctx context.Context, c *app.RequestContext) {
		var in T
		err := c.BindAndValidate(&in)
		fmt.Printf("%-19s body {}  ->  err: %v\n", name, err)
	})

	body := "{}"
	ut.PerformRequest(r, "POST", "/signup",
		&ut.Body{Body: strings.NewReader(body), Len: len(body)},
		ut.Header{Key: "Content-Type", Value: "application/json"})
}

func main() {
	hlog.SetLevel(hlog.LevelWarn)
	try[GinHabit](`binding:"required"`)
	try[HertzRequired](`json:",required"`)
	try[HertzRule](`vd:"len($)>0"`)
}
