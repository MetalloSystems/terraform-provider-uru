package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/metallosystems/terraform-provider-uru/internal/provider"
)

// version is set at release: -ldflags "-X main.version=X.Y.Z".
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider for a debugger such as delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.metallo.systems/metallo/uru",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
