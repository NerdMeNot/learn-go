package config

import "os"

// Region is where the app runs: $APP_REGION, or "eu-west" when it is unset or empty.
func Region() string {
	if r := os.Getenv("APP_REGION"); r != "" {
		return r
	}
	return "eu-west"
}
