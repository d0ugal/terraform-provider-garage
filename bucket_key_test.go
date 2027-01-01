package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// fakePermissions behaves as Garage does: Allow turns on the flags that are true,
// Deny turns off the flags that are true, and neither touches the others.
func fakePermissions(t *testing.T, granted map[string]bool) *GarageClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Permissions map[string]bool `json:"permissions"`
		}

		if strings.HasSuffix(r.URL.Path, "BucketKey") {
			_ = json.NewDecoder(r.Body).Decode(&body)

			for flag, set := range body.Permissions {
				if set {
					granted[flag] = r.URL.Path == "/v2/AllowBucketKey"
				}
			}
		}

		// Reading the key back finds nothing, which the assertions do not depend on.
		if !strings.HasSuffix(r.URL.Path, "BucketKey") {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	client, err := NewGarageClient("http", strings.TrimPrefix(srv.URL, "http://"), "token")
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestBucketKeyRevokesPermissions(t *testing.T) {
	r := resourceGarageBucketKey()

	data := func(read, write, owner bool) map[string]interface{} {
		return map[string]interface{}{"bucket_id": "b", "access_key_id": "k", "read": read, "write": write, "owner": owner}
	}

	tests := []struct {
		name string
		run  func(c *GarageClient)
		want map[string]bool
	}{
		{"create", func(c *GarageClient) {
			resourceGarageBucketKeyCreate(context.Background(), schema.TestResourceDataRaw(t, r.Schema, data(true, false, false)), c)
		}, map[string]bool{"read": true, "write": false, "owner": false}},
		{"update", func(c *GarageClient) {
			resourceGarageBucketKeyUpdate(context.Background(), schema.TestResourceDataRaw(t, r.Schema, data(true, false, false)), c)
		}, map[string]bool{"read": true, "write": false, "owner": false}},
		{"destroy", func(c *GarageClient) {
			resourceGarageBucketKeyDelete(context.Background(), schema.TestResourceDataRaw(t, r.Schema, data(true, true, true)), c)
		}, map[string]bool{"read": false, "write": false, "owner": false}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			granted := map[string]bool{"read": true, "write": true, "owner": true}
			tt.run(fakePermissions(t, granted))

			if !reflect.DeepEqual(granted, tt.want) {
				t.Errorf("granted = %v, want %v", granted, tt.want)
			}
		})
	}
}
