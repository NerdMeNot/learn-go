package config

var settings = map[string]string{}

func Load() { settings["mode"] = "fast" }

func Mode() string { return settings["mode"] }
