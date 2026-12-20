// A card payment that fails three layers down, and what the error carries back up.
package main

import (
	"context"
	"fmt"

	"github.com/cockroachdb/errors"
	"github.com/gogo/protobuf/proto"
)

var ErrDeclined = errors.New("card declined")

func charge() error {
	return errors.WithStack(ErrDeclined)
}

func checkout(card string) error {
	err := charge()
	return errors.Wrapf(err, "charging card ending %s", card[len(card)-4:])
}

func placeOrder(card string) error {
	err := checkout(card)
	err = errors.WithHint(err, "ask the customer to try another card")
	return errors.Wrap(err, "placing order")
}

func main() {
	err := placeOrder("4242424242424242")

	fmt.Println("--- printed with the v verb ---")
	fmt.Printf("%v\n", err)

	fmt.Println("--- printed with the plus v verb ---")
	fmt.Printf("%+v\n", err)

	fmt.Println("--- the hint ---")
	fmt.Println(errors.FlattenHints(err))
	fmt.Println("errors.Is(err, ErrDeclined):", errors.Is(err, ErrDeclined))

	// Send it over the network: encode to protobuf, to bytes, and back.
	enc := errors.EncodeError(context.Background(), err)
	wire, _ := proto.Marshal(&enc)
	var got errors.EncodedError
	_ = proto.Unmarshal(wire, &got)
	far := errors.DecodeError(context.Background(), got)

	fmt.Println("--- on the other side ---")
	fmt.Println("message:", far)
	fmt.Println("errors.Is(far, ErrDeclined):", errors.Is(far, ErrDeclined))
	fmt.Println("hint:", errors.FlattenHints(far))
}
