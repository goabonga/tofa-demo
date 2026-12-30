// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package demo

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// greeting is a resource that only exists in the state.
type greeting struct{}

type greetingModel struct {
	Name types.String `tfsdk:"name"`
	Text types.String `tfsdk:"text"`
}

func (*greeting) Metadata(_ context.Context, _ resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = "demo_greeting"
}

func (*greeting) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A greeting, which only exists in the state.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description:   "Who is greeted. Another name makes another greeting.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"text": schema.StringAttribute{
				Description:   "The greeting, known once it is made.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (*greeting) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var model greetingModel
	if response.Diagnostics.Append(request.Plan.Get(ctx, &model)...); response.Diagnostics.HasError() {
		return
	}
	model.Text = types.StringValue("Hello, " + model.Name.ValueString() + "!")
	response.Diagnostics.Append(response.State.Set(ctx, &model)...)
}

// Read keeps what the state has: there is nothing else to look at.
func (*greeting) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

// Update has nothing to do: a change makes another greeting.
func (*greeting) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}

func (*greeting) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}
