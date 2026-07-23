package main

import (
	"flag"

	di "github.com/gendi-org/gendi"
	"github.com/gendi-org/gendi/cmd"
	"github.com/gendi-org/gendi/stdlib"
)

func main() {
	passes := []di.Pass{&stdlib.SLogPass{}}
	selectable := []di.Pass{&di.ExposeAllPass{}}
	cmd.MustRun(flag.CommandLine, passes, selectable)
}
