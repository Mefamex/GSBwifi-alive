package supervisor

import "os"

var stopSignals = []os.Signal{os.Interrupt}
