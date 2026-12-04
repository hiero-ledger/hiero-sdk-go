package param

// SPDX-License-Identifier: Apache-2.0

type SetupParams struct {
	BaseParams
	OperatorAccountId  string  `json:"operatorAccountId"`
	OperatorPrivateKey string  `json:"operatorPrivateKey"`
	NodeIp             *string `json:"nodeIp"`
	NodeAccountId      *string `json:"nodeAccountId"`
	MirrorNetworkIp    *string `json:"mirrorNetworkIp"`
	// MirrorNodeRestUrl is an absolute mirror node REST base URL. When set, every mirror REST call
	// goes to it as given, with no port mapping and no scheme guessing.
	MirrorNodeRestUrl *string `json:"mirrorNodeRestUrl"`
}

type PingParams struct {
	BaseParams
	NodeAccountId *string `json:"nodeAccountId"`
}
