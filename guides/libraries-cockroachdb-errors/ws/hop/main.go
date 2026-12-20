// An error with its own type, sent across the network twice: before and after
// teaching the library how to rebuild the type.
package main

import (
	"context"
	"fmt"

	"github.com/cockroachdb/errors"
	"github.com/gogo/protobuf/proto"
)

type QuotaError struct{ Limit int }

func (q *QuotaError) Error() string { return fmt.Sprintf("quota of %d reached", q.Limit) }

// hop sends err over a pretend network: protobuf out, bytes, protobuf in.
func hop(err error) error {
	ctx := context.Background()
	enc := errors.EncodeError(ctx, err)
	wire, _ := proto.Marshal(&enc)
	var got errors.EncodedError
	_ = proto.Unmarshal(wire, &got)
	return errors.DecodeError(ctx, got)
}

func report(label string, err error) {
	var q *QuotaError
	if errors.As(err, &q) {
		fmt.Printf("%s: %v, a *QuotaError with Limit %d\n", label, err, q.Limit)
	} else {
		fmt.Printf("%s: %v, no *QuotaError in there\n", label, err)
	}
}

func main() {
	err := errors.Wrap(&QuotaError{Limit: 5}, "uploading")
	report("before the hop", err)

	report("after the hop ", hop(err))
	fmt.Printf("%+v\n", hop(err))

	// Tell the library how to rebuild a QuotaError from what it sent.
	errors.RegisterLeafDecoder(errors.GetTypeKey((*QuotaError)(nil)),
		func(_ context.Context, msg string, _ []string, _ proto.Message) error {
			var limit int
			if _, err := fmt.Sscanf(msg, "quota of %d reached", &limit); err != nil {
				return nil
			}
			return &QuotaError{Limit: limit}
		})

	fmt.Println("\nafter RegisterLeafDecoder")
	report("after the hop ", hop(err))
}
