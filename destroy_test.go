package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestDestroyCallsGarage(t *testing.T) {
	tests := []struct {
		name     string
		resource *schema.Resource
		want     string
	}{
		{"key", resourceGarageKey(), "POST /v2/DeleteKey?id=abc"},
		{"bucket", resourceGarageBucket(), "POST /v2/DeleteBucket?id=abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Method + " " + r.URL.String()
			}))
			defer srv.Close()

			client, err := NewGarageClient("http", strings.TrimPrefix(srv.URL, "http://"), "token")
			if err != nil {
				t.Fatal(err)
			}

			d := tt.resource.TestResourceData()
			d.SetId("abc")

			if diags := tt.resource.DeleteContext(context.Background(), d, client); diags.HasError() {
				t.Fatal(diags[0].Summary)
			}

			if got != tt.want {
				t.Errorf("request = %q, want %q", got, tt.want)
			}
		})
	}
}
