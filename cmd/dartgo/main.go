package main

import (
	_ "github.com/codenameakshay/dartgo/cmd/dartgo/early"
	"github.com/codenameakshay/dartgo/internal/cli"
)

// version is set at release time with -ldflags "-X main.version=v0.1.0".
var version = "dev"

func main() { cli.Main(version) }
