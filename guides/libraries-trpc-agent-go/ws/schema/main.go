package main

import (
	"context"
	"encoding/json"
	"fmt"

	"trpc.group/trpc-go/trpc-agent-go/tool/function"
)

type moveReq struct {
	Lat  float64 `json:"lat" jsonschema:"description=Latitude, in degrees north,required"`
	Unit string  `json:"unit" jsonschema:"description=km or miles,enum=km,enum=miles"`
	Note string  `json:"note,omitempty" jsonschema:"description=Anything else"`
}

type moveRsp struct {
	OK bool `json:"ok"`
}

func move(ctx context.Context, r moveReq) (moveRsp, error) {
	return moveRsp{OK: true}, nil
}

func main() {
	t := function.NewFunctionTool(move,
		function.WithName("move"),
		function.WithDescription("Move the rover."))
	out, _ := json.MarshalIndent(t.Declaration().InputSchema, "", "  ")
	fmt.Println(string(out))
}
