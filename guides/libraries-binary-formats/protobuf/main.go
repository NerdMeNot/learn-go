// The order as a Protocol Buffers message, through google.golang.org/protobuf.
package main

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func main() {
	md := orderDesc()
	msg := toProto(md, sample)

	b, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	j, _ := json.Marshal(sample)
	fmt.Printf("protobuf: %d bytes (JSON: %d)\n", len(b), len(j))

	back := dynamicpb.NewMessage(md)
	if err := proto.Unmarshal(b, back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", proto.Equal(back, msg))

	// The JSON mapping of the same message.
	pj, err := protojson.Marshal(msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nprotojson: %s\n", pj)

	// An unpaid order: false is the zero value, so it is not sent.
	unpaid := sample
	unpaid.Paid = false
	pj, _ = protojson.Marshal(toProto(md, unpaid))
	fmt.Printf("\nunpaid:    %s\n", pj)
	fmt.Println("has paid:", toProto(md, unpaid).Has(md.Fields().ByName("paid")))
}

// toProto copies an Order into a message of the Order descriptor.
func toProto(md protoreflect.MessageDescriptor, o Order) *dynamicpb.Message {
	m := dynamicpb.NewMessage(md)
	f := md.Fields()
	m.Set(f.ByName("id"), protoreflect.ValueOfInt64(o.ID))
	m.Set(f.ByName("customer"), protoreflect.ValueOfString(o.Customer))
	items := m.Mutable(f.ByName("items")).List()
	for _, it := range o.Items {
		im := items.NewElement().Message()
		itf := im.Descriptor().Fields()
		im.Set(itf.ByName("sku"), protoreflect.ValueOfString(it.SKU))
		im.Set(itf.ByName("qty"), protoreflect.ValueOfInt32(int32(it.Qty)))
		im.Set(itf.ByName("cents"), protoreflect.ValueOfInt64(it.Cents))
		items.Append(protoreflect.ValueOfMessage(im))
	}
	ts := timestamppb.New(o.Placed)
	pm := m.NewField(f.ByName("placed")).Message()
	pm.Set(pm.Descriptor().Fields().ByName("seconds"), protoreflect.ValueOfInt64(ts.Seconds))
	pm.Set(pm.Descriptor().Fields().ByName("nanos"), protoreflect.ValueOfInt32(ts.Nanos))
	m.Set(f.ByName("placed"), protoreflect.ValueOfMessage(pm))
	m.Set(f.ByName("paid"), protoreflect.ValueOfBool(o.Paid))
	m.Set(f.ByName("note"), protoreflect.ValueOfString(o.Note))
	return m
}
