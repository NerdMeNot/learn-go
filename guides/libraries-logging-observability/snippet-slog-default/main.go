// slog.SetDefault also takes over the log package. What happens to log.Print lines
// depends on the new handler's level.
package main

import (
	"log"
	"log/slog"
	"os"
)

// noTime drops the time, so the output is the same on every run.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

func main() {
	log.SetFlags(0) // the same for the log package's date and time

	// Before SetDefault: slog's default logger writes through the log package, at Info.
	slog.Info("slog before SetDefault", "n", 1)
	slog.Debug("slog Debug before SetDefault: dropped")
	log.Print("log.Print before SetDefault")

	// After SetDefault, log.Print goes through the new handler, as an INFO record.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime})))
	slog.Info("slog after SetDefault", "n", 2)
	log.Print("log.Print after SetDefault")

	// A handler that only shows warnings drops every log.Print line, with no error.
	warn := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn, ReplaceAttr: noTime})
	slog.SetDefault(slog.New(warn))
	log.Print("log.Print with a Warn-level default: dropped")
	slog.SetLogLoggerLevel(slog.LevelWarn) // log.Print records are now WARN, and pass
	log.Print("log.Print after SetLogLoggerLevel(Warn)")
}
