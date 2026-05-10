# Copyright (c) HashiCorp, Inc.

terraform {
  required_providers {
    couchdb = {
      source = "registry.terraform.io/jonasgrunert/couchdb"
    }
  }
}

provider "couchdb" {
  host     = "http://localhost:5984/"
  username = "admin"
  password = "password"
}

resource "couchdb_database" "example" {
  name = "example"
}

resource "couchdb_document" "user" {
  database = couchdb_database.example.name
  id       = "test"
  doc      = jsonencode({ "hello" = "world", "arg" = 1, "More" = [] })
}

resource "couchdb_database_security" "security" {
  database = couchdb_database.example.name
  admins = {
    names = ["test"]
  }
  members = {
    names = ["another"]
  }
}
