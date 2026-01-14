package parser

import (
	"net/url"
	"strings"
)

// RequestData represents the parsed HTTP request data
type RequestData struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    string
}

// GatewayType represents the type of gateway being used
type GatewayType string

const (
	ExternalGateway GatewayType = "External"
	InternalGateway GatewayType = "Internal"
)

// DetectGateway determines which gateway is being used based on the URL
func DetectGateway(urlStr string) GatewayType {
	// Clean up the URL string
	urlStr = strings.Trim(urlStr, "'\"")

	// Parse the URL to handle special characters
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}

	host := strings.ToLower(parsedURL.Host)
	switch {
	case strings.HasPrefix(host, "api.storicarddev.com"),
		strings.HasPrefix(host, "api-qa.storicard-qa.com"):
		return ExternalGateway
	case strings.HasPrefix(host, "internal-gateway.storicarddev.com"),
		strings.HasPrefix(host, "internal-gateway.storicard-qa.com"):
		return InternalGateway
	default:
		return ""
	}
}
