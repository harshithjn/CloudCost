package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	log.Println("Starting CloudCost Analytics Service")

	// Load configuration
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	log.Printf("Configuration loaded - DB: %s:%d", config.PostgresHost, config.PostgresPort)
	log.Printf("Spike threshold: %.1fx, Min amount: $%.2f", 
		config.SpikeThresholdMultiplier, config.MinSpikeAmount)

	// Initialize database service
	dbService, err := NewDatabaseService(config.PostgresDSN())
	if err != nil {
		log.Fatalf(" Failed to initialize database service: %v", err)
	}
	defer dbService.Close()

	// Initialize analytics engine
	engine := NewAnalyticsEngine(dbService, config)

	// Check command line arguments
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "analyze":
			runAnalysis(engine)
		case "spikes":
			showSpikes(dbService)
		case "trends":
			showTrends(dbService)
		case "opportunities":
			showOpportunities(dbService)
		case "report":
			generateReport(engine)
		default:
			showUsage()
		}
	} else {
		// Default: run full analysis
		runAnalysis(engine)
	}
}

// runAnalysis performs comprehensive cost analysis
func runAnalysis(engine *AnalyticsEngine) {
	log.Println(" Running comprehensive cost analysis...")

	report, err := engine.RunAnalysis()
	if err != nil {
		log.Fatalf(" Analysis failed: %v", err)
	}

	// Display summary
	displayAnalysisSummary(report)

	log.Println(" Analysis completed successfully!")
}

// displayAnalysisSummary shows analysis results
func displayAnalysisSummary(report *AnalyticsReport) {
	fmt.Println("\n === COST ANALYSIS SUMMARY ===")
	fmt.Printf(" Analysis Period: %s\n", report.AnalysisPeriod)
	fmt.Printf(" Total Cost: $%.2f\n", report.Summary.TotalCost)
	fmt.Printf("  Services Analyzed: %d\n", report.Summary.ServicesAnalyzed)
	fmt.Printf("🚨 Spikes Detected: %d\n", report.Summary.SpikesDetected)
	fmt.Printf(" Trends Identified: %d\n", report.Summary.TrendsIdentified)
	fmt.Printf(" Optimization Opportunities: %d\n", report.Summary.OptimizationOpportunities)
	fmt.Printf(" Potential Savings: $%.2f\n", report.Summary.PotentialSavings)
	fmt.Printf("⭐ Cost Efficiency Score: %.1f/100\n", report.Summary.CostEfficiencyScore)

	// Show top spikes
	if len(report.CostSpikes) > 0 {
		fmt.Println("\n🚨 Top Cost Spikes:")
		for i, spike := range report.CostSpikes {
			if i >= 5 {
				break
			}
			fmt.Printf("   %s - %s: $%.2f (%.1fx increase, %s severity)\n",
				spike.DetectedDate.Format("2006-01-02"), spike.ServiceName,
				spike.SpikeCost, spike.SpikeMultiplier, spike.Severity)
		}
	}

	// Show service insights
	if len(report.ServiceInsights) > 0 {
		fmt.Println("\n Service Insights:")
		for i, insight := range report.ServiceInsights {
			if i >= 5 {
				break
			}
			fmt.Printf("   %s: $%.2f total, %s trend", 
				insight.ServiceName, insight.TotalCost, insight.CostTrend)
			if insight.SpikeCount > 0 {
				fmt.Printf(" (%d spikes)", insight.SpikeCount)
			}
			fmt.Println()
		}
	}

	// Show top optimization opportunities
	if len(report.OptimizationOpportunities) > 0 {
		fmt.Println("\n Top Optimization Opportunities:")
		for i, opp := range report.OptimizationOpportunities {
			if i >= 3 {
				break
			}
			fmt.Printf("   %s (%s): $%.2f potential savings (%.1f%% confidence)\n",
				opp.ServiceName, opp.OpportunityType, opp.PotentialSavings, opp.Confidence*100)
		}
	}

	// Show recommendations
	if len(report.Recommendations) > 0 {
		fmt.Println("\n Recommendations:")
		for i, rec := range report.Recommendations {
			if i >= 5 {
				break
			}
			fmt.Printf("   • %s\n", rec)
		}
	}

	fmt.Println("===============================\n")
}

// showSpikes displays recent cost spikes
func showSpikes(db *DatabaseService) {
	log.Println("🚨 Retrieving recent cost spikes...")

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	spikes, err := db.GetCostSpikes(startDate, endDate, "", 10)
	if err != nil {
		log.Fatalf(" Failed to get cost spikes: %v", err)
	}

	fmt.Printf("\n🚨 Recent Cost Spikes (%d found):\n", len(spikes))
	if len(spikes) == 0 {
		fmt.Println("   No cost spikes detected in the last 30 days")
		return
	}

	for _, spike := range spikes {
		fmt.Printf("   %s - %s: $%.2f → $%.2f (%.1fx, %s)\n",
			spike.DetectedDate.Format("2006-01-02"), spike.ServiceName,
			spike.BaselineCost, spike.SpikeCost, spike.SpikeMultiplier, spike.Severity)
		if spike.SpikeReason != "" {
			fmt.Printf("     Reason: %s\n", spike.SpikeReason)
		}
	}
}

// showTrends displays service cost trends
func showTrends(db *DatabaseService) {
	log.Println(" Retrieving service cost trends...")

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	trends, err := db.GetServiceTrends(startDate, endDate, "")
	if err != nil {
		log.Fatalf(" Failed to get service trends: %v", err)
	}

	fmt.Printf("\n Service Cost Trends (%d found):\n", len(trends))
	if len(trends) == 0 {
		fmt.Println("   No trend data available")
		return
	}

	// Group by service and show latest trend
	serviceTrends := make(map[string]ServiceTrend)
	for _, trend := range trends {
		if existing, exists := serviceTrends[trend.ServiceName]; !exists || trend.WeekStartDate.After(existing.WeekStartDate) {
			serviceTrends[trend.ServiceName] = trend
		}
	}

	for _, trend := range serviceTrends {
		direction := trend.TrendDirection
		if direction == "" {
			direction = "stable"
		}
		fmt.Printf("   %s: $%.2f/week, %s", trend.ServiceName, trend.TotalCost, direction)
		if trend.CostChangePercent != 0 {
			fmt.Printf(" (%.1f%% change)", trend.CostChangePercent)
		}
		fmt.Println()
	}
}

// showOpportunities displays optimization opportunities
func showOpportunities(db *DatabaseService) {
	log.Println(" Retrieving optimization opportunities...")

	opportunities, err := db.GetOptimizationOpportunities("", 0, 10)
	if err != nil {
		log.Fatalf(" Failed to get optimization opportunities: %v", err)
	}

	fmt.Printf("\n Optimization Opportunities (%d found):\n", len(opportunities))
	if len(opportunities) == 0 {
		fmt.Println("   No optimization opportunities identified")
		return
	}

	totalSavings := 0.0
	for _, opp := range opportunities {
		fmt.Printf("   %s (%s): $%.2f potential savings (%.1f%%)\n",
			opp.ServiceName, opp.OpportunityType, opp.PotentialSavings, opp.SavingsPercent)
		fmt.Printf("     Action: %s\n", opp.RecommendedAction)
		fmt.Printf("     Risk: %s, Effort: %s, Confidence: %.1f%%\n",
			opp.ImplementationRisk, opp.EstimatedEffort, opp.Confidence*100)
		totalSavings += opp.PotentialSavings
		fmt.Println()
	}

	fmt.Printf(" Total Potential Savings: $%.2f\n", totalSavings)
}

// generateReport creates a comprehensive JSON report
func generateReport(engine *AnalyticsEngine) {
	log.Println(" Generating comprehensive analytics report...")

	report, err := engine.RunAnalysis()
	if err != nil {
		log.Fatalf(" Failed to generate report: %v", err)
	}

	// Generate filename with timestamp
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("cost_analysis_report_%s.json", timestamp)

	// Write report to file
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf(" Failed to create report file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		log.Fatalf(" Failed to write report: %v", err)
	}

	fmt.Printf(" Report generated: %s\n", filename)
	fmt.Printf(" Summary: %d spikes, %d trends, $%.2f potential savings\n",
		len(report.CostSpikes), len(report.ServiceTrends), report.Summary.PotentialSavings)
}

// showUsage displays usage information
func showUsage() {
	fmt.Println("CloudCost Analytics Service")
	fmt.Println("Usage: go run . [command]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  analyze       Run comprehensive cost analysis (default)")
	fmt.Println("  spikes        Show recent cost spikes")
	fmt.Println("  trends        Show service cost trends")
	fmt.Println("  opportunities Show optimization opportunities")
	fmt.Println("  report        Generate comprehensive JSON report")
	fmt.Println("")
	fmt.Println("Environment Variables:")
	fmt.Println("  SPIKE_THRESHOLD_MULTIPLIER  Spike detection threshold (default: 2.0)")
	fmt.Println("  MIN_SPIKE_AMOUNT            Minimum cost for spike detection (default: 1.0)")
	fmt.Println("  TREND_ANALYSIS_DAYS         Days to analyze for trends (default: 14)")
	fmt.Println("  SPIKE_DETECTION_WINDOW      Baseline window for spikes (default: 7)")
}