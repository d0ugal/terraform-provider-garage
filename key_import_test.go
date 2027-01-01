package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// An imported key must have its secret, or whatever uses it gets an empty one.
func TestReadFetchesAMissingSecret(t *testing.T) {
	var query string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery

		secret := "null"
		if r.URL.Query().Get("showSecretKey") == "true" {
			secret = `"s3cret"`
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"accessKeyId":"GK1","name":"app","expired":false,"buckets":[],` +
			`"permissions":{},"secretAccessKey":` + secret + `}`))
	}))
	t.Cleanup(srv.Close)

	client, err := NewGarageClient("http", strings.TrimPrefix(srv.URL, "http://"), "token")
	if err != nil {
		t.Fatal(err)
	}

	d := schema.TestResourceDataRaw(t, resourceGarageKey().Schema, map[string]interface{}{})
	d.SetId("GK1")

	for range 2 {
		if diags := resourceGarageKeyRead(context.Background(), d, client); diags.HasError() {
			t.Fatal(diags)
		}

		if got := d.Get("secret_access_key"); got != "s3cret" {
			t.Errorf("secret = %q, want the one Garage has", got)
		}
	}

	if strings.Contains(query, "showSecretKey=true") {
		t.Error("the secret was requested again although it was known")
	}
}
