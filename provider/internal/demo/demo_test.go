// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package demo

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var greetingType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"name": tftypes.String, "text": tftypes.String}}

func serve(t *testing.T) tfprotov6.ProviderServer {
	t.Helper()
	server, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	return server
}

func pack(t *testing.T, ty tftypes.Type, value any) *tfprotov6.DynamicValue {
	t.Helper()
	packed, err := tfprotov6.NewDynamicValue(ty, tftypes.NewValue(ty, value))
	if err != nil {
		t.Fatal(err)
	}
	return &packed
}

func unpack(t *testing.T, ty tftypes.Type, packed *tfprotov6.DynamicValue, diags []*tfprotov6.Diagnostic, err error) map[string]tftypes.Value {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range diags {
		t.Fatalf("%s: %s", one.Summary, one.Detail)
	}
	value, err := packed.Unmarshal(ty)
	if err != nil {
		t.Fatal(err)
	}
	attributes := map[string]tftypes.Value{}
	if err := value.As(&attributes); err != nil {
		t.Fatal(err)
	}
	return attributes
}

func want(t *testing.T, name string, got tftypes.Value, want any) {
	t.Helper()
	if wanted := tftypes.NewValue(got.Type(), want); !got.Equal(wanted) {
		t.Errorf("%s: got %s, want %s", name, got, wanted)
	}
}

func TestSchema(t *testing.T) {
	response, err := serve(t).GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range response.Diagnostics {
		t.Errorf("%s: %s", one.Summary, one.Detail)
	}
	if response.ResourceSchemas["demo_greeting"] == nil {
		t.Errorf("got the resources %v", response.ResourceSchemas)
	}
}

func TestGreeting(t *testing.T) {
	server := serve(t)
	declared := pack(t, greetingType, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "world"), "text": tftypes.NewValue(tftypes.String, nil)})
	none := pack(t, greetingType, nil)
	proposed := pack(t, greetingType, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "world"), "text": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)})
	planned, err := server.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{TypeName: "demo_greeting", PriorState: none, ProposedNewState: proposed, Config: declared})
	if err != nil {
		t.Fatal(err)
	}
	if text := unpack(t, greetingType, planned.PlannedState, planned.Diagnostics, nil)["text"]; text.IsKnown() {
		t.Errorf("text: got %s before it is made", text)
	}
	made, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{TypeName: "demo_greeting", PriorState: none, PlannedState: planned.PlannedState, Config: declared})
	if err != nil {
		t.Fatal(err)
	}
	want(t, "text", unpack(t, greetingType, made.NewState, made.Diagnostics, nil)["text"], "Hello, world!")

	read, err := server.ReadResource(t.Context(), &tfprotov6.ReadResourceRequest{TypeName: "demo_greeting", CurrentState: made.NewState})
	if err != nil {
		t.Fatal(err)
	}
	want(t, "text", unpack(t, greetingType, read.NewState, read.Diagnostics, nil)["text"], "Hello, world!")
}
