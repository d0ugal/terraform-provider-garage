package main

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	garage "git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceGarageBucket() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceGarageBucketCreate,
		ReadContext:   resourceGarageBucketRead,
		UpdateContext: resourceGarageBucketUpdate,
		DeleteContext: resourceGarageBucketDelete,
		Importer:      &schema.ResourceImporter{},
		CustomizeDiff: checkWebsiteDocuments,
		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The bucket ID",
			},
			"global_alias": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Global alias for the bucket (this appears as the name in garage bucket list)",
			},
			"bytes": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of bytes used by objects in this bucket",
			},
			"objects": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Number of objects in this bucket",
			},
			"expiration_days": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
				Description:      "Number of days after which objects in this bucket will be automatically deleted. Set to 0 to disable expiration.",
			},
			"max_size": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
				Description:      "Maximum size quota for this bucket",
			},
			"max_objects": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
				Description:      "Maximum number of objects quota for this bucket",
			},
			"website_access_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether website access is enabled for this bucket",
			},
			"website_access_index_document": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Which document to serve as index page for this bucket",
			},
			"website_access_error_document": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Which document to serve as error page for this bucket",
			},
		},
	}
}

// checkWebsiteDocuments rejects documents that Garage would never receive, which
// would otherwise show as a change on every plan.
func checkWebsiteDocuments(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if !d.NewValueKnown("website_access_enabled") || d.Get("website_access_enabled").(bool) {
		return nil
	}

	raw := d.GetRawConfig()

	for _, name := range []string{"website_access_index_document", "website_access_error_document"} {
		configured := !raw.IsNull() && !raw.GetAttr(name).IsNull()
		// Diffs built without a raw configuration, as in tests, only have values.
		if raw.IsNull() {
			_, configured = d.GetOk(name)
		}

		if configured {
			return fmt.Errorf("%s needs website_access_enabled = true", name)
		}
	}

	return nil
}

func resourceGarageBucketCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	globalAlias := d.Get("global_alias").(string)

	bucketInfo := garage.NewCreateBucketRequest()
	if globalAlias != "" {
		bucketInfo.SetGlobalAlias(globalAlias)
	}

	bucket, resp, err := client.Client.BucketAPI.CreateBucket(ctx).CreateBucketRequest(*bucketInfo).Execute()
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create bucket: %w", err))
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	d.SetId(bucket.Id)

	if err := d.Set("id", bucket.Id); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("bytes", bucket.Bytes); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("objects", bucket.Objects); err != nil {
		return diag.FromErr(err)
	}

	if len(bucket.GlobalAliases) > 0 {
		if err := d.Set("global_alias", bucket.GlobalAliases[0]); err != nil {
			return diag.FromErr(err)
		}
	}

	// Set quotas if specified
	quotas := garage.NewApiBucketQuotas()
	doUpdate := false

	if val, ok := d.GetOk("max_size"); ok {
		quotas.SetMaxSize(int64(val.(int)))

		doUpdate = true
	}

	if val, ok := d.GetOk("max_objects"); ok {
		quotas.SetMaxObjects(int64(val.(int)))

		doUpdate = true
	}

	// Set website access if specified
	websiteAccessEnabled := d.Get("website_access_enabled").(bool)

	websiteAccess := garage.NewUpdateBucketWebsiteAccess(websiteAccessEnabled)
	if websiteAccessEnabled {
		doUpdate = true

		if val, ok := d.GetOk("website_access_index_document"); ok {
			websiteAccess.SetIndexDocument(val.(string))
		} else {
			websiteAccess.SetIndexDocument("index.html")
		}

		if val, ok := d.GetOk("website_access_error_document"); ok {
			websiteAccess.SetErrorDocument(val.(string))
		}
	}

	if doUpdate {
		bucketUpdate := garage.NewUpdateBucketRequestBody()
		bucketUpdate.SetQuotas(*quotas)
		bucketUpdate.SetWebsiteAccess(*websiteAccess)

		_, resp, err := client.Client.BucketAPI.UpdateBucket(ctx).Id(bucket.Id).UpdateBucketRequestBody(*bucketUpdate).Execute()
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to update bucket: %w", err))
		}

		defer func() {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
		}()
	}

	// Set expiration policy if specified
	if expirationDays, ok := d.GetOk("expiration_days"); ok && expirationDays.(int) > 0 {
		if err := setBucketExpiration(ctx, client, bucket.Id, expirationDays.(int)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set expiration policy: %w", err))
		}

		if err := d.Set("expiration_days", expirationDays.(int)); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceGarageBucketRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	bucketID := d.Id()

	bucket, resp, err := client.Client.BucketAPI.GetBucketInfo(ctx).Id(bucketID).Execute()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}

		return diag.FromErr(fmt.Errorf("failed to read bucket: %w", err))
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if err := d.Set("id", bucket.Id); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("bytes", bucket.Bytes); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("objects", bucket.Objects); err != nil {
		return diag.FromErr(err)
	}

	quotas := bucket.GetQuotas()
	if val, ok := quotas.GetMaxSizeOk(); ok {
		if err := d.Set("max_size", val); err != nil {
			return diag.FromErr(err)
		}
	}

	if val, ok := quotas.GetMaxObjectsOk(); ok {
		if err := d.Set("max_objects", val); err != nil {
			return diag.FromErr(err)
		}
	}

	var websiteAccess garage.GetBucketInfoWebsiteResponse
	if bucket.WebsiteAccess {
		websiteAccess = bucket.GetWebsiteConfig()
	}

	if err := d.Set("website_access_enabled", bucket.WebsiteAccess); err != nil {
		return diag.FromErr(err)
	}

	_, indexDocumentSet := d.GetOk("website_access_index_document")
	newIndexDocument := websiteAccess.GetIndexDocument()
	// "nil" is mapped to the "index.html" default when updating the resource
	// Account for the default here to prevent updating the resource again
	if indexDocumentSet || newIndexDocument != "index.html" {
		if err := d.Set("website_access_index_document", newIndexDocument); err != nil {
			return diag.FromErr(err)
		}
	}

	if err := d.Set("website_access_error_document", websiteAccess.GetErrorDocument()); err != nil {
		return diag.FromErr(err)
	}

	// A bucket can hold several global aliases. Keep the managed one while the
	// bucket still has it, so one added elsewhere is not mistaken for a rename.
	if len(bucket.GlobalAliases) > 0 && !slices.Contains(bucket.GlobalAliases, d.Get("global_alias").(string)) {
		if err := d.Set("global_alias", bucket.GlobalAliases[0]); err != nil {
			return diag.FromErr(err)
		}
	}

	if err := d.Set("expiration_days", bucketExpirationDays(bucket.LifecycleRules)); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceGarageBucketUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)
	bucketID := d.Id()

	// Handle quota changes
	doUpdate := false

	var quotas *garage.ApiBucketQuotas

	if d.HasChanges("max_size", "max_objects") {
		doUpdate = true

		quotas = garage.NewApiBucketQuotas()
		if val, ok := d.GetOk("max_size"); ok {
			quotas.SetMaxSize(int64(val.(int)))
		}

		if val, ok := d.GetOk("max_objects"); ok {
			quotas.SetMaxObjects(int64(val.(int)))
		}
	}

	// Handle website access changes
	var websiteAccess *garage.UpdateBucketWebsiteAccess

	if d.HasChanges("website_access_enabled", "website_access_index_document", "website_access_error_document") {
		doUpdate = true
		websiteAccessEnabled := d.Get("website_access_enabled").(bool)

		websiteAccess = garage.NewUpdateBucketWebsiteAccess(websiteAccessEnabled)
		if websiteAccessEnabled {
			if val, ok := d.GetOk("website_access_index_document"); ok {
				websiteAccess.SetIndexDocument(val.(string))
			} else {
				websiteAccess.SetIndexDocument("index.html")
			}

			if val, ok := d.GetOk("website_access_error_document"); ok {
				websiteAccess.SetErrorDocument(val.(string))
			}
		}
	}

	if doUpdate {
		bucketUpdate := garage.NewUpdateBucketRequestBody()
		if quotas != nil {
			bucketUpdate.SetQuotas(*quotas)
		}

		if websiteAccess != nil {
			bucketUpdate.SetWebsiteAccess(*websiteAccess)
		}

		_, resp, err := client.Client.BucketAPI.UpdateBucket(ctx).Id(bucketID).UpdateBucketRequestBody(*bucketUpdate).Execute()
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to update bucket: %w", err))
		}

		defer func() {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
		}()
	}

	if d.HasChange("global_alias") {
		oldAlias, newAlias := d.GetChange("global_alias")
		if err := renameBucketAlias(ctx, client, bucketID, oldAlias.(string), newAlias.(string)); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChange("expiration_days") {
		if err := setBucketExpiration(ctx, client, bucketID, d.Get("expiration_days").(int)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to update expiration policy: %w", err))
		}
	}

	return resourceGarageBucketRead(ctx, d, m)
}

func resourceGarageBucketDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*GarageClient)

	// Garage refuses to delete a bucket that still holds objects.
	resp, err := client.Client.BucketAPI.DeleteBucket(ctx).Id(d.Id()).Execute()
	if err := deleteError(resp, err); err != nil {
		return diag.FromErr(fmt.Errorf("failed to delete bucket: %w", err))
	}

	d.SetId("")

	return nil
}

// expirationRuleID identifies the lifecycle rule managed by expiration_days.
const expirationRuleID = "expire-after-days"

// setBucketExpiration sets the rule managed by expiration_days, leaving any other
// lifecycle rule on the bucket as it is. Zero days removes the managed rule.
func setBucketExpiration(ctx context.Context, client *GarageClient, bucketID string, days int) error {
	// Garage only replaces the whole list, so read the other rules to send back.
	bucket, getResp, err := client.Client.BucketAPI.GetBucketInfo(ctx).Id(bucketID).Execute()
	closeBody(getResp)

	if err != nil {
		return fmt.Errorf("failed to read lifecycle rules: %w", err)
	}

	rules := []garage.LifecycleRule{}

	for _, rule := range bucket.LifecycleRules {
		if id, _ := rule.ID.(string); id != expirationRuleID {
			rules = append(rules, rule)
		}
	}

	if days > 0 {
		expiration := garage.NewLifecycleExpiration()
		expiration.SetDays(int64(days))

		rule := garage.NewLifecycleRule("Enabled")
		rule.ID = expirationRuleID
		rule.SetExpiration(*expiration)
		rules = append(rules, *rule)
	}

	body := garage.NewUpdateBucketRequestBody()
	body.SetLifecycleRules(rules)

	_, resp, err := client.Client.BucketAPI.UpdateBucket(ctx).Id(bucketID).UpdateBucketRequestBody(*body).Execute()
	if resp != nil && resp.Body != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	return err
}

// bucketExpirationDays returns the days of the managed expiration rule, or zero.
func bucketExpirationDays(rules []garage.LifecycleRule) int {
	for _, rule := range rules {
		if id, _ := rule.ID.(string); id != expirationRuleID {
			continue
		}

		expiration := rule.GetExpiration()

		return int(expiration.GetDays())
	}

	return 0
}

// renameBucketAlias adds the new global alias before removing the old one, so the
// bucket is never left without a name.
func renameBucketAlias(ctx context.Context, client *GarageClient, bucketID, oldAlias, newAlias string) error {
	if newAlias != "" {
		alias := garage.BucketAliasEnumOneOfAsBucketAliasEnum(garage.NewBucketAliasEnumOneOf(bucketID, newAlias))

		_, resp, err := client.Client.BucketAliasAPI.AddBucketAlias(ctx).BucketAliasEnum(alias).Execute()
		if resp != nil && resp.Body != nil {
			defer func() { _ = resp.Body.Close() }()
		}

		if err != nil {
			return fmt.Errorf("failed to add alias %q: %w", newAlias, err)
		}
	}

	if oldAlias != "" {
		alias := garage.BucketAliasEnumOneOfAsBucketAliasEnum(garage.NewBucketAliasEnumOneOf(bucketID, oldAlias))

		_, resp, err := client.Client.BucketAliasAPI.RemoveBucketAlias(ctx).BucketAliasEnum(alias).Execute()
		if resp != nil && resp.Body != nil {
			defer func() { _ = resp.Body.Close() }()
		}

		if err != nil {
			return fmt.Errorf("failed to remove alias %q: %w", oldAlias, err)
		}
	}

	return nil
}
