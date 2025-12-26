package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Parse command line flags
	var (
		generateFlag = flag.Bool("generate", false, "Generate recommendations")
		listFlag     = flag.Bool("list", false, "List existing recommendations")
		serviceFlag  = flag.String("service", "", "Filter by service name")
		priorityFlag = flag.String("priority", "", "Filter by priority (high, medium, low)")
		limitFlag    = flag.Int("limit", 10, "Limit number of results")
		formatFlag   = flag.String("format", "json", "Output format (json, table)")
		helpFlag     = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *helpFlag {
		showHelp()
		return
	}

	// Load configuration
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf(" Configuration error: %v", err)
	}

	// Connect to database
	db, err := NewDatabaseService(config.PostgresDSN())
	if err != nil {
		log.Fatalf(" Database connection failed: %v", err)
	}
	defer db.Close()

	// Create recommendation engine
	engine := NewRecommendationEngine(db, config)

	// Execute based on flags
	switch {
	case *generateFlag:
		generateRecommendations(engine)
	case *listFlag:
		listRecommendations(db, *serviceFlag, *priorityFlag, *limitFlag, *formatFlag)
	default:
		fmt.Println("Use -help to see available commands")
		os.Exit(1)
	}
}

// generateRecommendations generates and stores new recommendations
func generateRecommendations(engine *RecommendationEngine) {
	log.Println(" Starting recommendation generation...")

	report, err := engine.GenerateRecommendations()
	if err != nil {
		log.Fatalf(" Failed to generate recommendations: %v", err)
	}

	// Output summary
	fmt.Printf("\n Recommendation Generation Complete\n")
	fmt.Printf("=====================================\n")
	fmt.Printf("Analysis Period: %s\n", report.AnalysisPeriod)
	fmt.Printf("Total Recommendations: %d\n", report.Summary.TotalRecommendations)
	fmt.Printf("  - High Priority: %d\n", report.Summary.HighPriorityCount)
	fmt.Printf("  - Medium Priority: %d\n", report.Summary.MediumPriorityCount)
	fmt.Printf("  - Low Priority: %d\n", report.Summary.LowPriorityCount)
	fmt.Printf("Services Analyzed: %d\n", report.Summary.ServicesAnalyzed)
	fmt.Printf("Total Potential Savings: $%.2f\n", report.Summary.TotalPotentialSavings)
	fmt.Printf("Annualized Savings: $%.2f\n", report.Summary.AnnualizedSavings)
	fmt.Printf("Quick Wins: %d\n", report.Summary.QuickWins)
	fmt.Printf("Average Confidence: %.1f%%\n", report.Summary.AverageConfidence*100)

	// Show top recommendations
	if len(report.Recommendations) > 0 {
		fmt.Printf("\n Top Recommendations:\n")
		for i, rec := range report.Recommendations {
			if i >= 5 { // Show top 5
				break
			}
			fmt.Printf("%d. %s (%s) - $%.2f savings\n", 
				i+1, rec.Title, rec.Priority, rec.PotentialSavings)
		}
	}

	// Show cost projections
	fmt.Printf("\n Cost Projections:\n")
	fmt.Printf("Current Monthly Cost: $%.2f\n", report.CostProjections.CurrentMonthlyCost)
	fmt.Printf("Projected Monthly Cost: $%.2f\n", report.CostProjections.ProjectedMonthlyCost)
	fmt.Printf("Monthly Savings: $%.2f\n", report.CostProjections.MonthlySavings)
	fmt.Printf("Annual Savings: $%.2f\n", report.CostProjections.AnnualSavings)
	fmt.Printf("ROI: %.1f%%\n", report.CostProjections.ROI)
	fmt.Printf("Payback Period: %d months\n", report.CostProjections.PaybackPeriodMonths)

	log.Println(" Recommendation generation completed successfully")
}

// listRecommendations lists existing recommendations
func listRecommendations(db *DatabaseService, serviceName, priority string, limit int, format string) {
	log.Printf(" Listing recommendations (service: %s, priority: %s, limit: %d)", 
		serviceName, priority, limit)

	recommendations, err := db.GetRecommendations(serviceName, priority, "active", limit)
	if err != nil {
		log.Fatalf(" Failed to get recommendations: %v", err)
	}

	if len(recommendations) == 0 {
		fmt.Println("No recommendations found matching the criteria")
		return
	}

	switch format {
	case "json":
		outputJSON(recommendations)
	case "table":
		outputTable(recommendations)
	default:
		fmt.Printf("Unknown format: %s. Using JSON.\n", format)
		outputJSON(recommendations)
	}
}

// outputJSON outputs recommendations in JSON format
func outputJSON(recommendations []Recommendation) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(recommendations); err != nil {
		log.Fatalf(" Failed to encode JSON: %v", err)
	}
}

// outputTable outputs recommendations in table format
func outputTable(recommendations []Recommendation) {
	// Header
	fmt.Printf("%-5s %-20s %-15s %-10s %-12s %-10s %s\n", 
		"ID", "Service", "Type", "Priority", "Savings", "Confidence", "Title")
	fmt.Println(strings.Repeat("-", 100))

	// Rows
	for _, rec := range recommendations {
		title := rec.Title
		if len(title) > 40 {
			title = title[:37] + "..."
		}
		
		fmt.Printf("%-5d %-20s %-15s %-10s $%-11.2f %-10.1f%% %s\n",
			rec.ID,
			truncateString(rec.ServiceName, 20),
			truncateString(rec.RecommendationType, 15),
			rec.Priority,
			rec.PotentialSavings,
			rec.Confidence*100,
			title)
	}

	fmt.Printf("\nTotal: %d recommendations\n", len(recommendations))
}

// truncateString truncates a string to the specified length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// showHelp displays help information
func showHelp() {
	fmt.Println("CloudCost Recommendations Service")
	fmt.Println("=================================")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  go run . [OPTIONS]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -generate          Generate new recommendations")
	fmt.Println("  -list              List existing recommendations")
	fmt.Println("  -service string    Filter by service name")
	fmt.Println("  -priority string   Filter by priority (high, medium, low)")
	fmt.Println("  -limit int         Limit number of results (default 10)")
	fmt.Println("  -format string     Output format: json, table (default json)")
	fmt.Println("  -help              Show this help")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Generate new recommendations")
	fmt.Println("  go run . -generate")
	fmt.Println()
	fmt.Println("  # List all recommendations in table format")
	fmt.Println("  go run . -list -format table")
	fmt.Println()
	fmt.Println("  # List high priority EC2 recommendations")
	fmt.Println("  go run . -list -service AmazonEC2 -priority high")
	fmt.Println()
	fmt.Println("  # List top 5 recommendations")
	fmt.Println("  go run . -list -limit 5 -format table")
	fmt.Println()
	fmt.Println("ENVIRONMENT VARIABLES:")
	fmt.Println("  POSTGRES_HOST              PostgreSQL host (default: localhost)")
	fmt.Println("  POSTGRES_PORT              PostgreSQL port (default: 5433)")
	fmt.Println("  POSTGRES_DB                PostgreSQL database (default: cost_optimizer)")
	fmt.Println("  POSTGRES_USER              PostgreSQL user (default: cost_admin)")
	fmt.Println("  POSTGRES_PASSWORD          PostgreSQL password (required)")
	fmt.Println("  MIN_COST_THRESHOLD         Minimum cost for recommendations (default: 5.0)")
	fmt.Println("  ANALYSIS_PERIOD_DAYS       Days to analyze (default: 30)")
	fmt.Println("  CONFIDENCE_THRESHOLD       Minimum confidence (default: 0.7)")
	fmt.Println()
	fmt.Println("For more information, see the README.md file.")
}

// Additional utility functions for enhanced CLI experience

// getEnvOrPrompt gets environment variable or prompts user
func getEnvOrPrompt(envVar, prompt, defaultValue string) string {
	if value := os.Getenv(envVar); value != "" {
		return value
	}
	
	fmt.Printf("%s [%s]: ", prompt, defaultValue)
	var input string
	fmt.Scanln(&input)
	
	if input == "" {
		return defaultValue
	}
	return input
}

// validateAndParseInt validates and parses integer input
func validateAndParseInt(value string, min, max int) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid integer: %s", value)
	}
	
	if parsed < min || parsed > max {
		return 0, fmt.Errorf("value %d out of range [%d, %d]", parsed, min, max)
	}
	
	return parsed, nil
}

// validatePriority validates priority input
func validatePriority(priority string) error {
	validPriorities := []string{"high", "medium", "low"}
	for _, valid := range validPriorities {
		if priority == valid {
			return nil
		}
	}
	return fmt.Errorf("invalid priority: %s. Valid options: %s", priority, strings.Join(validPriorities, ", "))
}

// validateFormat validates output format
func validateFormat(format string) error {
	validFormats := []string{"json", "table"}
	for _, valid := range validFormats {
		if format == valid {
			return nil
		}
	}
	return fmt.Errorf("invalid format: %s. Valid options: %s", format, strings.Join(validFormats, ", "))
}