package conf

// Port reads the port to listen on from $PORT. Unset or empty means 8080. Anything that is
// not a whole number from 1 to 65535 is an error that names the bad value.
func Port() (int, error) {
	panic("TODO: os.Getenv, then strconv.Atoi and a range check")
}
