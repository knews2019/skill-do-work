package cleanup

import "time"

// RED-commit stubs for the test seams; the GREEN commit implements retire.
var retireNow = time.Now
var beforeRetireDelete func(path string) error
var afterRetirePlan func()
