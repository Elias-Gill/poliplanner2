package timezone

import (
	"time"
	// Embed the IANA timezone database so ParaguayTZ never panics on minimal
	// container images that lack system tzdata.
	_ "time/tzdata"
)

// REFACTOR: esta porqueria la verdad que deberia de desaparecer. Deberia de haber una mejor
// forma de configurar esto.

var ParaguayTZ = func() *time.Location {
	loc, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		panic(err)
	}
	return loc
}()
