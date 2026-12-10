# CLPR v0.2 lifecycle

The protobuf schema is pinned to Consensus Node
[`bbd86c90cf4a5bbd209ac89b6caac0b3f06789d0`](https://github.com/hiero-ledger/hiero-consensus-node/commit/bbd86c90cf4a5bbd209ac89b6caac0b3f06789d0).
The JS reference ran on the separate isolated Consensus Node
`v0.80.0-rc.4` build `655b687e0f167c8f55ceb617524fb18fec9a727c`.
Select the deployment and its matching proof and contract fixtures before running the lifecycle.

Run from the SDK root. Set `CONFIG_FILE` for a custom network or set
`HEDERA_NETWORK`, `OPERATOR_ID`, and `OPERATOR_KEY`. The two HAPI queries
use the SDK's standard query cost and payment handling. The Mirror queries
only require a client with a Mirror endpoint.

| Command | Additional environment |
| --- | --- |
| `go run ./examples/clpr ledger-configuration` | None |
| `go run ./examples/clpr endpoint-manifest` | Optional `CLPR_MANIFEST_RECOVERY=true` |
| `go run ./examples/clpr create-channel` | `CLPR_CHANNEL_ID`, `CLPR_CHANNEL_SALT`, `CLPR_VERIFIER_CONTRACT`, `CLPR_PEER_VERIFIER`, `CLPR_CONFIG_PROOF_FILE`, `CLPR_MANIFEST_PROOF_FILE` |
| `go run ./examples/clpr create-connector` | `CLPR_CHANNEL_ID`, `CLPR_CONNECTOR_SALT`, `CLPR_IDENTITY_KEY`, `CLPR_CONNECTOR_CONTRACT`, `CLPR_CONNECTOR_ADMIN_KEY_PROTO`, `CLPR_LOCKED_STAKE_TINYBARS` |
| `go run ./examples/clpr delete-connector` | `CLPR_CHANNEL_ID`, `CLPR_CONNECTOR_ID`, `CLPR_CONNECTOR_ADMIN_SIGNER`, `CLPR_STAKE_RECIPIENT`, `CLPR_STAKE_RECIPIENT_KEY` |
| `go run ./examples/clpr delete-channel` | `CLPR_CHANNEL_ID` and an operator authorized as a CLPR admin on the target ledger |

IDs, salts, verifier addresses, and protobuf Key bytes are hex without
`0x`. Proof files contain raw binary bytes. An empty proof query result
can mean the signed snapshot is still pending. Use
`ComputeClprChannelID` with the two ledgers' agreed endpoint fields and salt.
Keep the Channel and Connector for the application's message round trip
before running the delete commands.

The example signs Connector creation with the identity key and the payer
using ordinary transaction signatures. Use the network's
`clpr.minLockedStake` in tinybars. Connector deletion requires the admin
and stake recipient signatures. Channel deletion starts draining. Use the
deployed application's ABI for `sendMessage` and `getChannelQueueState`.
The v0.2 example workflow attaches zero value to these calls.
Manifest recovery uses the recovery proof and a bundle submission with
`SetExpectedCachedManifestVersion` set to the currently cached version.

To read existing records, use `NewMirrorNodeClprChannelQuery().SetChannelID(id)`
or `NewMirrorNodeClprConnectorQuery().SetChannelID(id).SetConnectorID(connectorID)`
and call `Execute(client)`. The Connector lookup returns active rows. If a Mirror server rejects the draft
filter syntax with HTTP 400, the SDK retries once by bare ID and checks the
Connector's deletion flag. An empty successful collection yields a CLPR
not-found status while the record is absent or awaiting ingestion. An HTTP
404 indicates an HTTP error.
