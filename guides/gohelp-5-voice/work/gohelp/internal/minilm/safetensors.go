package minilm

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

// A .safetensors file is an 8-byte little-endian header length, a JSON header that says
// where each tensor lives, then the raw bytes. https://huggingface.co/docs/safetensors
type tensorInfo struct {
	DType   string `json:"dtype"`
	Shape   []int  `json:"shape"`
	Offsets [2]int `json:"data_offsets"`
}

type tensors struct {
	data []byte
	info map[string]tensorInfo
}

func readSafetensors(path string) (*tensors, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	n := int(binary.LittleEndian.Uint64(raw[:8]))
	header := raw[8 : 8+n]
	all := map[string]json.RawMessage{}
	if err := json.Unmarshal(header, &all); err != nil {
		return nil, err
	}
	t := &tensors{data: raw[8+n:], info: map[string]tensorInfo{}}
	for name, msg := range all {
		if name == "__metadata__" {
			continue
		}
		var ti tensorInfo
		if err := json.Unmarshal(msg, &ti); err != nil {
			return nil, err
		}
		t.info[name] = ti
	}
	return t, nil
}

// get returns a float32 tensor, checking that it has the shape the caller expects.
func (t *tensors) get(name string, shape ...int) ([]float32, error) {
	ti, ok := t.info[name]
	if !ok {
		return nil, fmt.Errorf("tensor %q not in file", name)
	}
	if ti.DType != "F32" {
		return nil, fmt.Errorf("tensor %q is %s, want F32", name, ti.DType)
	}
	if fmt.Sprint(ti.Shape) != fmt.Sprint(shape) {
		return nil, fmt.Errorf("tensor %q has shape %v, want %v", name, ti.Shape, shape)
	}
	b := t.data[ti.Offsets[0]:ti.Offsets[1]]
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, nil
}
