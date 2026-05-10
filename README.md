# Terraform Provider CouchDB (Terraform Plugin Framework)

A very minimal couchdb provider which just about covers my use case. Most of the things should still be able to achieve with abit of terraform configuration-

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.24
- [Docker Engine](https://docs.docker.com/engine/install/) >= 24.0.2

## Building The Provider

1. Clone the repository
1. Enter the repository directory
1. Build the provider using the Go `install` command:

```shell
go install
```

## Adding Dependencies

This provider uses [Go modules](https://github.com/golang/go/wiki/Modules).
Please see the Go documentation for the most up to date information about using Go modules.

To add a new dependency `github.com/author/dependency` to your Terraform provider:

```shell
go get github.com/author/dependency
go mod tidy
```

Then commit the changes to `go.mod` and `go.sum`.

## Using the provider

This provide conects to a running ocuchdb instance and allows you to create and delete databsases, update their security and create, edit and delete documents.

## Developing the Provider

If you wish to work on the provider, you'll first need [Go](http://www.golang.org) installed on your machine (see [Requirements](#requirements) above).

To compile the provider, run `go install`. This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

To generate or update documentation, run `make generate`.

In order to run the full suite of Acceptance tests, run `make testacc`.

For testing pruposes docker is required and an open port on 5984 as the test spins up a CouchDB container on that port.

```shell
make testacc
```
