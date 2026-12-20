package main

import "fmt"

func tin(i int) (name string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tin %d: %v", i, r)
		}
	}()

	tins := []string{"round", "square"}
	return tins[i], nil
}

func main() {
	name, err := tin(1)
	fmt.Printf("%q %v\n", name, err)

	name, err = tin(5)
	fmt.Printf("%q %v\n", name, err)
}
