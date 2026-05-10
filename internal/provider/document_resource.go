// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"fmt"
	"strings"

	kivik "github.com/go-kivik/kivik/v4"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.

var (
	_ resource.Resource                = &documentResource{}
	_ resource.ResourceWithConfigure   = &documentResource{}
	_ resource.ResourceWithImportState = &documentResource{}
)

func DocumentResource() resource.Resource {
	return &documentResource{}
}

type documentResource struct {
	client *kivik.Client
}

type DocumentResourceModel struct {
	Database types.String         `tfsdk:"database"`
	Id       types.String         `tfsdk:"id"`
	Rev      types.String         `tfsdk:"rev"`
	Doc      jsontypes.Normalized `tfsdk:"doc"`
}

func (r *documentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_document"
}

func (r *documentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		Description: "A document within a database versioned using the rev",
		Attributes: map[string]schema.Attribute{
			"database": schema.StringAttribute{
				Description: "The database name, where to create the document",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "The id of the document. If not given will be generated and stored into state. Highly advised to set manually.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"rev": schema.StringAttribute{
				Description: "The rev of the document to update",
				Computed:    true,
			},
			"doc": schema.StringAttribute{
				Description: "The contents of the document as a vali JSON string. Anything but an object will fail.",
				Required:    true,
				CustomType:  jsontypes.NormalizedType{},
			},
		},
	}
}

func (r *documentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *documentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DocumentResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(data.Database.ValueString())
	if data.Id.IsNull() || data.Id.IsUnknown() {
		// post to db and update rev afterwards
		docId, rev, err := db.CreateDoc(ctx, data.Doc.StringValue.ValueString())
		if err != nil {
			resp.Diagnostics.Append(wrapKivikError(
				fmt.Sprintf("Unable to create document in database %s", data.Database.String()),
				err,
			))
		}
		data.Id = types.StringValue(docId)
		data.Rev = types.StringValue(rev)
	} else {
		rev, err := db.Put(ctx, data.Id.ValueString(), data.Doc.StringValue.ValueString())
		if err != nil {
			resp.Diagnostics.Append(wrapKivikError(
				fmt.Sprintf("Unable to create document %s in database %s", data.Id.String(), data.Database.String()),
				err,
			))
		}
		data.Rev = types.StringValue(rev)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *documentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DocumentResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(data.Database.ValueString())
	if data.Id.IsNull() || data.Id.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("id"),
			"ID needs to be set to be able to read a document",
			"Without a document ID it is not possible to read the document from the database",
		)
		return
	}
	var raw docModel
	doc := db.Get(ctx, data.Id.ValueString())
	if doc.Err() != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Unable to read document %s in database %s", data.Id.String(), data.Database.String()), doc.Err().Error())
		return
	}
	err := doc.ScanDoc(&raw)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Unable to read document %s in database %s", data.Id.String(), data.Database.String()), err.Error())
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}
	data.Rev = types.StringValue(raw.Rev)
	data.Doc = jsontypes.NewNormalizedValue(string(raw.Raw))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *documentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DocumentResourceModel
	var state DocumentResourceModel
	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(plan.Database.ValueString())
	rev, err := db.Put(ctx, plan.Id.ValueString(), plan.Doc.StringValue.ValueString(), kivik.Param("rev", state.Rev.ValueString()))
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(
			fmt.Sprintf("Unable to update document %s in database %s", plan.Id.String(), plan.Database.String()),
			err,
		))
	}
	plan.Rev = types.StringValue(rev)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *documentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DocumentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
	db := r.client.DB(state.Database.ValueString())
	rev, err := db.Delete(ctx, state.Id.ValueString(), state.Rev.ValueString())
	if err != nil {
		resp.Diagnostics.Append(wrapKivikError(
			fmt.Sprintf("Unable to update document %s in database %s", state.Id.String(), state.Database.String()),
			err,
		))
	}
	state.Rev = types.StringValue(rev)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *documentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError("The given docuemnt id is not parseable.", fmt.Sprintf("The fomrat must match {ddatabase_name}/{doc_id}. Got %s", req.ID))
		return
	}
	var state DocumentResourceModel
	state.Database = types.StringValue(idParts[0])
	state.Id = types.StringValue(idParts[1])
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
