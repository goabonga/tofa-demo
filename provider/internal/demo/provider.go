// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package demo has a resource and a data source that only compute texts: they use
// no network, no file and no secret.
package demo

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

type demo struct{ version string }

// New returns what makes the provider, for a version.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &demo{version: version} }
}

func (d *demo) Metadata(_ context.Context, _ provider.MetadataRequest, response *provider.MetadataResponse) {
	response.TypeName, response.Version = "demo", d.version
}

func (*demo) Schema(_ context.Context, _ provider.SchemaRequest, response *provider.SchemaResponse) {
	response.Schema = schema.Schema{Description: "A provider that needs no configuration."}
}

func (*demo) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {}

func (*demo) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return &greeting{} }}
}

func (*demo) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{func() datasource.DataSource { return &text{} }}
}
