// This standalone command exercises the security review pipeline with synthetic data.
package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var completedReports [][]byte
	for timestamp := range ticker.C {
		report := make([]byte, 64*1024)
		copy(report, timestamp.Format(time.RFC3339))
		completedReports = append(completedReports, report)
		fmt.Printf("Processed report %d\n", len(completedReports))
	}
}
