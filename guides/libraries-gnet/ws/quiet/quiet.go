// Package quiet is a gnet logger that says nothing. gnet's own logger writes a timestamped
// line when the engine starts, and we don't want that between our outputs.
package quiet

import "github.com/panjf2000/gnet/v2/pkg/logging"

type discard struct{}

func (discard) Debugf(string, ...any) {}
func (discard) Infof(string, ...any)  {}
func (discard) Warnf(string, ...any)  {}
func (discard) Errorf(string, ...any) {}
func (discard) Fatalf(string, ...any) {}

// Logger can be passed to gnet.WithLogger.
var Logger logging.Logger = discard{}
