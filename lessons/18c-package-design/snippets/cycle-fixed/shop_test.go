package shop

import (
	"fmt"
	"os/exec"
	"testing"

	"example/order"
	"example/user"
)

func TestOrders(t *testing.T) {
	ana := user.User{ID: 1, Name: "ana"}
	for _, o := range order.ForBuyer(ana) {
		fmt.Println("order", o.ID, "placed by", o.Buyer.Name)
	}
	out, err := exec.Command("go", "build", "./...").CombinedOutput()
	fmt.Printf("$ go build ./...\n%s", out)
	if err != nil {
		t.Fatal(err)
	}
}
