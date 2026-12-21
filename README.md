![](https://img.shields.io/github/v/tag/hiero-ledger/hiero-sdk-go)
![](https://img.shields.io/github/go-mod/go-version/hiero-ledger/hiero-sdk-go)
[![](https://godoc.org/github.com/hiero-ledger/hiero-sdk-go/v2?status.svg)](http://godoc.org/github.com/hiero-project/hiero-sdk-go/v2)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/hiero-ledger/hiero-sdk-go/badge)](https://scorecard.dev/viewer/?uri=github.com/hiero-ledger/hiero-sdk-go)
[![CII Best Practices](https://bestpractices.coreinfrastructure.org/projects/10697/badge)](https://bestpractices.coreinfrastructure.org/projects/10697)
[![License](https://img.shields.io/badge/license-apache2-blue.svg)](LICENSE)

# Hiero Go SDK

The Go SDK for interacting with a Hiero based network.
Hiero communicates using [gRPC](https://grpc.io);
the Protobufs definitions for the protocol are available in the [hashgraph/hedera-protobuf](https://github.com/hashgraph/hedera-protobufs) repository (the repo will be migrated to Hiero in near future).

## Prerequisites

- **Go** — A supported version of Go is required to build and run the SDK, tests, and examples. See the [go-mod/go-version](https://github.com/hiero-ledger/hiero-sdk-go/blob/main/go.mod) badge or `go.mod` for the minimum version.

## Usage

### Installation

```sh
$ go get github.com/hiero-ledger/hiero-sdk-go/v2@latest
```

### Environment Setup

To run examples or integration tests, you need Hiero network credentials. Copy [.env.sample](.env.sample) to `.env`, fill in your account details from the [Hedera Portal](https://portal.hedera.com/), then run `source .env` to export the variables.

See [TESTING.md](TESTING.md) for detailed instructions on running tests and examples.

### Linting

This repository uses golangci-lint for linting. You can install a pre-commit git hook that runs golangci-lint before each commit by running the following command:

```sh
scripts/install-hooks.sh
```

### CLPR Mirror lookups

Use a client configured with a Mirror Node that serves the CLPR REST endpoints.
These read-only queries require no operator. Pass 32-byte IDs from the same
network.

```go
channel, err := hiero.NewMirrorNodeClprChannelQuery().
    SetChannelID(channelID).Execute(client)
if err != nil {
    return err
}
connector, err := hiero.NewMirrorNodeClprConnectorQuery().
    SetChannelID(channel.ChannelID).SetConnectorID(connectorID).Execute(client)
if err != nil {
    return err
}
fmt.Println(channel.NextMessageID, connector.LockedStake)
```

An empty collection returns `CLPR_CHANNEL_NOT_FOUND` or `CLPR_CONNECTOR_NOT_FOUND`
until the record is available. A deleted Connector also returns
`CLPR_CONNECTOR_NOT_FOUND`. An HTTP 404 remains an HTTP error.

## Protobuf Generation Script

This script regenerates `proto/services` from the `.proto` files in the `services` submodule. It copies the
`-dest` directory and every `-source` directory into a temporary directory, flattens nested imports to file
basenames, and compiles the files listed in `proto/proto.json` with `protoc`. The submodule checkout is not modified.

### Usage

Run the script with the following command:

```sh
go run scripts/generators/proto/generator.go -dest <services_dir> -source <dir1,dir2,...>
```

### Arguments

-   -dest (required): The services proto directory. All `.proto` files below it are included.

-   -source (optional): A comma-separated list of additional directories containing `.proto` files.

### Example

```sh
go run scripts/generators/proto/generator.go -dest services/hapi/hedera-protobuf-java-api/src/main/proto/services -source services/hapi/hedera-protobuf-java-api/src/main/proto/platform/event

```

### Note

-   If proto file definitions are located in the `services` submodule make sure it is initialised.
-   The script fails if two source files share a basename or if `proto/proto.json` lists a file that does not exist.
-   If `protoc` reports `unable to determine Go import path` for a file, add that file to `proto/proto.json`.

## Request Codes and Status Generation Scripts

Scripts to automate generating the appropriate SDK counterpart implementations for statuses and codes. 

### Usage

Run the script with the following command:

```sh
go run scripts/status(or request)/generator.go -index=n
```

### Arguments

-   -index (required): The current index of the SDK statuses or request codes. Generation will be done for the statuses/codes ids `>index`.

### Example

```sh
go run scripts/status/generator.go -index=64

```

### Note

-   Keep in mind that the generated files will be located in the script directory.
-   It is advisable to always use the latest `index` as to not introduce braking changes in the generated files.
-   If further mods are required they should be done manually.

## Contributing

Whether you’re fixing bugs, enhancing features, or improving documentation, your contributions are important — let’s build something great together!

Please read our [contributing guide](https://github.com/hiero-ledger/.github/blob/main/CONTRIBUTING.md) to see how you can get involved.

## Help/Community

- Join our [community discussions](https://discord.lfdecentralizedtrust.org/) on discord.

## About Users and Maintainers

- Users and Maintainers guidelines are located in **[Hiero-Ledger's CONTRIBUTING.md file](https://github.com/hiero-ledger/.github/blob/main/CONTRIBUTING.md#about-users-and-maintainers)** under the "About-Users-and-Maintainers" section.

## Code of Conduct

Hiero uses the Linux Foundation Decentralised Trust [Code of Conduct](https://www.lfdecentralizedtrust.org/code-of-conduct).

## License

[Apache License 2.0](LICENSE)
