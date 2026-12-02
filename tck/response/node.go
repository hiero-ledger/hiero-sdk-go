package response

// SPDX-License-Identifier: Apache-2.0

type NodeResponse struct {
	NodeId string `json:"nodeId"`
	Status string `json:"status"`
}

type AddressBookQueryResponse struct {
	NodeAddresses []NodeAddress `json:"nodeAddresses"`
}

type NodeAddress struct {
	NodeId           int64             `json:"nodeId"`
	AccountId        *string           `json:"accountId"`
	RsaPublicKey     string            `json:"rsaPublicKey"`
	NodeCertHash     string            `json:"nodeCertHash"`
	ServiceEndpoints []ServiceEndpoint `json:"serviceEndpoints"`
	Description      string            `json:"description"`
}

type ServiceEndpoint struct {
	IpAddressV4 string `json:"ipAddressV4,omitempty"`
	DomainName  string `json:"domainName,omitempty"`
	Port        int32  `json:"port"`
}
