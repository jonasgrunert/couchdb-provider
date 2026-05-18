// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"fmt"

	kivik "github.com/go-kivik/kivik/v4"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.

var (
	_       resource.Resource                = &databaseSecurityResource{}
	_       resource.ResourceWithConfigure   = &databaseSecurityResource{}
	_       resource.ResourceWithImportState = &databaseSecurityResource{}
	members map[string]schema.Attribute      = map[string]schema.Attribute{
		"names": schema.ListAttribute{
			Description: "Direct user names",
			ElementType: types.StringType,
			Optional:    true,
		},
		"roles": schema.ListAttribute{
			Description: "Arbitrary roles",
			ElementType: types.StringType,
			Optional:    true,
		},
	}
)

func DatabaseSecurityResource() resource.Resource {
	return &databaseSecurityResource{}
}

type databaseSecurityResource struct {
	client *kivik.Client
}

type DatabaseSecurityResourceModel struct {
	Database types.String `tfsdk:"database"`
	Admins   types.Object `tfsdk:"admins"`
	Members  types.Object `tfsdk:"members"`
}

func (r *databaseSecurityResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_security"
}

func (r *databaseSecurityResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		Description: "The security document of a database",
		Attributes: map[string]schema.Attribute{
			"database": schema.StringAttribute{
				Description: "The database name of the security to manage",
				Required:    true,
			},
			"admins": schema.SingleNestedAttribute{
				Description: "The people and roles able to update internal document like views of this database",
				Attributes:  members,
				Optional:    true,
			},
			"members": schema.SingleNestedAttribute{
				Description: "The people and roles able to manage normal documents in this database",
				Attributes:  members,
				Optional:    true,
			},
		},
	}
}

func (r *databaseSecurityResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *databaseSecurityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseSecurityResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(data.Database.ValueString())
	security := &kivik.Security{}
	resp.Diagnostics.Append(parseMemberType(ctx, &security.Admins, &data.Admins)...)
	resp.Diagnostics.Append(parseMemberType(ctx, &security.Members, &data.Members)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := db.SetSecurity(ctx, security)
	resp.Diagnostics.Append(populateMembersFromSecurity(ctx, security, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(fmt.Sprintf("Unable to update security object in database %s", data.Database.String()), err))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *databaseSecurityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseSecurityResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(data.Database.ValueString())
	security, err := db.Security(ctx)
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(
			fmt.Sprintf("Unable to get Security of database %s", data.Database.String()),
			err,
		))
		return
	}
	resp.Diagnostics.Append(populateMembersFromSecurity(ctx, security, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *databaseSecurityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DatabaseSecurityResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(data.Database.ValueString())
	security := &kivik.Security{}
	resp.Diagnostics.Append(parseMemberType(ctx, &security.Admins, &data.Admins)...)
	resp.Diagnostics.Append(parseMemberType(ctx, &security.Members, &data.Members)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := db.SetSecurity(ctx, security)
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(fmt.Sprintf("Unable to update security object in database %s", data.Database.String()), err))
	}
	resp.Diagnostics.Append(populateMembersFromSecurity(ctx, security, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *databaseSecurityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DatabaseSecurityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(state.Database.ValueString())
	security := &kivik.Security{}
	err := db.SetSecurity(ctx, security)
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(fmt.Sprintf("Unable to update security object in database %s", state.Database.String()), err))
	}
	resp.State.RemoveResource(ctx)
}

func (r *databaseSecurityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("database"), req, resp)
}
