package response

// SPDX-License-Identifier: Apache-2.0

import hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"

type FeeEstimateResponse struct {
	HighVolumeMultiplier uint64       `json:"highVolumeMultiplier,string"`
	NetworkFee           NetworkFee   `json:"networkFee"`
	NodeFee              FeeComponent `json:"nodeFee"`
	ServiceFee           FeeComponent `json:"serviceFee"`
	Total                uint64       `json:"total,string"`
}

type NetworkFee struct {
	Multiplier uint32 `json:"multiplier"`
	Subtotal   uint64 `json:"subtotal,string"`
}

type FeeComponent struct {
	Base   uint64     `json:"base,string"`
	Extras []FeeExtra `json:"extras"`
}

type FeeExtra struct {
	Name       string `json:"name"`
	Included   uint64 `json:"included"`
	Count      uint64 `json:"count"`
	Charged    uint64 `json:"charged"`
	FeePerUnit uint64 `json:"feePerUnit,string"`
	Subtotal   uint64 `json:"subtotal,string"`
}

func NewFeeEstimateResponse(f hiero.FeeEstimateResponse) *FeeEstimateResponse {
	return &FeeEstimateResponse{
		HighVolumeMultiplier: f.HighVolumeMultiplier,
		NetworkFee:           NetworkFee{Multiplier: f.NetworkFee.Multiplier, Subtotal: f.NetworkFee.Subtotal},
		NodeFee:              feeComponent(f.NodeFee), ServiceFee: feeComponent(f.ServiceFee), Total: f.Total,
	}
}

func feeComponent(f hiero.FeeEstimate) FeeComponent {
	extras := make([]FeeExtra, len(f.Extras))
	for i, e := range f.Extras {
		extras[i] = FeeExtra{Name: e.Name, Included: e.Included, Count: e.Count, Charged: e.Charged, FeePerUnit: e.FeePerUnit, Subtotal: e.Subtotal}
	}
	return FeeComponent{Base: f.Base, Extras: extras}
}
