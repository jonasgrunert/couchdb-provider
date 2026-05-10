// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccDatabaseResource(t *testing.T) {
	t.Parallel()

	databaseName := "database_test"
	resourceAddress := fmt.Sprintf("couchdb_database.%s", databaseName)

	shardsCompare := statecheck.CompareValue(compare.ValuesSame())
	replicasCompare := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + dbConfig(databaseName, map[string]any{}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("name"),
						knownvalue.StringExact(databaseName),
					),
					shardsCompare.AddStateValue(
						resourceAddress,
						tfjsonpath.New("shards"),
					),
					replicasCompare.AddStateValue(
						resourceAddress,
						tfjsonpath.New("replicas"),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("partitioned"),
						knownvalue.Bool(false),
					),
				},
			},
			// ImportState testing
			{
				ResourceName:                         resourceAddress,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        databaseName,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func dbConfig(name string, opts map[string]any) string {
	res := []byte(fmt.Sprintf(`
resource "couchdb_database" "%s" {
  name        = "%s"
`, name, name))
	for key, val := range opts {
		res = fmt.Appendf(res, "%s = %q\n", key, val)
	}
	return string(fmt.Append(res, "}"))
}
