// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Command terraform-provider-demo is a provider to try the installation of one.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/goabonga/tofa-demo/provider/internal/demo"
)

// version is set when the archives are built.
var version = "dev"

func main() {
	if err := providerserver.Serve(context.Background(), demo.New(version), providerserver.ServeOpts{Address: "github.com/goabonga/demo", ProtocolVersion: 6}); err != nil {
		log.Fatal(err)
	}
}
