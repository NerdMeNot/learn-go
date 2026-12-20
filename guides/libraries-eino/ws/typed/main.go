package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/compose"
)

func count(ctx context.Context, s string) (int, error) { return len(s), nil }

func shout(ctx context.Context, s string) (string, error) { return strings.ToUpper(s) + "!", nil }

func main() {
	ctx := context.Background()

	// A graph from string to int: one node, wired from START to END.
	g := compose.NewGraph[string, int]()
	_ = g.AddLambdaNode("count", compose.InvokableLambda(count))
	_ = g.AddEdge(compose.START, "count")
	_ = g.AddEdge("count", compose.END)
	r, err := g.Compile(ctx)
	if err != nil {
		panic(err)
	}
	n, err := r.Invoke(ctx, "hello")
	fmt.Println("good graph:", n, err)

	// The same node in a graph that promises a string at the end.
	bad := compose.NewGraph[string, string]()
	err = bad.AddLambdaNode("count", compose.InvokableLambda(count))
	fmt.Println("AddLambdaNode:", err)
	err = bad.AddEdge(compose.START, "count")
	fmt.Println("AddEdge START->count:", err)
	err = bad.AddEdge("count", compose.END)
	fmt.Println("AddEdge count->END:", err)
	_, err = bad.Compile(ctx)
	fmt.Println("Compile:", err)

	// A chain: shout wants a string, but count hands it an int.
	c := compose.NewChain[string, string]().
		AppendLambda(compose.InvokableLambda(count)).
		AppendLambda(compose.InvokableLambda(shout))
	_, err = c.Compile(ctx)
	fmt.Println("chain Compile:", err)
}
