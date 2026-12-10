// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"flag"
	"log"

	"github.com/browserbase/terraform-provider-browserbase/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "0.2.0-beta.1-dev"

// Release builds supply the reviewed Registry identity; local builds stay private.
var providerAddress = "registry.terraform.io/browserbase/browserbase"

func main() {
	debug := flag.Bool("debug", false, "enable Terraform provider debugger support")
	flag.Parse()
	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: providerAddress, Debug: *debug,
	}); err != nil {
		log.Fatal(err)
	}
}
