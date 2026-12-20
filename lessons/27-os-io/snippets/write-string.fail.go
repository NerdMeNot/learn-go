package main

import "os"

func main() {
	tasks := "buy milk\n"
	_ = os.WriteFile("todo.txt", tasks, 0o644)
}
