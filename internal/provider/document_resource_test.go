// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccDocumentResource(t *testing.T) {
	t.Parallel()

	databaseName := "doc_test"
	docName := "doc_test"
	resourceAddress := fmt.Sprintf("couchdb_document.%s", docName)

	revCompare := statecheck.CompareValue(compare.ValuesDiffer())
	baseConfig := providerConfig + dbConfig(databaseName, map[string]any{})
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: baseConfig + docConfig(databaseName, docName, map[string]any{"Hello": "World"}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("database"),
						knownvalue.StringExact(databaseName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("id"),
						knownvalue.StringExact(docName),
					),
					revCompare.AddStateValue(
						resourceAddress,
						tfjsonpath.New("rev"),
					),
				},
			},
			// ImportState testing
			{
				ResourceName:      resourceAddress,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf("%s/%s", databaseName, docName),
			},
			// Update and Read testing
			{
				Config: baseConfig + docConfig(databaseName, docName, map[string]any{"Hello": "Again"}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("database"),
						knownvalue.StringExact(databaseName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("id"),
						knownvalue.StringExact(docName),
					),
					revCompare.AddStateValue(
						resourceAddress,
						tfjsonpath.New("rev"),
					),
				},
			},
		},
	})
}

func docConfig(database string, id string, doc map[string]any) string {
	docString, err := json.Marshal(doc)
	if err != nil {
		log.Fatal("Unable to marshal json")
	}
	return fmt.Sprintf(`
resource "couchdb_document" "%s" {
  database        = couchdb_database.%s.name
  id              = "%s"
  doc             = "%s"
}
`,
		id,
		database,
		id,
		strings.ReplaceAll(string(docString), "\"", "\\\""),
	)
}
