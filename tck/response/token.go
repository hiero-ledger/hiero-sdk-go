package response

// SPDX-License-Identifier: Apache-2.0

type TokenResponse struct {
	TokenId string `json:"tokenId"`
	Status  string `json:"status"`
}

type TokenMintResponse struct {
	TokenId        *string   `json:"tokenId,omitempty"`
	NewTotalSupply *string   `json:"newTotalSupply,omitempty"`
	SerialNumbers  *[]string `json:"serialNumbers,omitempty"`
	Status         *string   `json:"status,omitempty"`
}

type TokenBurnResponse struct {
	TokenId        *string `json:"tokenId,omitempty"`
	NewTotalSupply *string `json:"newTotalSupply,omitempty"`
	Status         *string `json:"status,omitempty"`
}

type TokenWipeResponse struct {
	TokenId        *string `json:"tokenId,omitempty"`
	NewTotalSupply *string `json:"newTotalSupply,omitempty"`
	Status         *string `json:"status,omitempty"`
}

type TokenNftInfoResponse struct {
	NftId        string  `json:"nftId"`
	AccountId    string  `json:"accountId"`
	CreationTime string  `json:"creationTime"`
	Metadata     string  `json:"metadata"`
	LedgerId     string  `json:"ledgerId"`
	SpenderId    *string `json:"spenderId,omitempty"`
}

type TokenInfoResponse struct {
	TokenId             string                   `json:"tokenId"`
	Name                string                   `json:"name"`
	Symbol              string                   `json:"symbol"`
	Decimals            uint32                   `json:"decimals"`
	TotalSupply         string                   `json:"totalSupply"`
	TreasuryAccountId   string                   `json:"treasuryAccountId"`
	AdminKey            string                   `json:"adminKey"`
	KycKey              string                   `json:"kycKey"`
	FreezeKey           string                   `json:"freezeKey"`
	PauseKey            string                   `json:"pauseKey"`
	WipeKey             string                   `json:"wipeKey"`
	SupplyKey           string                   `json:"supplyKey"`
	FeeScheduleKey      string                   `json:"feeScheduleKey"`
	MetadataKey         string                   `json:"metadataKey"`
	DefaultFreezeStatus *bool                    `json:"defaultFreezeStatus"`
	DefaultKycStatus    *bool                    `json:"defaultKycStatus"`
	PauseStatus         *bool                    `json:"pauseStatus"`
	IsDeleted           bool                     `json:"isDeleted"`
	AutoRenewAccountId  string                   `json:"autoRenewAccountId"`
	AutoRenewPeriod     string                   `json:"autoRenewPeriod"`
	ExpirationTime      string                   `json:"expirationTime"`
	TokenMemo           string                   `json:"tokenMemo"`
	CustomFees          []TokenCustomFeeResponse `json:"customFees"`
	TokenType           string                   `json:"tokenType"`
	SupplyType          string                   `json:"supplyType"`
	MaxSupply           string                   `json:"maxSupply"`
	Metadata            string                   `json:"metadata"`
	LedgerId            string                   `json:"ledgerId"`
}

type TokenCustomFeeResponse struct {
	FeeCollectorAccountId  *FeeCollectorAccountIdResponse `json:"feeCollectorAccountId"`
	AllCollectorsAreExempt bool                           `json:"allCollectorsAreExempt"`
	FixedFee               *FixedFeeResponse              `json:"fixedFee,omitempty"`
	FractionalFee          *FractionalFeeResponse         `json:"fractionalFee,omitempty"`
	RoyaltyFee             *RoyaltyFeeResponse            `json:"royaltyFee,omitempty"`
}

type FeeCollectorAccountIdResponse struct {
	Shard string `json:"shard"`
	Realm string `json:"realm"`
	Num   string `json:"num"`
}

type FractionalFeeResponse struct {
	Numerator        string `json:"numerator"`
	Denominator      string `json:"denominator"`
	MinimumAmount    string `json:"minimumAmount"`
	MaximumAmount    string `json:"maximumAmount"`
	AssessmentMethod string `json:"assessmentMethod"`
}

type RoyaltyFeeResponse struct {
	Numerator   string            `json:"numerator"`
	Denominator string            `json:"denominator"`
	FallbackFee *FixedFeeResponse `json:"fallbackFee"`
}
