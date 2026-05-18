// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"encoding/json"
	"fmt"

	kivik "github.com/go-kivik/kivik/v4"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func wrapKivikError(summary string, err error) diag.Diagnostic {
	if statusErr, ok := err.(interface{ HTTPStatus() int }); ok {
		return diag.NewErrorDiagnostic(
			summary,
			fmt.Sprintf("HTTP Status Code %d", statusErr.HTTPStatus()),
		)
	} else {
		return diag.NewErrorDiagnostic(
			summary,
			err.Error(),
		)
	}
}

func readDatabase(ctx context.Context, client *kivik.Client, data *DatabaseResourceModel) diag.Diagnostic {
	db := client.DB(data.Name.ValueString())
	stats, err := db.Stats(ctx)
	if err != nil {
		return wrapKivikError(fmt.Sprintf("Failed to fetch database stats for %s", data.Name.String()), err)
	}
	data.Replicas = types.Int32Value(int32(stats.Cluster.Replicas))
	data.Shards = types.Int32Value(int32(stats.Cluster.Shards))
	res := new(GetDatabaseResponse)
	err = json.Unmarshal(stats.RawResponse, res)
	if err != nil {
		return diag.NewErrorDiagnostic("Failed to fetch partitioned Info", err.Error())
	}
	data.Partitioned = types.BoolValue(res.Props.Partitioned)
	return nil
}

type docModel struct {
	Id  string `json:"_id"`
	Rev string `json:"_rev"`
	Raw []byte `json:"-"`
}

func (d *docModel) UnmarshalJSON(data []byte) error {
	var doc = make(map[string]interface{})
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	if id, ok := doc["_id"].(string); ok {
		d.Id = id
		delete(doc, "_id")
	} else {
		return fmt.Errorf("unable to read _id from JSON")
	}
	if rev, ok := doc["_rev"].(string); ok {
		d.Rev = rev
		delete(doc, "_rev")
	} else {
		return fmt.Errorf("unable to read _rev from JSON")
	}
	v, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	d.Raw = v
	return nil
}

type DatabaseSecurityMember struct {
	Names types.List `tfsdk:"names"`
	Roles types.List `tfsdk:"roles"`
}

func parseMemberType(ctx context.Context, target *kivik.Members, data *types.Object) diag.Diagnostics {
	members := &DatabaseSecurityMember{}
	if data.IsNull() || data.IsUnknown() {
		return []diag.Diagnostic{}
	}
	diags := data.As(ctx, &members, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty:    true,
		UnhandledUnknownAsEmpty: true,
	})
	if diags.HasError() {
		return diags
	}
	var names []string
	var roles []string
	diags.Append(members.Names.ElementsAs(ctx, &names, false)...)
	diags.Append(members.Roles.ElementsAs(ctx, &roles, false)...)
	if diags.HasError() {
		return diags
	}
	target.Names = names
	target.Roles = roles
	return diags
}

func createMembersArray(ctx context.Context, arr *[]string) (basetypes.ListValue, diag.Diagnostics) {
	if arr == nil || *arr == nil || len(*arr) == 0 {
		return basetypes.NewListNull(types.StringType), diag.Diagnostics{}
	}
	return basetypes.NewListValueFrom(ctx, types.StringType, *arr)
}

func createMembers(ctx context.Context, source *kivik.Members) (basetypes.ObjectValue, diag.Diagnostics) {
	typeMap := map[string]attr.Type{
		"names": types.ListType{ElemType: types.StringType},
		"roles": types.ListType{ElemType: types.StringType},
	}
	val := make(map[string]attr.Value)
	formattedNames, diags := createMembersArray(ctx, &source.Names)
	if diags.HasError() {
		return basetypes.NewObjectNull(typeMap), diags
	}
	formattedRoles, diags := createMembersArray(ctx, &source.Roles)
	if diags.HasError() {
		return basetypes.NewObjectNull(typeMap), diags
	}
	val["names"] = formattedNames
	val["roles"] = formattedRoles
	return basetypes.NewObjectValue(typeMap, val)
}

func populateMembersFromSecurity(ctx context.Context, security *kivik.Security, data *DatabaseSecurityResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	admins, d := createMembers(ctx, &security.Admins)
	diags.Append(d...)
	members, d := createMembers(ctx, &security.Members)
	diags.Append(d...)
	if !diags.HasError() {
		data.Admins = admins
		data.Members = members
	}
	return diags
}
