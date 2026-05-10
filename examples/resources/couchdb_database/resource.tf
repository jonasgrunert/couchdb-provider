# Copyright (c) HashiCorp, Inc.


resource "couchdb_database" "example" {
  name        = "example"
  partitiones = false # defaults to false
  shards      = 3     # if not set defaults to remote default
  replicas    = 2     # if not set defaults to remote default
}
