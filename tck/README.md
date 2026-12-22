# Go SDK TCK server

This is a server that implements the [SDK TCK specification](https://github.com/hiero-ledger/hiero-sdk-tck/) for the Go SDK.

# Server start up guide for Go 🛠️

This guide will help you set up, start, and test the TCK server using Docker and Go. Follow the steps below to ensure a smooth setup.

## 🚀 Start the TCK Server

Run the following commands to build and start the server:

```bash
# From the tck directory
go mod tidy
go run cmd/server.go
```

This will start the server on port **8054**. You can change the port by setting the `TCK_PORT` environment variable or by adding a .env file with the same variable.

Once started, your TCK server will be up and running! 🚦

## Continuous integration

Pull requests to `main` and pushes to `main` also run the TCK in the `TCK Compatibility` job of `.github/workflows/build.yml`, after the build and test jobs pass. The job starts this server, starts Solo and runs the suite with the [hiero-sdk-tck](https://github.com/hiero-ledger/hiero-sdk-tck) action. The counts are in the job summary and the report is in the `tck-compatibility` artifact. The TCK is pinned to a release commit in the `uses:` line; to move to a newer TCK, change that commit and read the release notes for new tests.

# Start all TCK tests with Docker 🐳

This section covers setting up and running TCK tests using Docker.

## Prerequisites

Before you begin, ensure you have the following installed:

-   **Go**: Version 1.20 or higher
-   **Docker**: Latest version
-   **Docker Compose**: Latest version
-   **Task**: Latest version

## 🔹 Run a specific test

```bash
task run-specific-test TEST=AccountCreate
```

This will:

-   Verifies prerequisites

-   Starts the TCK server

-   Launches required containers

-   Run only the `AccountCreate` tests

## 🔹 Run all tests

To run all tests:

```bash
task start-all-tests
```

This will:

-   Verifies prerequisites

-   Starts the TCK server

-   Launches required containers

-   Run all tests automatically

Sit back and let Docker do the work! 🚀

### ⚙️ Running Tests Against Hiero Testnet

To run tests against the Hiero Testnet, use the following command:

```bash
task run-specific-test \
  NETWORK=testnet \
  OPERATOR_ACCOUNT_ID=your-account-id \
  OPERATOR_ACCOUNT_PRIVATE_KEY=your-private-key \
  MIRROR_NODE_REST_URL=https://testnet.mirrornode.hedera.com \
  MIRROR_NODE_REST_JAVA_URL=https://testnet.mirrornode.hedera.com \
  # Run specific test
  TEST=AccountCreate
```

### 🎉 All Done!

Your TCK server is now running inside Docker! 🚀 You can now execute tests and validate the system.

Need help? Reach out to the team! 💬👨‍💻

Happy coding! 💻✨

## CLPR contract fixtures

Run the CLPR proof-query and Mirror lookup cases against the checked-out
Go TCK adapter. Point `CLPR_TCK_FIXTURES` to `test/fixtures/clpr` from
[the merged Hiero SDK TCK fixtures](https://github.com/hiero-ledger/hiero-sdk-tck/tree/88245bbf3fa56ad282dbb14cf547ebe66de9033b/test/fixtures/clpr).

```sh
CLPR_TCK_FIXTURES=/absolute/path/to/test/fixtures/clpr go test -race -v ./...
```

These cases use local gRPC and HTTP fixtures. The Go adapter exercises all
four methods through JSON-RPC, including proof bytes, request targets, query
payments, uint64 boundaries, timestamps, and nullable Mirror fields.
