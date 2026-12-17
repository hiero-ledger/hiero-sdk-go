# CLPR v0.2 lifecycle

These commands use the one-step Channel and Connector transactions from
[Consensus Node v0.81.0-alpha.1](https://github.com/hiero-ledger/hiero-consensus-node/tree/v0.81.0-alpha.1).
Use a test network with matching proofs and contracts. Before creating a
Channel, arrange for a CLPR admin to drain it after the test. Creating a
Connector locks stake. The message and lifecycle transactions spend fees.

Run from the SDK root. Set `CONFIG_FILE` for a custom network or set
`HEDERA_NETWORK`, `OPERATOR_ID`, and `OPERATOR_KEY`. The two HAPI queries
use the SDK's standard query cost and payment handling.

| Command | Additional environment |
| --- | --- |
| `go run ./examples/clpr ledger-configuration` | None |
| `go run ./examples/clpr endpoint-manifest` | Optional `CLPR_MANIFEST_RECOVERY=true` |
| `go run ./examples/clpr create-channel` | `CLPR_CHANNEL_ID`, `CLPR_CHANNEL_SALT`, `CLPR_VERIFIER_CONTRACT`, `CLPR_PEER_VERIFIER`, `CLPR_CONFIG_PROOF_FILE`, `CLPR_MANIFEST_PROOF_FILE` |
| `go run ./examples/clpr create-connector` | `CLPR_CHANNEL_ID`, `CLPR_CONNECTOR_SALT`, `CLPR_IDENTITY_KEY`, `CLPR_CONNECTOR_CONTRACT`, `CLPR_CONNECTOR_ADMIN_KEY_PROTO`, `CLPR_LOCKED_STAKE_TINYBARS` |
| `go run ./examples/clpr queue` | `CLPR_CHANNEL_ID`, `CLPR_CONNECTOR_CONTRACT`, `CLPR_GAS` |
| `go run ./examples/clpr send-message` | Same as queue plus `CLPR_CONNECTOR_ID`, `CLPR_TARGET_APPLICATION`, `CLPR_MESSAGE_DATA` |
| `go run ./examples/clpr delete-connector` | `CLPR_CHANNEL_ID`, `CLPR_CONNECTOR_ID`, `CLPR_CONNECTOR_ADMIN_SIGNER`, `CLPR_STAKE_RECIPIENT`, `CLPR_STAKE_RECIPIENT_KEY` |
| `go run ./examples/clpr delete-channel` | `CLPR_CHANNEL_ID` and an operator authorized as a CLPR admin on the target ledger |

Channel and Connector IDs, salts, peer verifier bytes and protobuf Key bytes are hex without
`0x`. Proof files contain raw binary bytes. An empty proof query result
can mean the signed snapshot is still pending. Use
`ComputeClprChannelID` with the two ledgers' agreed endpoint fields and salt.
Keep the Channel and Connector for the application's message round trip
before running the delete commands.

The example signs Connector creation with the identity key and the payer
using ordinary transaction signatures. Use the network's
`clpr.minLockedStake` in tinybars. Connector deletion requires the admin
and stake recipient signatures. Channel deletion starts draining.

For `queue` and `send-message`, use a registered
[ClprSystemContract wrapper](https://github.com/hiero-ledger/hiero-consensus-node/blob/15191a84221a910a3add0aa07e735123347980f7/hedera-node/test-clients/src/main/resources/contract/contracts/ClprSystemContract/ClprSystemContract.sol)
and a positive gas limit. The `queue` query reads the received and acknowledged
counters via `getChannelQueueState`. The `send-message` transaction calls
`sendMessage` with the peer application address and payload in hex without
`0x`. Both calls attach zero value. Verify the peer application receipt and
acknowledgement separately from the enqueue receipt.

Manifest recovery uses the recovery proof and a bundle submission with
`SetExpectedCachedManifestVersion` set to the currently cached version.
