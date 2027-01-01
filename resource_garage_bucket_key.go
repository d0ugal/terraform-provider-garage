package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	garage "git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceGarageBucketKey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceGarageBucketKeyCreate,
		ReadContext:   resourceGarageBucketKeyRead,
		UpdateContext: resourceGarageBucketKeyUpdate,
		DeleteContext: resourceGarageBucketKeyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
				parts := strings.SplitN(d.Id(), "/", 2)

				if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
					return nil, fmt.Errorf("unexpected format of ID (%s), expected bucket_id/access_key_id", d.Id())
				}

				if err := d.Set("bucket_id", parts[0]); err != nil {
					return nil, err
				}

				if err := d.Set("access_key_id", parts[1]); err != nil {
					return nil, err
				}

				d.SetId(fmt.Sprintf("%s/%s", parts[0], parts[1]))

				return []*schema.ResourceData{d}, nil
			},
		},
		Schema: map[string]*schema.Schema{
			"bucket_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The bucket ID",
			},
			"access_key_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The access key ID",
			},
			"read": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Grant read permission",
			},
			"write": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Grant write permission",
			},
			"owner": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Grant owner permission",
			},
		},
	}
}

func resourceGarageBucketKeyCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	bucketID := d.Get("bucket_id").(string)
	keyID := d.Get("access_key_id").(string)

	if err := setBucketKeyPermissions(ctx, client, d); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(fmt.Sprintf("%s/%s", bucketID, keyID))

	return resourceGarageBucketKeyRead(ctx, d, m)
}

// setBucketKeyPermissions makes the key's permissions on the bucket match the
// configuration. Garage's Allow and Deny calls each act only on the flags that
// are true, so granting and revoking are separate requests. Revoking goes first,
// so the key never holds more than it did before or will after.
func setBucketKeyPermissions(ctx context.Context, client *GarageClient, d *schema.ResourceData) error {
	bucketID := d.Get("bucket_id").(string)
	keyID := d.Get("access_key_id").(string)
	read := d.Get("read").(bool)
	write := d.Get("write").(bool)
	owner := d.Get("owner").(bool)

	if !read || !write || !owner {
		resp, err := denyBucketKey(ctx, client, bucketID, keyID, !read, !write, !owner)
		if err != nil {
			return fmt.Errorf("failed to revoke bucket key permissions: %w", err)
		}

		closeBody(resp)
	}

	if !read && !write && !owner {
		return nil
	}

	perms := garage.NewApiBucketKeyPerm()
	perms.SetRead(read)
	perms.SetWrite(write)
	perms.SetOwner(owner)

	_, resp, err := client.Client.PermissionAPI.AllowBucketKey(ctx).Body(*garage.NewBucketKeyPermChangeRequest(keyID, bucketID, *perms)).Execute()
	closeBody(resp)

	if err != nil {
		return fmt.Errorf("failed to grant bucket key permissions: %w", err)
	}

	return nil
}

// denyBucketKey revokes the permissions passed as true.
func denyBucketKey(ctx context.Context, client *GarageClient, bucketID, keyID string, read, write, owner bool) (*http.Response, error) {
	perms := garage.NewApiBucketKeyPerm()
	perms.SetRead(read)
	perms.SetWrite(write)
	perms.SetOwner(owner)

	_, resp, err := client.Client.PermissionAPI.DenyBucketKey(ctx).Body(*garage.NewBucketKeyPermChangeRequest(keyID, bucketID, *perms)).Execute()

	return resp, err
}

func resourceGarageBucketKeyRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	bucketID := d.Get("bucket_id").(string)
	keyID := d.Get("access_key_id").(string)

	// Get key to check bucket associations
	key, resp, err := client.Client.AccessKeyAPI.GetKeyInfo(ctx).Id(keyID).Execute()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}

		return diag.FromErr(fmt.Errorf("failed to read key: %w", err))
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	// Find this bucket in the key's bucket list
	for _, bucket := range key.Buckets {
		if bucket.Id == bucketID {
			if bucket.Permissions.Read != nil {
				if err := d.Set("read", *bucket.Permissions.Read); err != nil {
					return diag.FromErr(err)
				}
			}

			if bucket.Permissions.Write != nil {
				if err := d.Set("write", *bucket.Permissions.Write); err != nil {
					return diag.FromErr(err)
				}
			}

			if bucket.Permissions.Owner != nil {
				if err := d.Set("owner", *bucket.Permissions.Owner); err != nil {
					return diag.FromErr(err)
				}
			}

			return nil
		}
	}

	// Garage does not list a bucket the key has no permissions on. That is what
	// was asked for if every permission is false; otherwise the grant is gone.
	if !d.Get("read").(bool) && !d.Get("write").(bool) && !d.Get("owner").(bool) {
		return nil
	}

	d.SetId("")

	return nil
}

func resourceGarageBucketKeyUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)

	if err := setBucketKeyPermissions(ctx, client, d); err != nil {
		return diag.FromErr(err)
	}

	return resourceGarageBucketKeyRead(ctx, d, m)
}

func resourceGarageBucketKeyDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	bucketID := d.Get("bucket_id").(string)
	keyID := d.Get("access_key_id").(string)

	resp, err := denyBucketKey(ctx, client, bucketID, keyID, true, true, true)
	if err := deleteError(resp, err); err != nil {
		return diag.FromErr(fmt.Errorf("failed to remove bucket key permissions: %w", err))
	}

	d.SetId("")

	return nil
}
