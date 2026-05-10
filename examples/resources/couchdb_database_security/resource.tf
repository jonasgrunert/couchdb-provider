# Copyright (c) HashiCorp, Inc.


resource "couchdb_database_security" "security" {
  database = "example" # database name
  admins = {
    names = ["test"]
  }
  members = {
    roles = ["another"]
  }
}
