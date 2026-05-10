# Copyright (c) HashiCorp, Inc.

resource "couchdb_document" "example" {
  database = "example"
  id       = "test"
  doc      = jsonencode({ "hello" = "world", "arg" = 1, "More" = [] })
}
