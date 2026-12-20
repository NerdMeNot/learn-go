package plugins

import "fmt"

var registry = map[string]func() string{} // package-level: shared by every test run

// Register adds a plugin; a name can be registered once.
func Register(name string, f func() string) error {
	if _, dup := registry[name]; dup {
		return fmt.Errorf("plugin %q already registered", name)
	}
	registry[name] = f
	return nil
}
