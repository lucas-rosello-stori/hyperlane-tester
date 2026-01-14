package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/credifranco/d/hyperlane-tester/internal/analyzer"
	"github.com/credifranco/d/hyperlane-tester/internal/executor"
	"github.com/credifranco/d/hyperlane-tester/internal/parser"
)

const (
	colorGreen = "\033[32m"
	colorReset = "\033[0m"
)

// getErrorMessage returns a user-friendly error message based on the error details
func getErrorMessage(details string) string {
	switch {
	case strings.Contains(details, "IG09 - Gateway headers error: missing X-Request-Id header"):
		return "❌ It seems you're missing the X-Request-Id header. Remember that it's mandatory for sending requests to Hyperlane."
	default:
		return details
	}
}

func main() {
	// Read file content
	content, err := os.ReadFile("curl.txt")
	if err != nil {
		fmt.Printf("❌ Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Get curl command from file content
	curlCmd := string(content)
	curlCmd = strings.TrimSpace(curlCmd)

	// Normalize line endings and remove extra spaces
	curlCmd = strings.ReplaceAll(curlCmd, "\r\n", " ")
	curlCmd = strings.ReplaceAll(curlCmd, "\n", " ")
	curlCmd = strings.ReplaceAll(curlCmd, "  ", " ")
	curlCmd = strings.TrimSpace(curlCmd)

	// Parse curl command
	reqData, err := parser.ParseCurl(curlCmd)
	if err != nil {
		fmt.Printf("❌ Error parsing curl command: %v\n", err)
		os.Exit(1)
	}

	// Detect gateway
	gateway := parser.DetectGateway(reqData.URL)
	if gateway == "" {
		fmt.Println("❌ Could not determine gateway type from URL")
		os.Exit(1)
	}

	fmt.Printf("\n🌐 Gateway: %s\n", gateway)
	fmt.Println("📤 Sending request...")

	// Execute request
	result, err := executor.ExecuteRequest(context.Background(), reqData)
	if err != nil {
		fmt.Printf("❌ Error executing request: %v\n", err)
		os.Exit(1)
	}

	// Analyze result
	analysis := analyzer.AnalyzeResult(result)

	// Print response time
	fmt.Printf("⏱️ Response time: %.2fs\n", result.ResponseTime.Seconds())
	if len(analysis.Warnings) > 0 {
		for _, warning := range analysis.Warnings {
			fmt.Println(warning)
		}
	}

	// Print status and details
	fmt.Println(analysis.Message)
	if analysis.Details != "" {
		fmt.Println("\n📄 Response details:")
		if analysis.IsSuccessful {
			// Si es exitoso, mostrar solo los primeros 200 caracteres
			details := analysis.Details
			if len(details) > 200 {
				details = details[:200] + "..."
			}
			fmt.Println(details)
		} else {
			fmt.Println(getErrorMessage(analysis.Details))
		}
	}

	// Print final result
	if analysis.IsSuccessful {
		fmt.Printf("\n%s🎉 The endpoint is working fine!%s\n", colorGreen, colorReset)
	} else {
		fmt.Println("\n❗ The endpoint failed the check.")
	}
}
