// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	kivik "github.com/go-kivik/kivik/v4"
	_ "github.com/go-kivik/kivik/v4/couchdb" // The CouchDB driver
)

// Ensure ScaffoldingProvider satisfies various provider interfaces.
var _ provider.Provider = &CouchDBProvider{}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CouchDBProvider{
			version: version,
		}
	}
}

// CouchDBProvider defines the provider implementation.
type CouchDBProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

type couchDBProviderModel struct {
	Host     types.String `tfsdk:"host"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

type CouchDBConfig struct {
	Url    *url.URL
	Client *kivik.Client
}

func (p *CouchDBProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "couchdb"
	resp.Version = p.version
}

func (p *CouchDBProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Required:    true,
				Description: "The host where one of your CouchDB nodes can be reached. Inclucing the protocol",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "The username of any user able to execute the required actions for the provider",
			},
			"password": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The passowrd for the user. WIll be used to perform Basic Autentication",
			},
		},
	}
}

func (p *CouchDBProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config couchDBProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Host.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Unknown CouchDB Host", "The provider needs a known CouchDB Host specified via host")
	}

	if config.Username.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("username"), "Unknown CouchDB Username", "The provider needs a known CouchDB Username specified via username")
	}

	if config.Password.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("password"), "Unknown CouchDB Password", "The provider needs a known CouchDB Password specified via password")
	}

	if resp.Diagnostics.HasError() {
		return
	}

	u, err := url.ParseRequestURI(config.Host.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Unable to parse URL", err.Error())
	}
	u.User = url.UserPassword(config.Username.ValueString(), config.Password.ValueString())
	client, err := kivik.New("couch", u.String())
	if err != nil {
		resp.Diagnostics.AddError("Unable to connect to database", err.Error())
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *CouchDBProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDatabaseResource,
		DocumentResource,
		DatabaseSecurityResource,
	}
}

func (p *CouchDBProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return nil
}
