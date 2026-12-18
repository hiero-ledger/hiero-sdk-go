package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

// mirrorRestAPIPrefix is the path prefix of every mirror node REST URL the SDK builds.
const mirrorRestAPIPrefix = "/api/v1"

// parseMirrorNodeRestURL validates the setup parameter mirrorNodeRestUrl and returns it without
// trailing slashes. Setup calls it before it creates a client, so a rejected value leaves nothing open.
func parseMirrorNodeRestURL(value string) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return "", response.InvalidParams.WithData(fmt.Sprintf("mirrorNodeRestUrl must be an absolute URL, got %q", value))
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", response.InvalidParams.WithData(fmt.Sprintf("mirrorNodeRestUrl must use http or https, got %q", value))
	}
	if parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", response.InvalidParams.WithData(fmt.Sprintf("mirrorNodeRestUrl must not carry a query or fragment, got %q", value))
	}

	return strings.TrimRight(parsed.String(), "/"), nil
}

// mirrorNodeRestURLTransport sends every request to baseURL instead of the base URL the SDK
// resolved, and changes nothing else.
//
// The SDK resolves its own base URL (a fixed port per endpoint family on a local network), so an
// injected transport is the only public way to reach an arbitrary URL. This one delegates to the
// SDK's DefaultHttpTransport, the transport a Client builds by default. Retry, Retry-After,
// deadlines and pagination stay in the SDK above it; redirects, body limits and default headers
// stay in DefaultHttpTransport below it.
type mirrorNodeRestURLTransport struct {
	baseURL string
	inner   hiero.HttpTransport
}

func (t *mirrorNodeRestURLTransport) RoundTrip(req hiero.HttpRequest, cancellation hiero.Cancellation) (hiero.HttpResponse, error) {
	rebased, err := hiero.NewHttpRequest(req.GetMethod(), t.rebase(req.GetURL()))
	if err != nil {
		return hiero.HttpResponse{}, err
	}
	rebased = rebased.WithBody(req.GetContentType(), req.GetBody()).WithDeadline(req.GetDeadline())
	for name, value := range req.GetHeaders() {
		rebased = rebased.WithHeader(name, value)
	}

	return t.inner.RoundTrip(rebased, cancellation)
}

func (t *mirrorNodeRestURLTransport) Close(closeTimeout time.Duration) {
	t.inner.Close(closeTimeout)
}

// rebase keeps the path after /api/v1 and the query of requestURL, and swaps the rest for baseURL.
func (t *mirrorNodeRestURLTransport) rebase(requestURL string) string {
	parsed, err := url.Parse(requestURL)
	if err != nil {
		// The SDK only builds valid URLs; let NewHttpRequest report anything else.
		return requestURL
	}

	path := parsed.EscapedPath()
	if at := strings.Index(path, mirrorRestAPIPrefix); at >= 0 {
		path = path[at+len(mirrorRestAPIPrefix):]
	}
	if parsed.RawQuery != "" {
		path += "?" + parsed.RawQuery
	}

	return t.baseURL + path
}

// applyMirrorNodeRestURL routes every mirror REST call client makes to baseURL, a value returned by
// parseMirrorNodeRestURL.
func applyMirrorNodeRestURL(client *hiero.Client, baseURL string) {
	config := client.GetMirrorNodeHttpConfig()
	client.SetMirrorNodeHttpConfig(config.WithTransport(&mirrorNodeRestURLTransport{
		baseURL: baseURL,
		inner:   hiero.NewDefaultHttpTransport(config.GetTransportConfiguration()),
	}))
}

// closeMirrorNodeRestURL closes the transport applyMirrorNodeRestURL injected into client, if any.
// Client.Close never closes an injected transport.
func closeMirrorNodeRestURL(client *hiero.Client) {
	if client == nil {
		return
	}
	if transport, ok := client.GetMirrorNodeHttpConfig().GetTransport().(*mirrorNodeRestURLTransport); ok {
		transport.Close(0)
	}
}
