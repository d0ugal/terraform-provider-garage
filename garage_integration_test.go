package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// apply runs a plan and apply for one resource, as Terraform would.
func apply(ctx context.Context, t *testing.T, r *schema.Resource, state *terraform.InstanceState, cfg map[string]interface{}, m interface{}) (*terraform.InstanceState, error) {
	t.Helper()

	diff, err := r.Diff(ctx, state, terraform.NewResourceConfigRaw(cfg), m)
	if err != nil {
		t.Fatal(err)
	}

	if diff == nil {
		return state, nil
	}

	next, diags := r.Apply(ctx, state, diff, m)
	if diags.HasError() {
		return next, &diagError{diags[0].Summary}
	}

	return next, nil
}

type diagError struct{ s string }

func (e *diagError) Error() string { return e.s }

func TestGarageLifecycle(t *testing.T) {
	host := os.Getenv("GARAGE_TEST_HOST")
	if host == "" {
		t.Skip("set GARAGE_TEST_HOST and GARAGE_TEST_TOKEN to run against a real Garage")
	}

	c, _ := NewGarageClient("http", host, os.Getenv("GARAGE_TEST_TOKEN"))
	ctx := context.Background()
	// Aliases are unique per run so the test can be repeated against one server.
	run := strconv.FormatInt(time.Now().UnixNano(), 36)
	exists := func(id string) bool {
		_, _, err := c.Client.AccessKeyAPI.GetKeyInfo(ctx).Id(id).Execute()
		return err == nil
	}

	t.Run("destroy revokes key", func(t *testing.T) {
		r := resourceGarageKey()

		s, err := apply(ctx, t, r, nil, map[string]interface{}{"name": "destroy-me"}, c)
		if err != nil {
			t.Fatal(err)
		}

		if _, diags := r.Apply(ctx, s, &terraform.InstanceDiff{Destroy: true}, c); diags.HasError() {
			t.Fatal(diags[0].Summary)
		}

		if exists(s.ID) {
			t.Error("key is still valid after destroy")
		}
	})

	t.Run("rename does not leave old key", func(t *testing.T) {
		r := resourceGarageKey()

		s, err := apply(ctx, t, r, nil, map[string]interface{}{"name": "old-name"}, c)
		if err != nil {
			t.Fatal(err)
		}

		n, err := apply(ctx, t, r, s, map[string]interface{}{"name": "new-name"}, c)
		if err != nil {
			t.Fatal(err)
		}

		if n.ID != s.ID && exists(s.ID) {
			t.Errorf("old key %s still valid after rename", s.ID)
		}
	})

	t.Run("destroy removes bucket", func(t *testing.T) {
		r := resourceGarageBucket()

		s, err := apply(ctx, t, r, nil, map[string]interface{}{"global_alias": "destroy-bucket-" + run}, c)
		if err != nil {
			t.Fatal(err)
		}

		if _, diags := r.Apply(ctx, s, &terraform.InstanceDiff{Destroy: true}, c); diags.HasError() {
			t.Fatal(diags[0].Summary)
		}

		if _, _, err := c.Client.BucketAPI.GetBucketInfo(ctx).Id(s.ID).Execute(); err == nil {
			t.Error("bucket still exists after destroy")
		}
	})

	t.Run("alias rename applies", func(t *testing.T) {
		r := resourceGarageBucket()

		s, err := apply(ctx, t, r, nil, map[string]interface{}{"global_alias": "alias-before-" + run}, c)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := apply(ctx, t, r, s, map[string]interface{}{"global_alias": "alias-after-" + run}, c); err != nil {
			t.Fatal(err)
		}

		b, _, err := c.Client.BucketAPI.GetBucketInfo(ctx).Id(s.ID).Execute()
		if err != nil {
			t.Fatal(err)
		}

		if len(b.GlobalAliases) != 1 || b.GlobalAliases[0] != "alias-after-"+run {
			t.Errorf("aliases = %v, want [alias-after-%s]", b.GlobalAliases, run)
		}
	})

	t.Run("expiration_days set, read back and removed", func(t *testing.T) {
		r := resourceGarageBucket()

		s, err := apply(ctx, t, r, nil, map[string]interface{}{"global_alias": "expiring-" + run, "expiration_days": 7}, c)
		if err != nil {
			t.Fatal(err)
		}

		s, diags := r.RefreshWithoutUpgrade(ctx, s, c)
		if diags.HasError() || s.Attributes["expiration_days"] != "7" {
			t.Fatalf("expiration_days after refresh = %q %v", s.Attributes["expiration_days"], diags)
		}

		if _, err := apply(ctx, t, r, s, map[string]interface{}{"global_alias": "expiring-" + run}, c); err != nil {
			t.Fatal(err)
		}

		b, _, err := c.Client.BucketAPI.GetBucketInfo(ctx).Id(s.ID).Execute()
		if err != nil {
			t.Fatal(err)
		}

		if len(b.LifecycleRules) != 0 {
			t.Errorf("lifecycle rules remain: %v", b.LifecycleRules)
		}
	})

	t.Run("downgrade and destroy revoke permissions", func(t *testing.T) {
		b, err := apply(ctx, t, resourceGarageBucket(), nil, map[string]interface{}{"global_alias": "perms-" + run}, c)
		if err != nil {
			t.Fatal(err)
		}

		k, err := apply(ctx, t, resourceGarageKey(), nil, map[string]interface{}{"name": "perms"}, c)
		if err != nil {
			t.Fatal(err)
		}

		granted := func() string {
			info, _, err := c.Client.AccessKeyAPI.GetKeyInfo(ctx).Id(k.ID).Execute()
			if err != nil {
				t.Fatal(err)
			}

			for _, x := range info.Buckets {
				p := x.Permissions
				return fmt.Sprintf("read=%t write=%t owner=%t", p.GetRead(), p.GetWrite(), p.GetOwner())
			}

			return "none"
		}

		r := resourceGarageBucketKey()
		cfg := map[string]interface{}{"bucket_id": b.ID, "access_key_id": k.ID, "read": true, "write": true, "owner": true}

		s, err := apply(ctx, t, r, nil, cfg, c)
		if err != nil {
			t.Fatal(err)
		}

		cfg["write"], cfg["owner"] = false, false

		s, err = apply(ctx, t, r, s, cfg, c)
		if err != nil {
			t.Fatal(err)
		}

		if got, want := granted(), "read=true write=false owner=false"; got != want {
			t.Errorf("after downgrade: %s, want %s", got, want)
		}

		if _, diags := r.Apply(ctx, s, &terraform.InstanceDiff{Destroy: true}, c); diags.HasError() {
			t.Fatal(diags[0].Summary)
		}

		if got := granted(); got != "none" {
			t.Errorf("after destroy: %s, want none", got)
		}
	})
}
