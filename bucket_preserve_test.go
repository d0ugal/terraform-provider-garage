package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// fakeBucket serves one bucket that has two global aliases and a lifecycle rule
// added outside Terraform. It records the last update sent to it.
func fakeBucket(t *testing.T, update *string) *GarageClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/UpdateBucket" {
			body, _ := io.ReadAll(r.Body)
			*update = string(body)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"b","created":"2026-01-01T00:00:00Z","globalAliases":["added-elsewhere","mine"],`+
			`"websiteAccess":false,"keys":[],"objects":0,"bytes":0,"unfinishedUploads":0,"unfinishedMultipartUploads":0,`+
			`"unfinishedMultipartUploadParts":0,"unfinishedMultipartUploadBytes":0,"quotas":{"maxSize":null,"maxObjects":null},`+
			`"lifecycleRules":[{"ID":"abort-uploads","Status":"Enabled","AbortIncompleteMultipartUpload":{"DaysAfterInitiation":3}}]}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewGarageClient("http", strings.TrimPrefix(srv.URL, "http://"), "token")
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestExpirationKeepsOtherLifecycleRules(t *testing.T) {
	for _, days := range []int{5, 0} {
		var update string

		if err := setBucketExpiration(context.Background(), fakeBucket(t, &update), "b", days); err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(update, "abort-uploads") {
			t.Errorf("days=%d: rule added outside Terraform was dropped: %s", days, update)
		}

		if got := strings.Contains(update, expirationRuleID); got != (days > 0) {
			t.Errorf("days=%d: expiration rule present = %t: %s", days, got, update)
		}
	}
}

func TestReadKeepsManagedAlias(t *testing.T) {
	var update string

	d := schema.TestResourceDataRaw(t, resourceGarageBucket().Schema, map[string]interface{}{"global_alias": "mine"})
	d.SetId("b")

	if diags := resourceGarageBucketRead(context.Background(), d, fakeBucket(t, &update)); diags.HasError() {
		t.Fatal(diags[0].Summary)
	}

	if got := d.Get("global_alias"); got != "mine" {
		t.Errorf("global_alias = %q, want %q", got, "mine")
	}
}
