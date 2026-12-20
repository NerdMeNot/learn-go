// slog takes key-value pairs as ...any, so a missing key or value still compiles.
package main

import (
	"log/slog"
	"os"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{} // no time, so the output is the same on every run
			}
			return a
		},
	}))

	id, attempt := 7, 3
	log.Info("user created", "id", id, "admin")                 // a key with no value
	log.Warn("retrying", attempt, "of", 5)                      // a value where a key should be
	log.Info("user created", slog.Int("id", id), "admin", true) // Attrs and pairs mix fine
}
