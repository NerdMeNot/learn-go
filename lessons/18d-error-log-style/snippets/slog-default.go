package main

import "log/slog"

func main() {
	// The default logger writes through the log package: a date and time, the
	// level, the message, then key=value pairs.
	slog.Info("started", "port", 8080)
	slog.Debug("not shown: the default level is Info")
}
