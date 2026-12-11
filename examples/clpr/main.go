// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: clpr ledger-configuration|endpoint-manifest|create-channel|create-connector|delete-connector|delete-channel")
	}
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(action string) error {
	client := openClient()
	defer client.Close()

	switch action {
	case "ledger-configuration":
		info := must(hiero.NewClprGetLedgerConfigurationQuery().Execute(client))
		fmt.Printf("chain ID %s, service address %x, configuration proof %x\n",
			info.ChainID, info.ServiceAddress, info.ConfigurationStateProof)
	case "endpoint-manifest":
		recovery := os.Getenv("CLPR_MANIFEST_RECOVERY") == "true"
		info := must(hiero.NewClprGetEndpointManifestQuery().SetForManifestRecovery(recovery).Execute(client))
		fmt.Printf("manifest version %d, endpoints %d, manifest proof %x\n",
			info.Version, len(info.Endpoints), info.ManifestStateProof)
	case "create-channel":
		execute(client, hiero.NewClprCreateChannelTransaction().
			SetChannelID(bytesEnv("CLPR_CHANNEL_ID")).
			SetSalt(bytesEnv("CLPR_CHANNEL_SALT")).
			SetVerifierContract(must(hiero.ContractIDFromString(requiredEnv("CLPR_VERIFIER_CONTRACT")))).
			SetPeerVerifier(bytesEnv("CLPR_PEER_VERIFIER")).
			SetConfigProofBytes(must(os.ReadFile(requiredEnv("CLPR_CONFIG_PROOF_FILE")))).
			SetEndpointManifestProofBytes(must(os.ReadFile(requiredEnv("CLPR_MANIFEST_PROOF_FILE")))))
	case "create-connector":
		identity := must(hiero.PrivateKeyFromString(requiredEnv("CLPR_IDENTITY_KEY")))
		salt := bytesEnv("CLPR_CONNECTOR_SALT")
		connectorID := must(hiero.ComputeClprConnectorID(identity.PublicKey(), salt))
		tx := hiero.NewClprCreateConnectorTransaction().
			SetChannelID(bytesEnv("CLPR_CHANNEL_ID")).
			SetConnectorID(connectorID).
			SetIdentityKey(identity.PublicKey()).
			SetSalt(salt).
			SetConnectorContract(must(hiero.ContractIDFromString(requiredEnv("CLPR_CONNECTOR_CONTRACT")))).
			SetAdminKey(must(hiero.KeyFromBytes(bytesEnv("CLPR_CONNECTOR_ADMIN_KEY_PROTO")))).
			SetLockedStake(hiero.HbarFromTinybar(must(strconv.ParseInt(requiredEnv("CLPR_LOCKED_STAKE_TINYBARS"), 10, 64))))
		execute(client, tx, identity)
		fmt.Printf("connector ID %x\n", connectorID)
	case "delete-connector":
		admin := must(hiero.PrivateKeyFromString(requiredEnv("CLPR_CONNECTOR_ADMIN_SIGNER")))
		recipient := must(hiero.PrivateKeyFromString(requiredEnv("CLPR_STAKE_RECIPIENT_KEY")))
		execute(client, hiero.NewClprDeleteConnectorTransaction().
			SetChannelID(bytesEnv("CLPR_CHANNEL_ID")).
			SetConnectorID(bytesEnv("CLPR_CONNECTOR_ID")).
			SetStakeRecipient(must(hiero.AccountIDFromString(requiredEnv("CLPR_STAKE_RECIPIENT")))), admin, recipient)
	case "delete-channel":
		// Configure the operator as an authorized CLPR admin for this ledger.
		execute(client, hiero.NewClprDeleteChannelTransaction().SetChannelID(bytesEnv("CLPR_CHANNEL_ID")))
	default:
		return errors.New("unknown CLPR action")
	}
	return nil
}

func openClient() *hiero.Client {
	if path := os.Getenv("CONFIG_FILE"); path != "" {
		return must(hiero.ClientFromConfigFile(path))
	}
	client := must(hiero.ClientForName(requiredEnv("HEDERA_NETWORK")))
	account := must(hiero.AccountIDFromString(requiredEnv("OPERATOR_ID")))
	key := must(hiero.PrivateKeyFromString(requiredEnv("OPERATOR_KEY")))
	return client.SetOperator(account, key)
}

func execute(client *hiero.Client, tx hiero.TransactionInterface, signers ...hiero.PrivateKey) {
	must(hiero.TransactionFreezeWith(tx, client))
	for _, signer := range signers {
		must(hiero.TransactionSign(tx, signer))
	}
	submitted := must(hiero.TransactionExecute(tx, client))
	receipt := must(submitted.GetReceipt(client))
	fmt.Printf("transaction %s, status %s\n", submitted.TransactionID, receipt.Status)
}

func bytesEnv(name string) []byte {
	return must(hex.DecodeString(requiredEnv(name)))
}

func requiredEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("set %s", name)
	}
	return value
}

func must[T any](value T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return value
}
