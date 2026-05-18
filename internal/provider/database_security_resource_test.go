// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/go-kivik/kivik/v4"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccDatabaseSecurityResource(t *testing.T) {
	t.Parallel()

	databaseName := "security_test"
	resourceAddress := fmt.Sprintf("couchdb_database_security.%s_security", databaseName)
	security := &kivik.Security{
		Admins: kivik.Members{
			Names: []string{"test"},
			Roles: []string{"test1", "test2"},
		},
	}
	sec_security := &kivik.Security{
		Members: kivik.Members{
			Roles: []string{},
		},
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + dbConfig(databaseName, map[string]any{}) + dbSecurityConfig(databaseName, security),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("database"),
						knownvalue.StringExact(databaseName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("admins"),
						membersToMatch(&security.Admins),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("members"),
						membersToMatch(&security.Members),
					),
				},
			},
			// ImportState testing
			{
				ResourceName:                         resourceAddress,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        databaseName,
				ImportStateVerifyIdentifierAttribute: "database",
			},
			// Update and Read testing
			{
				Config: providerConfig + dbConfig(databaseName, map[string]any{}) + dbSecurityConfig(databaseName, sec_security),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("database"),
						knownvalue.StringExact(databaseName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("admins"),
						membersToMatch(&sec_security.Admins),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("members"),
						membersToMatch(&sec_security.Members),
					),
				},
			},
		},
	})
}

func dbSecurityConfig(database string, security *kivik.Security) string {
	return fmt.Sprintf(`
resource "couchdb_database_security" "%s_security" {
  database        = couchdb_database.%s.name
  %s
  %s
}
`,
		database,
		database,
		membersToTF("admins", &security.Admins),
		membersToTF("members", &security.Members),
	)
}

func membersToTF(name string, members *kivik.Members) string {
	if members == nil {
		return ""
	}
	return fmt.Sprintf(`%s = {
		%s
		%s
	}`, name, listToTF("names", members.Names), listToTF("roles", members.Roles))
}

func listToTF(name string, list []string) string {
	if len(list) == 0 {
		return ""
	}
	b, err := json.Marshal(list)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%s = %s", name, b)
}

func membersToMatch(member *kivik.Members) knownvalue.Check {
	check := make(map[string]knownvalue.Check)
	check["names"] = listToMatch(&member.Names)
	check["roles"] = listToMatch(&member.Roles)
	return knownvalue.ObjectExact(check)
}

func listToMatch(list *[]string) knownvalue.Check {
	if list == nil || *list == nil || len(*list) == 0 {
		return knownvalue.Null()
	}
	checks := make([]knownvalue.Check, 0)
	for _, n := range *list {
		checks = append(checks, knownvalue.StringExact(n))
	}
	return knownvalue.ListExact(checks)
}
