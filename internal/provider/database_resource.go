// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	kivik "github.com/go-kivik/kivik/v4"
	_ "github.com/go-kivik/kivik/v4/couchdb" // The CouchDB driver
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &databaseResource{}
	_ resource.ResourceWithConfigure   = &databaseResource{}
	_ resource.ResourceWithImportState = &databaseResource{}
)

func NewDatabaseResource() resource.Resource {
	return &databaseResource{}
}

// databaseResource defines the resource implementation.
type databaseResource struct {
	client *kivik.Client
}

// DatabaseResourceModel describes the resource data model.
type DatabaseResourceModel struct {
	Name        types.String `tfsdk:"name"`
	Shards      types.Int32  `tfsdk:"shards"`
	Replicas    types.Int32  `tfsdk:"replicas"`
	Partitioned types.Bool   `tfsdk:"partitioned"`
}

type GetDatabaseResponse struct {
	Props GetProps `json:"props"`
}

type GetProps struct {
	Partitioned bool `json:"partitioned"`
}

func (r *databaseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *databaseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		Description: "A database",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "The name of the database to create",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-z][a-z0-9_$()+/-]*$`),
						"Must match Coudb naming constraints",
					),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"shards": schema.Int32Attribute{
				Description: "Shards, aka the number of range partitions. Default is 2, unless overridden in the cluster config",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseNonNullStateForUnknown(),
					int32planmodifier.RequiresReplace(),
				},
			},
			"replicas": schema.Int32Attribute{
				Description: "Replicas. The number of copies of the database in the cluster. The default is 3, unless overridden in the cluster config",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseNonNullStateForUnknown(),
					int32planmodifier.RequiresReplace(),
				},
			},
			"partitioned": schema.BoolAttribute{
				Description: "Whether to create a partitioned database. Default is false.",
				Optional:    true,
				Default:     booldefault.StaticBool(false),
				Computed:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *databaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	config, ok := req.ProviderData.(*kivik.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *kivik.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = config
}

func (r *databaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	p := make(map[string]any)
	if !data.Partitioned.IsNull() && !data.Partitioned.IsUnknown() {
		p["partitioned"] = data.Partitioned.ValueBool()
	}
	if !data.Shards.IsNull() && !data.Shards.IsUnknown() {
		p["q"] = data.Shards.ValueInt32()
	}
	if !data.Replicas.IsNull() && !data.Replicas.IsUnknown() {
		p["n"] = data.Replicas.ValueInt32()
	}
	opts := kivik.Params(p)
	err := r.client.CreateDB(ctx, data.Name.ValueString(), opts)
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(fmt.Sprintf("Failed to create database %s", data.Name.String()), err))
	}
	diag := readDatabase(ctx, r.client, &data)
	if diag != nil {
		resp.Diagnostics.Append(diag)
		resp.Diagnostics.AddError("Failed to read database", "Fail")
	}
	// Escape if there were errors
	if resp.Diagnostics.HasError() {
		return
	}
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *databaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	err := readDatabase(ctx, r.client, &data)
	if err != nil {
		resp.Diagnostics.Append(err)
	}
	// Escape if there were errors
	if resp.Diagnostics.HasError() {
		return
	}
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *databaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unable to update database", "Updates to a database are currently not supported")
}

func (r *databaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatabaseResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DestroyDB(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(fmt.Sprintf("Failed to delete database for %s", data.Name.String()), err))
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *databaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}
