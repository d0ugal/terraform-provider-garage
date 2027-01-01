package main

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestBucketRejectsInvalidConfiguration(t *testing.T) {
	tests := map[string]map[string]interface{}{
		"negative expiration_days":       {"expiration_days": -3},
		"negative max_size":              {"max_size": -1},
		"negative max_objects":           {"max_objects": -1},
		"index document without website": {"website_access_index_document": "index.html"},
		"error document without website": {"website_access_error_document": "error.html"},
		"id set by hand":                 {"id": "abc"},
	}

	p := Provider()
	if err := p.InternalValidate(); err != nil {
		t.Fatal(err)
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			rc := terraform.NewResourceConfigRaw(cfg)
			diags := p.ValidateResource("garage_bucket", rc)
			_, err := p.ResourcesMap["garage_bucket"].Diff(context.Background(), nil, rc, nil)

			if !diags.HasError() && err == nil {
				t.Errorf("%v was accepted", cfg)
			}
		})
	}
}

func TestProviderRejectsUnknownScheme(t *testing.T) {
	diags := Provider().Validate(terraform.NewResourceConfigRaw(map[string]interface{}{"scheme": "htp", "host": "h", "token": "t"}))
	if !diags.HasError() {
		t.Error("scheme htp was accepted")
	}
}
