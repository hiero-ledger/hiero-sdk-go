//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protobuf "google.golang.org/protobuf/proto"
)

func TestUnitAccountIDChecksumFromString(t *testing.T) {
	t.Parallel()

	id, err := AccountIDFromString("0.0.123-rmkyk")
	require.NoError(t, err)
	client, err := _NewMockClient()
	client.SetLedgerID(*NewLedgerIDTestnet())
	require.NoError(t, err)
	id.ToStringWithChecksum(client)
	id.GetChecksum()
	sol := id.ToSolidityAddress()
	AccountIDFromSolidityAddress(sol)
	err = id.Validate(client)
	require.Error(t, err)
	evmID, err := AccountIDFromEvmAddress(0, 0, "0x742d35Cc6634C0532925a3b844Bc454e4438f44e")
	require.NoError(t, err)
	pb := evmID._ToProtobuf()
	_AccountIDFromProtobuf(pb)

	idByte := id.ToBytes()
	AccountIDFromBytes(idByte)

	key, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)

	alias := key.ToAccountID(0, 0)
	pb = alias._ToProtobuf()
	_AccountIDFromProtobuf(pb)

	require.NoError(t, err)
	assert.Equal(t, id.Account, uint64(123))
}

func TestUnitAccountIDChecksumToString(t *testing.T) {
	t.Parallel()

	id := AccountID{
		Shard:   50,
		Realm:   150,
		Account: 520,
	}
	assert.Equal(t, "50.150.520", id.String())
}

func TestUnitAccountIDFromStringAlias(t *testing.T) {
	t.Parallel()

	key, err := GeneratePrivateKey()
	require.NoError(t, err)
	id, err := AccountIDFromString("0.0." + key.PublicKey().String())
	require.NoError(t, err)
	id2 := key.ToAccountID(0, 0)

	assert.Equal(t, id.String(), id2.String())
}

func TestUnitChecksum(t *testing.T) {
	t.Parallel()

	id, err := LedgerIDFromString("01")
	require.NoError(t, err)
	ad1, err := _ChecksumParseAddress(id, "0.0.3")
	require.NoError(t, err)
	id, err = LedgerIDFromString("10")
	require.NoError(t, err)
	ad2, err := _ChecksumParseAddress(id, "0.0.3")
	require.NoError(t, err)

	require.NotEqual(t, ad1.correctChecksum, ad2.correctChecksum)
}

func TestUnitAccountIDEvm(t *testing.T) {
	t.Parallel()

	id, err := AccountIDFromString("0.0.0011223344556677889900112233445566778899")
	require.NoError(t, err)

	require.Equal(t, id.String(), "0.0.0011223344556677889900112233445566778899")
}

func TestUnitAccountIDPopulateFailForWrongMirrorHost(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())
	privateKey, err := PrivateKeyGenerateEcdsa()
	require.NoError(t, err)
	publicKey := privateKey.PublicKey()
	evmAddress := publicKey.ToEvmAddress()
	evmAddressAccountID, err := AccountIDFromEvmPublicAddress(evmAddress)
	require.NoError(t, err)
	err = evmAddressAccountID.PopulateAccount(client)
	require.Error(t, err)
}

func TestUnitAccountIDPopulateFailWithNoMirror(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.mirrorNetwork = nil
	client.SetLedgerID(*NewLedgerIDTestnet())
	privateKey, err := PrivateKeyGenerateEcdsa()
	require.NoError(t, err)
	publicKey := privateKey.PublicKey()
	evmAddress := publicKey.ToEvmAddress()
	evmAddressAccountID, err := AccountIDFromEvmPublicAddress(evmAddress)
	require.NoError(t, err)
	err = evmAddressAccountID.PopulateAccount(client)
	require.Error(t, err)
}

func TestUnitAccountIDPopulateEvmFailForWrongMirrorHost(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())
	id, err := AccountIDFromString("0.0.3")
	require.NoError(t, err)
	err = id.PopulateEvmAddress(client)
	require.Error(t, err)
}

func TestUnitAccountIDPopulateEvmFailWithNoMirror(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.mirrorNetwork = nil
	client.SetLedgerID(*NewLedgerIDTestnet())
	id, err := AccountIDFromString("0.0.3")
	require.NoError(t, err)
	err = id.PopulateEvmAddress(client)
	require.Error(t, err)
}

func TestUnitAccountIDPopulateEvmFailWithNoMirrorNetwork(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.mirrorNetwork = nil
	client.SetLedgerID(*NewLedgerIDTestnet())
	id, err := AccountIDFromString("0.0.3")
	require.NoError(t, err)
	err = id.PopulateEvmAddress(client)
	require.Error(t, err)
}

func TestUnitAccountIDChecksumError(t *testing.T) {
	t.Parallel()

	id, err := AccountIDFromString("0.0.123-rmkyk")
	require.NoError(t, err)
	client, err := _NewMockClient()
	require.NoError(t, err)
	_, err = id.ToStringWithChecksum(client)
	require.Error(t, err)
}

func TestUnitAccountIDFromEvmAddressIncorrectSize(t *testing.T) {
	t.Parallel()

	// Test with an EVM address that's too short
	_, err := AccountIDFromEvmAddress(0, 0, "abc123")
	require.Error(t, err)
	require.ErrorIs(t, err, errEvmAddressIsNotCorrectSize)

	// Test with an EVM address that's too long
	_, err = AccountIDFromEvmAddress(0, 0, "0123456789abcdef0123456789abcdef0123456789abcdef")
	require.Error(t, err)
	require.ErrorIs(t, err, errEvmAddressIsNotCorrectSize)

	// Test with a 0x prefix that gets removed but then is too short
	_, err = AccountIDFromEvmAddress(0, 0, "0xabc123")
	require.Error(t, err)
	require.ErrorIs(t, err, errEvmAddressIsNotCorrectSize)

	// Verify a correct length works
	correctAddress := "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"
	id, err := AccountIDFromEvmAddress(0, 0, correctAddress)
	require.NoError(t, err)
	require.NotNil(t, id.AliasEvmAddress)

	require.Equal(t, strings.ToLower(evmAddress), hex.EncodeToString(*id.AliasEvmAddress))
}

func TestUnitAccountIDFromEvmAddress(t *testing.T) {
	t.Parallel()

	// Test with a normal EVM address
	evmAddress := evmAddress
	bytes, err := hex.DecodeString(evmAddress)
	require.NoError(t, err)
	id, err := AccountIDFromEvmAddress(0, 0, evmAddress)
	require.NoError(t, err)
	require.Equal(t, uint64(0), id.Shard)
	require.Equal(t, uint64(0), id.Realm)
	require.Equal(t, uint64(0), id.Account)
	require.Equal(t, bytes, *id.AliasEvmAddress)

	// Test with a different shard and realm
	id, err = AccountIDFromEvmAddress(1, 1, evmAddress)
	require.NoError(t, err)
	require.Equal(t, uint64(1), id.Shard)
	require.Equal(t, uint64(1), id.Realm)
	require.Equal(t, uint64(0), id.Account)
	require.Equal(t, bytes, *id.AliasEvmAddress)

	// Test with a long zero address
	evmAddress = longZeroAddress
	bytes, err = hex.DecodeString(evmAddress)
	require.NoError(t, err)
	id, err = AccountIDFromEvmAddress(0, 0, evmAddress)
	require.NoError(t, err)
	require.Equal(t, uint64(0), id.Shard)
	require.Equal(t, uint64(0), id.Realm)
	require.Equal(t, uint64(0), id.Account)
	require.Equal(t, bytes, *id.AliasEvmAddress)

	// Test with a different shard and realm
	id, err = AccountIDFromEvmAddress(1, 1, evmAddress)
	require.NoError(t, err)
	require.Equal(t, uint64(1), id.Shard)
	require.Equal(t, uint64(1), id.Realm)
	require.Equal(t, uint64(0), id.Account)
	require.Equal(t, bytes, *id.AliasEvmAddress)
}

func TestUnitAccountIDToEvmAddress(t *testing.T) {
	t.Parallel()

	// Test with a normal account ID
	id := AccountID{Shard: 0, Realm: 0, Account: 123}
	require.Equal(t, longZeroAddress, id.ToEvmAddress())

	// Test with a different shard and realm
	id = AccountID{Shard: 1, Realm: 1, Account: 123}
	require.Equal(t, longZeroAddress, id.ToEvmAddress())

	// Test with a long zero address
	bytes, err := hex.DecodeString(longZeroAddress)
	id = AccountID{Shard: 1, Realm: 1, AliasEvmAddress: &bytes}
	require.NoError(t, err)
	require.Equal(t, longZeroAddress, id.ToEvmAddress())

	// Test with a normal EVM address
	emvAddress := evmAddress
	bytes, err = hex.DecodeString(emvAddress)
	id = AccountID{Shard: 0, Realm: 0, AliasEvmAddress: &bytes}
	expected := strings.ToLower(evmAddress)
	require.NoError(t, err)
	require.Equal(t, expected, id.ToEvmAddress())

	// Test with different shard and realm
	id = AccountID{Shard: 1, Realm: 1, AliasEvmAddress: &bytes}
	require.Equal(t, expected, id.ToEvmAddress())
}

func TestUnitAccountIDPopulateWithDifferentPorts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		domain         string
		expectedScheme string
		description    string
	}{
		{
			name:           "port 80 uses HTTP",
			domain:         "mirror80.example.com:80",
			expectedScheme: "http",
			description:    "Port 80 should use HTTP scheme",
		},
		{
			name:           "port 443 uses HTTPS",
			domain:         "mirror443.example.com:443",
			expectedScheme: "https",
			description:    "Port 443 should use HTTPS scheme",
		},
		{
			name:           "port 8443 uses HTTPS",
			domain:         "mirror8443.example.com:8443",
			expectedScheme: "https",
			description:    "Other ports should use HTTPS scheme for security",
		},
		{
			name:           "port 9999 uses HTTPS",
			domain:         "mirror9999.example.com:9999",
			expectedScheme: "https",
			description:    "Any non-standard port should use HTTPS scheme",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Run("PopulateAccount", func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					assert.Contains(t, r.URL.Path, "accounts")

					response := map[string]interface{}{
						"account": "0.0.12345",
					}
					w.Header().Set("Content-Type", "application/json")
					err := json.NewEncoder(w).Encode(response)
					require.NoError(t, err)
				}))
				defer server.Close()

				// Setup client with the test domain as the mirror network
				client, err := _NewMockClient()
				require.NoError(t, err)
				client.SetLedgerID(*NewLedgerIDTestnet())
				client.SetMirrorNetwork([]string{test.domain})
				attachMockMirrorTransport(t, client, test.domain, server.URL)

				// Create an account ID with EVM address
				evmAddressBytes, err := hex.DecodeString(evmAddress)
				require.NoError(t, err)
				accountID := AccountID{
					Shard:           0,
					Realm:           0,
					Account:         0,
					AliasEvmAddress: &evmAddressBytes,
				}

				// Test PopulateAccount
				err = accountID.PopulateAccount(client)
				require.NoError(t, err, "PopulateAccount should succeed for %s", test.description)
				assert.Equal(t, uint64(12345), accountID.Account)
			})

			// Test PopulateEvmAddress
			t.Run("PopulateEvmAddress", func(t *testing.T) {
				// Create a mock server that responds with EVM address data
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					// Verify the request path
					assert.Contains(t, r.URL.Path, "accounts/0.0.789")

					response := map[string]interface{}{
						"evm_address": "0x" + evmAddress,
					}
					w.Header().Set("Content-Type", "application/json")
					err := json.NewEncoder(w).Encode(response)
					require.NoError(t, err)
				}))
				defer server.Close()

				// Setup client with the test domain as the mirror network
				client, err := _NewMockClient()
				require.NoError(t, err)
				client.SetLedgerID(*NewLedgerIDTestnet())
				client.SetMirrorNetwork([]string{test.domain})
				attachMockMirrorTransport(t, client, test.domain, server.URL)

				// Create an account ID with account number
				accountID := AccountID{
					Shard:   0,
					Realm:   0,
					Account: 789,
				}

				// Test PopulateEvmAddress
				err = accountID.PopulateEvmAddress(client)
				require.NoError(t, err, "PopulateEvmAddress should succeed for %s", test.description)
				require.NotNil(t, accountID.AliasEvmAddress)

				expectedBytes, err := hex.DecodeString(evmAddress)
				require.NoError(t, err)
				assert.Equal(t, expectedBytes, *accountID.AliasEvmAddress)
			})
		})
	}
}

// Covers the three shapes /accounts/{idOrAliasOrEvmAddress} accepts.
func TestUnitAccountIDMirrorNodePathID(t *testing.T) {
	t.Parallel()

	// Plain account number.
	assert.Equal(t, "0.0.1234", AccountID{Account: 1234}._MirrorNodePathID())

	// EVM-address alias: bare hex, no shard.realm prefix.
	evm := []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99,
		0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x01, 0x23, 0x45, 0x67}
	assert.Equal(t, "00112233445566778899aabbccddeeff01234567",
		AccountID{AliasEvmAddress: &evm}._MirrorNodePathID())

	// Public-key alias: base32 (no padding) of the serialized key, no shard.realm prefix.
	key, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)
	aliasID := *key.PublicKey().ToAccountID(0, 0)

	path := aliasID._MirrorNodePathID()
	assert.NotContains(t, path, "0.0.", "public-key alias must not carry a shard.realm prefix")

	aliasBytes, err := protobuf.Marshal(aliasID.AliasKey._ToProtoKey())
	require.NoError(t, err)
	expected := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(aliasBytes)
	assert.Equal(t, expected, path)

	// The encoding must decode back to the original alias bytes.
	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(path)
	require.NoError(t, err)
	assert.Equal(t, aliasBytes, decoded)
}

func TestUnitAccountIDMirrorNodePathIDWithoutNumOrAlias(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0.0.0", AccountID{}._MirrorNodePathID())
	assert.Equal(t, "1.2.0", AccountID{Shard: 1, Realm: 2}._MirrorNodePathID())
}

func TestUnitEntityIDFromStringRejectsEmptyChecksum(t *testing.T) {
	t.Parallel()

	// A trailing "-" (e.g. "0.0.123-") must be rejected, not parsed as an empty checksum.
	for _, s := range []string{"0.0.123-", "0.0.0-", "1.2.3-"} {
		_, err := AccountIDFromString(s)
		require.Errorf(t, err, "AccountIDFromString(%q) should be rejected", s)

		_, err = ContractIDFromString(s)
		require.Errorf(t, err, "ContractIDFromString(%q) should be rejected", s)

		_, err = TokenIDFromString(s)
		require.Errorf(t, err, "TokenIDFromString(%q) should be rejected", s)
	}

	// A well-formed checksummed ID still parses and preserves the checksum.
	id, err := AccountIDFromString("0.0.123-esxsf")
	require.NoError(t, err)
	require.NotNil(t, id.GetChecksum())
	require.Equal(t, "esxsf", *id.GetChecksum())
}

func TestUnitAccountIDFromStringAliasWithEmptyECDSAKey(t *testing.T) {
	t.Parallel()

	// A DER-encoded secp256k1 public key with an empty key, padded to 56 bytes
	der := "3015301006072a8648ce3d020106052b8104000a030100" + strings.Repeat("00", 56-23)

	_, err := AccountIDFromString("0.0." + der)
	require.Error(t, err)
}

func TestUnitAccountIDEqualsWithAliasEvmAddress(t *testing.T) {
	t.Parallel()

	first, err := AccountIDFromEvmAddress(0, 0, "0011223344556677889900112233445566778899")
	require.NoError(t, err)
	second, err := AccountIDFromEvmAddress(0, 0, "1111223344556677889900112233445566778899")
	require.NoError(t, err)

	// Two different EVM-address aliases are two different accounts.
	assert.False(t, first.Equals(second))
	assert.False(t, second.Equals(first))

	// The same address held in a different slice is still the same account.
	sameBytes := append([]byte(nil), *first.AliasEvmAddress...)
	same := AccountID{AliasEvmAddress: &sameBytes}
	assert.True(t, first.Equals(same))
	assert.True(t, same.Equals(first))

	// Shard and realm still take part in the comparison.
	otherRealm, err := AccountIDFromEvmAddress(0, 1, "0011223344556677889900112233445566778899")
	require.NoError(t, err)
	assert.False(t, first.Equals(otherRealm))
}

func TestUnitAccountIDEqualsAliasAgainstOtherForms(t *testing.T) {
	t.Parallel()

	ed25519Key, err := GeneratePrivateKey()
	require.NoError(t, err)
	otherEd25519Key, err := GeneratePrivateKey()
	require.NoError(t, err)
	ecdsaKey, err := PrivateKeyGenerateEcdsa()
	require.NoError(t, err)

	evmAlias, err := AccountIDFromEvmAddress(0, 0, "0011223344556677889900112233445566778899")
	require.NoError(t, err)
	keyAlias := *ed25519Key.ToAccountID(0, 0)
	otherKeyAlias := *otherEd25519Key.ToAccountID(0, 0)
	ecdsaKeyAlias := *ecdsaKey.ToAccountID(0, 0)
	ecdsaEvmAlias, err := AccountIDFromEvmAddress(0, 0, ecdsaKey.PublicKey().ToEvmAddress())
	require.NoError(t, err)

	zero := AccountID{Shard: 0, Realm: 0, Account: 0}

	// An aliased ID is not the zero account, in either direction.
	for _, aliased := range []AccountID{evmAlias, keyAlias, ecdsaKeyAlias, ecdsaEvmAlias} {
		assert.False(t, aliased.Equals(zero))
		assert.False(t, zero.Equals(aliased))
	}

	// The two alias forms are never interchangeable, even when one is derived from the other.
	assert.False(t, keyAlias.Equals(ecdsaEvmAlias))
	assert.False(t, ecdsaEvmAlias.Equals(keyAlias))
	assert.False(t, ecdsaKeyAlias.Equals(ecdsaEvmAlias))
	assert.False(t, ecdsaEvmAlias.Equals(ecdsaKeyAlias))

	// Different alias keys are different accounts.
	assert.False(t, keyAlias.Equals(otherKeyAlias))
	assert.False(t, keyAlias.Equals(ecdsaKeyAlias))

	// The same alias key held in a different pointer is the same account.
	sameKey := ed25519Key.PublicKey()
	assert.True(t, keyAlias.Equals(AccountID{AliasKey: &sameKey}))
	assert.True(t, AccountID{AliasKey: &sameKey}.Equals(keyAlias))

	// A numeric account carrying an alias is not the plain numeric account.
	numeric := AccountID{Account: 7}
	numericWithEvmAlias := AccountID{Account: 7, AliasEvmAddress: evmAlias.AliasEvmAddress}
	numericWithKeyAlias := AccountID{Account: 7, AliasKey: keyAlias.AliasKey}
	assert.False(t, numeric.Equals(numericWithEvmAlias))
	assert.False(t, numericWithEvmAlias.Equals(numeric))
	assert.False(t, numeric.Equals(numericWithKeyAlias))
	assert.False(t, numericWithKeyAlias.Equals(numeric))
	assert.False(t, numericWithEvmAlias.Equals(numericWithKeyAlias))

	// Two plain numeric accounts compare as before.
	assert.True(t, numeric.Equals(AccountID{Account: 7}))
	assert.False(t, numeric.Equals(AccountID{Account: 8}))
	assert.False(t, numeric.Equals(AccountID{Shard: 1, Realm: 0, Account: 7}))
	assert.False(t, numeric.Equals(AccountID{Shard: 0, Realm: 1, Account: 7}))
	assert.True(t, zero.Equals(AccountID{}))
}
