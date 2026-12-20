package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Level int

const (
	Info Level = iota
	Warn
	Error
)

var names = []string{"info", "warn", "error"}

func (l Level) MarshalJSON() ([]byte, error) {
	return json.Marshal(names[l])
}

func (l *Level) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for i, n := range names {
		if strings.EqualFold(s, n) {
			*l = Level(i)
			return nil
		}
	}
	return fmt.Errorf("unknown level %q", s)
}

type Entry struct {
	Level Level  `json:"level"`
	Msg   string `json:"msg"`
}

func main() {
	out, _ := json.Marshal(Entry{Level: Warn, Msg: "disk 90% full"})
	fmt.Println(string(out))

	var e Entry
	err := json.Unmarshal([]byte(`{"level": "ERROR", "msg": "disk full"}`), &e)
	fmt.Printf("%+v err: %v\n", e, err)

	err = json.Unmarshal([]byte(`{"level": "loud"}`), &e)
	fmt.Println("err:", err)
}
