package main

import (
	"context"
	"fmt"
	"net/http"

	garage "git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceGarageKey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceGarageKeyCreate,
		ReadContext:   resourceGarageKeyRead,
		UpdateContext: resourceGarageKeyUpdate,
		DeleteContext: resourceGarageKeyDelete,
		Importer:      &schema.ResourceImporter{},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The name of the access key",
			},
			"access_key_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The access key ID",
			},
			"secret_access_key": {
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   true,
				Description: "The secret access key",
			},
		},
	}
}

func resourceGarageKeyCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	name := d.Get("name").(string)

	keyBody := garage.NewUpdateKeyRequestBody()
	keyBody.SetName(name)

	key, resp, err := client.Client.AccessKeyAPI.CreateKey(ctx).Body(*keyBody).Execute()
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create key: %w", err))
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	d.SetId(key.AccessKeyId)

	if err := d.Set("access_key_id", key.AccessKeyId); err != nil {
		return diag.FromErr(err)
	}

	if key.SecretAccessKey.IsSet() {
		secret := key.SecretAccessKey.Get()
		if secret != nil {
			if err := d.Set("secret_access_key", *secret); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	return nil
}

func resourceGarageKeyRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	keyID := d.Id()

	// An imported key has no secret yet, so ask Garage for it
	needSecret := d.Get("secret_access_key").(string) == ""

	key, resp, err := client.Client.AccessKeyAPI.GetKeyInfo(ctx).Id(keyID).ShowSecretKey(needSecret).Execute()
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

	if err := d.Set("access_key_id", key.AccessKeyId); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("name", key.Name); err != nil {
		return diag.FromErr(err)
	}

	if secret := key.SecretAccessKey.Get(); needSecret && secret != nil {
		if err := d.Set("secret_access_key", *secret); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceGarageKeyUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	if !d.HasChange("name") {
		return nil
	}

	client := m.(*GarageClient)

	body := garage.NewUpdateKeyRequestBody()
	body.SetName(d.Get("name").(string))

	// Rename in place, so the key ID and secret stay the same.
	_, resp, err := client.Client.AccessKeyAPI.UpdateKey(ctx).Id(d.Id()).UpdateKeyRequestBody(*body).Execute()
	if resp != nil && resp.Body != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to rename key: %w", err))
	}

	return nil
}

func resourceGarageKeyDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)

	resp, err := client.Client.AccessKeyAPI.DeleteKey(ctx).Id(d.Id()).Execute()
	if err := deleteError(resp, err); err != nil {
		return diag.FromErr(fmt.Errorf("failed to delete key: %w", err))
	}

	d.SetId("")

	return nil
}
