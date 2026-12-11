// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"flag"
	"log"

	"github.com/browserbase/terraform-provider-browserbase-policies-webhooks/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "0.2.0-beta.1-dev"

// Local and release builds use this Registry identity; release builds may set it at build time.
var providerAddress = "registry.terraform.io/browserbase/browserbase-policies-webhooks"

func main() {
	debug := flag.Bool("debug", false, "enable Terraform provider debugger support")
	flag.Parse()
	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: providerAddress, Debug: *debug,
	}); err != nil {
		log.Fatal(err)
	}
}
