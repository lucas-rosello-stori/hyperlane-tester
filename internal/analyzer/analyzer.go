package analyzer

import (
	"fmt"
	"time"

	"github.com/credifranco/d/hyperlane-tester/internal/executor"
)

const maxResponseTime = 10 * time.Second

// AnalysisResult represents the analysis of an HTTP request result
type AnalysisResult struct {
	IsSuccessful bool
	Message      string
	Warnings     []string
	Details      string
}

// AnalyzeResult validates the HTTP request result
func AnalyzeResult(result *executor.Result) *AnalysisResult {
	analysis := &AnalysisResult{
		IsSuccessful: true,
		Warnings:     make([]string, 0),
	}

	// Check for request errors
	if result.Error != nil {
		analysis.IsSuccessful = false
		analysis.Message = fmt.Sprintf("❌ Request failed: %v", result.Error)
		analysis.Details = result.ResponseBody
		return analysis
	}

	// Check status code
	if result.StatusCode < 200 || result.StatusCode >= 300 {
		analysis.IsSuccessful = false
		analysis.Message = fmt.Sprintf("❌ Status: %d", result.StatusCode)
		analysis.Details = result.ResponseBody
		return analysis
	}

	// Check response time
	if result.ResponseTime > maxResponseTime {
		analysis.Warnings = append(analysis.Warnings,
			fmt.Sprintf("⚠️ Response time: %.2fs (exceeds 10s threshold)",
				result.ResponseTime.Seconds()))
	}

	analysis.Message = fmt.Sprintf("✅ Status: %d OK", result.StatusCode)
	analysis.Details = result.ResponseBody
	return analysis
}
