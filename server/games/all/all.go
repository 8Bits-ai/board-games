// Package all links every game plugin into the binary. To add a game,
// create a package under games/ that calls gamekit.Register in init() and
// add a blank import here.
package all

import (
	_ "partygames/games/blackflag"
	_ "partygames/games/forbiddenwords"
)
