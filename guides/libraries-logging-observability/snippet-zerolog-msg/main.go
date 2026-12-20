// A zerolog event is written only when the chain ends in Msg, Msgf or Send.
package main

import (
	"os"

	"github.com/rs/zerolog"
)

func main() {
	logger := zerolog.New(os.Stdout)

	logger.Info().Str("user", "ana").Msg("login")
	logger.Error().Str("user", "bob").Str("reason", "bad password") // no Msg: nothing is written
	logger.Warn().Str("user", "cy").Send()                          // Send: no message, but written

	// Fields are not de-duplicated: two "user" keys in one JSON object.
	logger.Info().Str("user", "ana").Str("user", "bob").Msg("duplicate keys")
}
