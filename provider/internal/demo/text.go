// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package demo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// text is a data source that tells about a text.
type text struct{}

type textModel struct {
	Text   types.String `tfsdk:"text"`
	Length types.Int64  `tfsdk:"length"`
	SHA256 types.String `tfsdk:"sha256"`
}

func (*text) Metadata(_ context.Context, _ datasource.MetadataRequest, response *datasource.MetadataResponse) {
	response.TypeName = "demo_text"
}

func (*text) Schema(_ context.Context, _ datasource.SchemaRequest, response *datasource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "What can be told about a text.",
		Attributes: map[string]schema.Attribute{
			"text":   schema.StringAttribute{Description: "The text.", Required: true},
			"length": schema.Int64Attribute{Description: "Its number of characters.", Computed: true},
			"sha256": schema.StringAttribute{Description: "Its SHA-256 sum, in hexadecimal.", Computed: true},
		},
	}
}

func (*text) Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse) {
	var model textModel
	if response.Diagnostics.Append(request.Config.Get(ctx, &model)...); response.Diagnostics.HasError() {
		return
	}
	sum := sha256.Sum256([]byte(model.Text.ValueString()))
	model.Length = types.Int64Value(int64(utf8.RuneCountInString(model.Text.ValueString())))
	model.SHA256 = types.StringValue(hex.EncodeToString(sum[:]))
	response.Diagnostics.Append(response.State.Set(ctx, &model)...)
}
