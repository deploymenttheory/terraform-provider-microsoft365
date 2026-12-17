package graphBetaWindowsQualityUpdatePolicy

import (
	"context"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	planmodifiers "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/plan_modifiers"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	commonschemagraphbeta "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema/graph_beta/device_management"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"
)

const (
	ResourceName  = "microsoft365_graph_beta_device_management_windows_quality_update_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &WindowsQualityUpdatePolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &WindowsQualityUpdatePolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &WindowsQualityUpdatePolicyResource{}

	// Enables plan modification/diff suppression
	_ resource.ResourceWithModifyPlan = &WindowsQualityUpdatePolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &WindowsQualityUpdatePolicyResource{}

	// Enables cross-attribute validation of approval_settings
	_ resource.ResourceWithValidateConfig = &WindowsQualityUpdatePolicyResource{}
)

func NewWindowsQualityUpdatePolicyResource() resource.Resource {
	return &WindowsQualityUpdatePolicyResource{
		ReadPermissions: []string{
			"DeviceManagementConfiguration.Read.All",
		},
		WritePermissions: []string{
			"DeviceManagementConfiguration.ReadWrite.All",
		},
		ResourcePath: "/deviceManagement/WindowsQualityUpdatePolicies",
	}
}

type WindowsQualityUpdatePolicyResource struct {
	client           *msgraphbetasdk.GraphServiceClient
	ReadPermissions  []string
	WritePermissions []string
	ResourcePath     string
}

// Metadata returns the resource type name.
func (r *WindowsQualityUpdatePolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

func (r *WindowsQualityUpdatePolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetGraphBetaClientForResource(ctx, req, resp, ResourceName)
}

// ImportState imports the resource state.
func (r *WindowsQualityUpdatePolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity schema for this resource, used by list operations to uniquely identify instances
func (r *WindowsQualityUpdatePolicyResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the schema for the resource.
func (r *WindowsQualityUpdatePolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Windows quality update policies in Microsoft Intune using the `/deviceManagement/WindowsQualityUpdatePolicies` endpoint. This resource is used to control Windows quality update deployment, including hotpatch enablement for non-security updates without device reboots.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					planmodifiers.UseStateForUnknownString(),
				},
				MarkdownDescription: "The Intune quality update policy id.",
			},
			"display_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The display name for the policy. Max allowed length is 200 chars.",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(200),
				},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Optional description of the resource. Maximum length is 1500 characters.",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(1500),
				},
			},
			"hotpatch_enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Indicates if hotpatch is enabled for the tenants. When 'true', tenant can apply quality updates without rebooting their devices. When 'false', tenant devices will receive cold patch associated with Windows quality updates.",
			},
			"approval_settings": schema.SetNestedAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "How quality updates are approved for each update cadence and category. " +
					"Each combination of `windows_quality_update_cadence` and `windows_quality_update_category` may appear at most once. " +
					"When omitted, Intune assigns its default approval settings and they are recorded in state. " +
					"Combinations left out of a configured set keep the value Intune assigns them and are not tracked by Terraform.",
				PlanModifiers: []planmodifier.Set{
					planmodifiers.UseStateForUnknownSet(),
				},
				Validators: []validator.Set{
					// Graph documents a maximum of six approval settings per policy.
					setvalidator.SizeBetween(1, 6),
				},
				// Every nested attribute is Optional+Computed even where it is required in practice
				// (ValidateConfig enforces that). Terraform core only keeps the prior value of an
				// omitted Optional+Computed nested attribute when none of its children are
				// non-computed; otherwise omitting approval_settings would plan its removal on
				// every run, against the Intune defaults recorded in state.
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"windows_quality_update_cadence": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Required. The release cadence the setting applies to. Possible values are: `monthly`, `outOfBand`.",
							Validators: []validator.String{
								stringvalidator.OneOf("monthly", "outOfBand"),
							},
						},
						"windows_quality_update_category": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Required. The update category the setting applies to. Possible values are: `security`, `nonSecurity`, `quickMachineRecovery`.",
							Validators: []validator.String{
								stringvalidator.OneOf("security", "nonSecurity", "quickMachineRecovery"),
							},
						},
						"approval_method_type": schema.StringAttribute{
							Optional: true,
							Computed: true,
							MarkdownDescription: "Required. How updates of this cadence and category are approved. Possible values are: `manual`, `automatic`. " +
								"`automatic` requires `deferred_deployment_in_day`; `manual` does not accept it.",
							Validators: []validator.String{
								stringvalidator.OneOf("manual", "automatic"),
							},
						},
						"deferred_deployment_in_day": schema.Int32Attribute{
							Optional: true,
							Computed: true,
							MarkdownDescription: "The number of days after release that an automatically approved update is deployed. " +
								"Required when `approval_method_type` is `automatic`.",
							PlanModifiers: []planmodifier.Int32{
								nullWhenNotConfiguredInt32{},
							},
							Validators: []validator.Int32{
								int32validator.AtLeast(0),
							},
						},
					},
				},
			},
			"created_date_time": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp of when the profile was created. The value cannot be modified and is automatically populated when the profile is created.",
			},
			"last_modified_date_time": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp of when the profile was modified. The value cannot be modified and is automatically populated when the profile is modified.",
			},
			"role_scope_tag_ids": schema.SetAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Set of scope tag IDs for this Settings Catalog template profile.",
				PlanModifiers: []planmodifier.Set{
					planmodifiers.DefaultSetValue(
						[]attr.Value{types.StringValue("0")},
					),
				},
			},
			"assignments": commonschemagraphbeta.WindowsSoftwareUpdateAssignmentsSchema(),
			"timeouts":    commonschema.ResourceTimeouts(ctx),
		},
	}
}
