package main

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"
)

// RecommendationEngine handles cost optimization recommendations
type RecommendationEngine struct {
	db     *DatabaseService
	config *Config
}

// NewRecommendationEngine creates a new recommendation engine
func NewRecommendationEngine(db *DatabaseService, config *Config) *RecommendationEngine {
	return &RecommendationEngine{
		db:     db,
		config: config,
	}
}

// GenerateRecommendations performs comprehensive recommendation analysis
func (e *RecommendationEngine) GenerateRecommendations() (*RecommendationReport, error) {
	log.Println(" Starting recommendation generation...")

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -e.config.AnalysisPeriodDays)

	// Get cost data for analysis
	costData, err := e.db.GetCostDataForAnalysis(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get cost data: %w", err)
	}

	if len(costData) == 0 {
		log.Println(" No cost data found for recommendation analysis")
		return &RecommendationReport{
			GeneratedAt:    time.Now(),
			AnalysisPeriod: fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
			Summary:        RecommendationSummary{},
		}, nil
	}

	log.Printf(" Analyzing %d cost records for recommendations", len(costData))

	// Analyze resource usage patterns
	patterns, err := e.analyzeUsagePatterns(costData)
	if err != nil {
		log.Printf(" Failed to analyze usage patterns: %v", err)
		patterns = []ResourceUsagePattern{}
	}

	// Generate standard recommendations
	recommendations, err := e.generateStandardRecommendations(costData, patterns)
	if err != nil {
		log.Printf(" Failed to generate standard recommendations: %v", err)
		recommendations = []Recommendation{}
	}

	// Generate FinOps recommendations
	finopsRecommendations, err := e.generateFinOpsRecommendations(costData, patterns)
	if err != nil {
		log.Printf(" Failed to generate FinOps recommendations: %v", err)
		finopsRecommendations = []FinOpsRecommendation{}
	}

	// Generate summary
	summary := e.generateRecommendationSummary(recommendations, finopsRecommendations)

	// Create priority matrix
	priorityMatrix := e.createPriorityMatrix(recommendations)

	// Generate implementation roadmap
	roadmap := e.generateImplementationRoadmap(recommendations, finopsRecommendations)

	// Calculate cost projections
	projections := e.calculateCostProjections(costData, recommendations, finopsRecommendations)

	report := &RecommendationReport{
		GeneratedAt:           time.Now(),
		AnalysisPeriod:        fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
		Summary:               summary,
		Recommendations:       recommendations,
		FinOpsRecommendations: finopsRecommendations,
		PriorityMatrix:        priorityMatrix,
		ImplementationRoadmap: roadmap,
		CostProjections:       projections,
	}

	log.Printf(" Recommendation generation complete: %d standard, %d FinOps recommendations", 
		len(recommendations), len(finopsRecommendations))

	return report, nil
}

// analyzeUsagePatterns analyzes resource usage patterns
func (e *RecommendationEngine) analyzeUsagePatterns(costData []CostDataPoint) ([]ResourceUsagePattern, error) {
	log.Println(" Analyzing resource usage patterns...")

	// Group data by service and resource
	resourceData := make(map[string]map[string][]CostDataPoint)
	
	for _, data := range costData {
		if resourceData[data.ServiceName] == nil {
			resourceData[data.ServiceName] = make(map[string][]CostDataPoint)
		}
		
		resourceKey := data.ResourceID
		if resourceKey == "" {
			resourceKey = "default" // For services without specific resource IDs
		}
		
		resourceData[data.ServiceName][resourceKey] = append(
			resourceData[data.ServiceName][resourceKey], data)
	}

	var patterns []ResourceUsagePattern

	for serviceName, resources := range resourceData {
		for resourceID, data := range resources {
			pattern := e.analyzeResourcePattern(serviceName, resourceID, data)
			patterns = append(patterns, pattern)
			
			// Store pattern in database
			if err := e.db.InsertResourceUsagePattern(pattern); err != nil {
				log.Printf(" Failed to store usage pattern for %s/%s: %v", serviceName, resourceID, err)
			}
		}
	}

	log.Printf(" Analyzed %d resource usage patterns", len(patterns))
	return patterns, nil
}

// analyzeResourcePattern analyzes usage pattern for a specific resource
func (e *RecommendationEngine) analyzeResourcePattern(serviceName, resourceID string, data []CostDataPoint) ResourceUsagePattern {
	// Sort by date
	sort.Slice(data, func(i, j int) bool {
		return data[i].Date.Before(data[j].Date)
	})

	// Calculate basic statistics
	totalCost := 0.0
	minCost := math.Inf(1)
	maxCost := 0.0
	costs := make([]float64, len(data))

	for i, d := range data {
		totalCost += d.Cost
		costs[i] = d.Cost
		if d.Cost < minCost {
			minCost = d.Cost
		}
		if d.Cost > maxCost {
			maxCost = d.Cost
		}
	}

	avgCost := totalCost / float64(len(data))

	// Calculate utilization score (simplified heuristic)
	utilizationScore := e.calculateUtilizationScore(costs, avgCost)

	// Calculate consistency score (inverse of coefficient of variation)
	consistencyScore := e.calculateConsistencyScore(costs, avgCost)

	// Determine growth trend
	growthTrend, growthRate := e.calculateGrowthTrend(data)

	// Count idle and peak usage days
	idleDays := e.countIdleDays(costs, avgCost)
	peakUsageDays := e.countPeakUsageDays(costs, avgCost)

	// Determine usage pattern
	usagePattern := e.determineUsagePattern(costs, avgCost, consistencyScore)

	// Calculate recommendation score
	recommendationScore := e.calculateRecommendationScore(
		utilizationScore, consistencyScore, idleDays, len(data), totalCost)

	return ResourceUsagePattern{
		ResourceID:          resourceID,
		ServiceName:         serviceName,
		AnalysisPeriodDays:  len(data),
		TotalCost:           totalCost,
		AverageDailyCost:    avgCost,
		PeakDailyCost:       maxCost,
		MinDailyCost:        minCost,
		UtilizationScore:    utilizationScore,
		ConsistencyScore:    consistencyScore,
		GrowthTrend:         growthTrend,
		GrowthRate:          growthRate,
		IdleDays:            idleDays,
		PeakUsageDays:       peakUsageDays,
		UsagePattern:        usagePattern,
		RecommendationScore: recommendationScore,
		LastAnalyzed:        time.Now(),
	}
}

// calculateUtilizationScore calculates a utilization score (0-1)
func (e *RecommendationEngine) calculateUtilizationScore(costs []float64, avgCost float64) float64 {
	if avgCost <= 0 {
		return 0
	}

	// Count days with significant usage (> 50% of average)
	significantUsageDays := 0
	for _, cost := range costs {
		if cost > avgCost*0.5 {
			significantUsageDays++
		}
	}

	return float64(significantUsageDays) / float64(len(costs))
}

// calculateConsistencyScore calculates consistency score (0-1, higher = more consistent)
func (e *RecommendationEngine) calculateConsistencyScore(costs []float64, avgCost float64) float64 {
	if avgCost <= 0 {
		return 0
	}

	// Calculate coefficient of variation
	variance := 0.0
	for _, cost := range costs {
		variance += math.Pow(cost-avgCost, 2)
	}
	stdDev := math.Sqrt(variance / float64(len(costs)))
	cv := stdDev / avgCost

	// Convert to consistency score (inverse relationship)
	// CV of 0 = consistency of 1, CV of 1+ = consistency approaching 0
	return 1.0 / (1.0 + cv)
}

// calculateGrowthTrend determines growth trend and rate
func (e *RecommendationEngine) calculateGrowthTrend(data []CostDataPoint) (string, float64) {
	if len(data) < 7 {
		return "stable", 0.0
	}

	// Compare first and last week
	firstWeekCost := 0.0
	lastWeekCost := 0.0
	weekSize := 7

	for i := 0; i < weekSize && i < len(data); i++ {
		firstWeekCost += data[i].Cost
	}
	firstWeekCost /= float64(weekSize)

	for i := len(data) - weekSize; i < len(data); i++ {
		lastWeekCost += data[i].Cost
	}
	lastWeekCost /= float64(weekSize)

	if firstWeekCost <= 0 {
		return "stable", 0.0
	}

	growthRate := ((lastWeekCost - firstWeekCost) / firstWeekCost) * 100

	switch {
	case growthRate > 15:
		return "increasing", growthRate
	case growthRate < -15:
		return "decreasing", growthRate
	default:
		return "stable", growthRate
	}
}

// countIdleDays counts days with minimal usage
func (e *RecommendationEngine) countIdleDays(costs []float64, avgCost float64) int {
	idleDays := 0
	threshold := avgCost * 0.1 // 10% of average is considered idle

	for _, cost := range costs {
		if cost <= threshold {
			idleDays++
		}
	}

	return idleDays
}

// countPeakUsageDays counts days with high usage
func (e *RecommendationEngine) countPeakUsageDays(costs []float64, avgCost float64) int {
	peakDays := 0
	threshold := avgCost * 2.0 // 200% of average is considered peak

	for _, cost := range costs {
		if cost >= threshold {
			peakDays++
		}
	}

	return peakDays
}

// determineUsagePattern determines the overall usage pattern
func (e *RecommendationEngine) determineUsagePattern(costs []float64, avgCost float64, consistencyScore float64) string {
	if consistencyScore > 0.8 {
		return "steady"
	}

	// Check for bursty pattern (high peaks with low baseline)
	peakCount := 0
	for _, cost := range costs {
		if cost > avgCost*2.0 {
			peakCount++
		}
	}

	if float64(peakCount)/float64(len(costs)) > 0.2 {
		return "bursty"
	}

	// Check for declining pattern
	if len(costs) >= 14 {
		firstHalf := costs[:len(costs)/2]
		secondHalf := costs[len(costs)/2:]

		firstHalfAvg := 0.0
		secondHalfAvg := 0.0

		for _, cost := range firstHalf {
			firstHalfAvg += cost
		}
		firstHalfAvg /= float64(len(firstHalf))

		for _, cost := range secondHalf {
			secondHalfAvg += cost
		}
		secondHalfAvg /= float64(len(secondHalf))

		if firstHalfAvg > 0 && (secondHalfAvg/firstHalfAvg) < 0.7 {
			return "declining"
		}
	}

	return "seasonal"
}

// calculateRecommendationScore calculates priority score for recommendations
func (e *RecommendationEngine) calculateRecommendationScore(utilizationScore, consistencyScore float64, idleDays, totalDays int, totalCost float64) float64 {
	// Base score starts at 0.5
	score := 0.5

	// Low utilization increases score
	if utilizationScore < e.config.UnderutilizedThreshold {
		score += (e.config.UnderutilizedThreshold - utilizationScore) * 0.3
	}

	// High idle days increases score
	idleRatio := float64(idleDays) / float64(totalDays)
	if idleRatio > 0.3 {
		score += idleRatio * 0.2
	}

	// Higher cost increases score (more savings potential)
	if totalCost > e.config.MinCostThreshold*10 {
		score += 0.1
	}
	if totalCost > e.config.MinCostThreshold*50 {
		score += 0.1
	}

	// Low consistency increases score (optimization opportunity)
	if consistencyScore < 0.5 {
		score += (0.5 - consistencyScore) * 0.2
	}

	// Cap at 1.0
	if score > 1.0 {
		score = 1.0
	}

	return score
}
// generateStandardRecommendations generates standard cost optimization recommendations
func (e *RecommendationEngine) generateStandardRecommendations(costData []CostDataPoint, patterns []ResourceUsagePattern) ([]Recommendation, error) {
	log.Println(" Generating standard recommendations...")

	var recommendations []Recommendation

	// Group cost data by service
	serviceData := make(map[string][]CostDataPoint)
	for _, data := range costData {
		serviceData[data.ServiceName] = append(serviceData[data.ServiceName], data)
	}

	// Generate service-specific recommendations
	for serviceName, data := range serviceData {
		serviceRecommendations := e.generateServiceRecommendations(serviceName, data, patterns)
		recommendations = append(recommendations, serviceRecommendations...)
	}

	// Generate pattern-based recommendations
	patternRecommendations := e.generatePatternBasedRecommendations(patterns)
	recommendations = append(recommendations, patternRecommendations...)

	// Store recommendations in database
	for _, rec := range recommendations {
		if err := e.db.InsertRecommendation(rec); err != nil {
			log.Printf(" Failed to store recommendation: %v", err)
		}
	}

	log.Printf(" Generated %d standard recommendations", len(recommendations))
	return recommendations, nil
}

// generateServiceRecommendations generates recommendations for a specific service
func (e *RecommendationEngine) generateServiceRecommendations(serviceName string, data []CostDataPoint, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	// Calculate service statistics
	totalCost := 0.0
	for _, d := range data {
		totalCost += d.Cost
	}
	avgDailyCost := totalCost / float64(len(data))

	// Skip if cost is too low
	if totalCost < e.config.MinCostThreshold {
		return recommendations
	}

	// Service-specific recommendations
	switch serviceName {
	case "AmazonEC2":
		recommendations = append(recommendations, e.generateEC2Recommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	case "AmazonS3":
		recommendations = append(recommendations, e.generateS3Recommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	case "AmazonRDS":
		recommendations = append(recommendations, e.generateRDSRecommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	case "AmazonElastiCache":
		recommendations = append(recommendations, e.generateElastiCacheRecommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	case "AmazonRedshift":
		recommendations = append(recommendations, e.generateRedshiftRecommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	default:
		recommendations = append(recommendations, e.generateGenericRecommendations(serviceName, totalCost, avgDailyCost, patterns)...)
	}

	return recommendations
}

// generateEC2Recommendations generates EC2-specific recommendations
func (e *RecommendationEngine) generateEC2Recommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	// Reserved Instance recommendation
	if totalCost >= e.config.ReservedInstanceThreshold {
		potentialSavings := totalCost * (e.config.RISavingsPercent / 100)
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "reserved_instances",
			ServiceName:        serviceName,
			Title:              "Consider Reserved Instances for EC2",
			Description:        fmt.Sprintf("Your EC2 costs of $%.2f over %d days suggest Reserved Instances could provide significant savings. Reserved Instances offer up to %.0f%% savings for predictable workloads.", totalCost, e.config.AnalysisPeriodDays, e.config.RISavingsPercent),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     e.config.RISavingsPercent,
			Confidence:         0.8,
			Priority:           "high",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				"Analyze your EC2 usage patterns to identify consistent workloads",
				"Choose appropriate Reserved Instance term (1 or 3 years)",
				"Select payment option (All Upfront, Partial Upfront, or No Upfront)",
				"Purchase Reserved Instances through AWS Console or CLI",
				"Monitor utilization to ensure optimal coverage",
			},
			Prerequisites: []string{
				"Stable, predictable EC2 usage patterns",
				"Budget approval for upfront payments (if applicable)",
			},
			Risks: []string{
				"Reduced flexibility for changing instance types",
				"Upfront payment commitment",
				"Potential underutilization if workload patterns change",
			},
			EstimatedEffort:   "low",
			TimeToImplement:   "hours",
			ImpactArea:        "long_term",
			Tags:              []string{"ec2", "reserved_instances", "cost_optimization"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	// Spot Instance recommendation
	if avgDailyCost > 2.0 {
		potentialSavings := totalCost * (e.config.SpotSavingsPercent / 100)
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "spot_instances",
			ServiceName:        serviceName,
			Title:              "Consider Spot Instances for Fault-Tolerant Workloads",
			Description:        fmt.Sprintf("Spot Instances can provide up to %.0f%% savings for fault-tolerant workloads. Your current EC2 costs suggest potential savings of $%.2f.", e.config.SpotSavingsPercent, potentialSavings),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     e.config.SpotSavingsPercent,
			Confidence:         0.6,
			Priority:           "medium",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				"Identify fault-tolerant workloads suitable for Spot Instances",
				"Implement proper handling for Spot Instance interruptions",
				"Use Spot Fleet or Auto Scaling with mixed instance types",
				"Monitor Spot pricing trends and availability",
				"Set up CloudWatch alarms for Spot Instance events",
			},
			Prerequisites: []string{
				"Fault-tolerant application architecture",
				"Ability to handle instance interruptions gracefully",
			},
			Risks: []string{
				"Instance interruptions with 2-minute notice",
				"Variable pricing and availability",
				"Requires application-level fault tolerance",
			},
			EstimatedEffort:   "medium",
			TimeToImplement:   "days",
			ImpactArea:        "immediate",
			Tags:              []string{"ec2", "spot_instances", "cost_optimization"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generateS3Recommendations generates S3-specific recommendations
func (e *RecommendationEngine) generateS3Recommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	if totalCost >= 10.0 {
		potentialSavings := totalCost * (e.config.StorageOptimizationPercent / 100)
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "storage_optimization",
			ServiceName:        serviceName,
			Title:              "Optimize S3 Storage Classes",
			Description:        fmt.Sprintf("Your S3 costs of $%.2f suggest opportunities for storage class optimization. Implementing lifecycle policies could save up to %.0f%%.", totalCost, e.config.StorageOptimizationPercent),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     e.config.StorageOptimizationPercent,
			Confidence:         0.7,
			Priority:           "medium",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				"Analyze object access patterns using S3 Analytics",
				"Create lifecycle policies to transition objects to cheaper storage classes",
				"Move infrequently accessed data to S3 IA or Glacier",
				"Archive old data to Glacier Deep Archive",
				"Enable S3 Intelligent-Tiering for automatic optimization",
			},
			Prerequisites: []string{
				"Understanding of data access patterns",
				"Acceptable retrieval times for archived data",
			},
			Risks: []string{
				"Increased retrieval costs for frequently accessed data",
				"Longer retrieval times for archived data",
				"Minimum storage duration requirements",
			},
			EstimatedEffort:   "low",
			TimeToImplement:   "hours",
			ImpactArea:        "long_term",
			Tags:              []string{"s3", "storage_optimization", "lifecycle_policies"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generateRDSRecommendations generates RDS-specific recommendations
func (e *RecommendationEngine) generateRDSRecommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	if totalCost >= e.config.ReservedInstanceThreshold {
		potentialSavings := totalCost * (e.config.RISavingsPercent / 100)
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "rds_reserved_instances",
			ServiceName:        serviceName,
			Title:              "Consider RDS Reserved Instances",
			Description:        fmt.Sprintf("Your RDS costs of $%.2f suggest Reserved Instances could provide %.0f%% savings for predictable database workloads.", totalCost, e.config.RISavingsPercent),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     e.config.RISavingsPercent,
			Confidence:         0.8,
			Priority:           "high",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				"Analyze RDS usage patterns for consistency",
				"Choose appropriate Reserved Instance term and payment option",
				"Purchase RDS Reserved Instances",
				"Monitor utilization and coverage",
			},
			EstimatedEffort:   "low",
			TimeToImplement:   "hours",
			ImpactArea:        "long_term",
			Tags:              []string{"rds", "reserved_instances", "database"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generateElastiCacheRecommendations generates ElastiCache-specific recommendations
func (e *RecommendationEngine) generateElastiCacheRecommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	if avgDailyCost > 1.0 {
		potentialSavings := totalCost * 0.15 // 15% potential savings through optimization
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "cache_optimization",
			ServiceName:        serviceName,
			Title:              "Optimize ElastiCache Usage",
			Description:        fmt.Sprintf("Monitor cache hit rates and consider right-sizing ElastiCache instances. Current costs: $%.2f", totalCost),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     15.0,
			Confidence:         0.6,
			Priority:           "medium",
			Category:           "performance",
			ImplementationSteps: []string{
				"Monitor cache hit rates and memory utilization",
				"Analyze cache key patterns and TTL settings",
				"Consider right-sizing instances based on actual usage",
				"Evaluate Redis vs Memcached for your use case",
			},
			EstimatedEffort:   "medium",
			TimeToImplement:   "days",
			ImpactArea:        "short_term",
			Tags:              []string{"elasticache", "caching", "performance"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generateRedshiftRecommendations generates Redshift-specific recommendations
func (e *RecommendationEngine) generateRedshiftRecommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	if totalCost >= 20.0 {
		potentialSavings := totalCost * 0.25 // 25% potential savings
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "data_warehouse_optimization",
			ServiceName:        serviceName,
			Title:              "Optimize Redshift Data Warehouse",
			Description:        fmt.Sprintf("Consider Redshift Reserved Instances and query optimization for your $%.2f data warehouse costs.", totalCost),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     25.0,
			Confidence:         0.7,
			Priority:           "high",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				"Analyze query performance and optimize slow queries",
				"Consider Redshift Reserved Instances for predictable workloads",
				"Implement data compression and distribution keys",
				"Schedule cluster pause/resume for non-production environments",
			},
			EstimatedEffort:   "high",
			TimeToImplement:   "weeks",
			ImpactArea:        "long_term",
			Tags:              []string{"redshift", "data_warehouse", "query_optimization"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generateGenericRecommendations generates generic recommendations for other services
func (e *RecommendationEngine) generateGenericRecommendations(serviceName string, totalCost, avgDailyCost float64, patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	if totalCost >= e.config.MinCostThreshold*5 {
		potentialSavings := totalCost * 0.10 // 10% generic optimization
		
		recommendations = append(recommendations, Recommendation{
			RecommendationType: "general_optimization",
			ServiceName:        serviceName,
			Title:              fmt.Sprintf("Review %s Usage and Costs", serviceName),
			Description:        fmt.Sprintf("Your %s costs of $%.2f warrant a detailed review for optimization opportunities.", serviceName, totalCost),
			CurrentCost:        totalCost,
			PotentialSavings:   potentialSavings,
			SavingsPercent:     10.0,
			Confidence:         0.5,
			Priority:           "low",
			Category:           "cost_optimization",
			ImplementationSteps: []string{
				fmt.Sprintf("Review %s usage patterns and requirements", serviceName),
				"Identify unused or underutilized resources",
				"Consider right-sizing based on actual usage",
				"Implement cost monitoring and alerts",
			},
			EstimatedEffort:   "medium",
			TimeToImplement:   "days",
			ImpactArea:        "short_term",
			Tags:              []string{serviceName, "general_optimization"},
			Status:            "active",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})
	}

	return recommendations
}

// generatePatternBasedRecommendations generates recommendations based on usage patterns
func (e *RecommendationEngine) generatePatternBasedRecommendations(patterns []ResourceUsagePattern) []Recommendation {
	var recommendations []Recommendation

	for _, pattern := range patterns {
		if pattern.RecommendationScore < e.config.ConfidenceThreshold {
			continue
		}

		// Underutilized resource recommendation
		if pattern.UtilizationScore < e.config.UnderutilizedThreshold {
			potentialSavings := pattern.TotalCost * (e.config.RightsizingSavingsPercent / 100)
			
			recommendations = append(recommendations, Recommendation{
				RecommendationType: "underutilized_resource",
				ServiceName:        pattern.ServiceName,
				ResourceID:         pattern.ResourceID,
				Title:              fmt.Sprintf("Underutilized %s Resource", pattern.ServiceName),
				Description:        fmt.Sprintf("Resource shows low utilization (%.1f%%) with %d idle days out of %d. Consider rightsizing or terminating.", pattern.UtilizationScore*100, pattern.IdleDays, pattern.AnalysisPeriodDays),
				CurrentCost:        pattern.TotalCost,
				PotentialSavings:   potentialSavings,
				SavingsPercent:     e.config.RightsizingSavingsPercent,
				Confidence:         pattern.RecommendationScore,
				Priority:           e.determinePriority(potentialSavings, pattern.RecommendationScore),
				Category:           "cost_optimization",
				ImplementationSteps: []string{
					"Analyze resource usage metrics in detail",
					"Confirm resource is truly underutilized",
					"Consider rightsizing to smaller instance type",
					"If unused, schedule for termination",
					"Monitor impact after changes",
				},
				EstimatedEffort:   "low",
				TimeToImplement:   "hours",
				ImpactArea:        "immediate",
				Tags:              []string{"underutilized", "rightsizing"},
				Status:            "active",
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			})
		}

		// Idle resource recommendation
		if float64(pattern.IdleDays)/float64(pattern.AnalysisPeriodDays) > 0.5 {
			potentialSavings := pattern.TotalCost * 0.8 // 80% savings if terminated
			
			recommendations = append(recommendations, Recommendation{
				RecommendationType: "idle_resource",
				ServiceName:        pattern.ServiceName,
				ResourceID:         pattern.ResourceID,
				Title:              fmt.Sprintf("Idle %s Resource", pattern.ServiceName),
				Description:        fmt.Sprintf("Resource has been idle for %d out of %d days. Consider termination to save costs.", pattern.IdleDays, pattern.AnalysisPeriodDays),
				CurrentCost:        pattern.TotalCost,
				PotentialSavings:   potentialSavings,
				SavingsPercent:     80.0,
				Confidence:         0.9,
				Priority:           "high",
				Category:           "cost_optimization",
				ImplementationSteps: []string{
					"Verify resource is truly idle and not needed",
					"Check for any dependencies or scheduled usage",
					"Create backup if data needs to be preserved",
					"Terminate or stop the resource",
					"Monitor for any issues after termination",
				},
				Risks: []string{
					"Resource might be needed for future use",
					"Data loss if not properly backed up",
					"Potential service disruption if dependencies exist",
				},
				EstimatedEffort:   "low",
				TimeToImplement:   "hours",
				ImpactArea:        "immediate",
				Tags:              []string{"idle", "termination"},
				Status:            "active",
				CreatedAt:         time.Now(),
				UpdatedAt:         time.Now(),
			})
		}
	}

	return recommendations
}

// determinePriority determines recommendation priority based on savings and confidence
func (e *RecommendationEngine) determinePriority(potentialSavings, confidence float64) string {
	if potentialSavings >= 50.0 && confidence >= 0.8 {
		return "high"
	}
	if potentialSavings >= 20.0 && confidence >= 0.6 {
		return "medium"
	}
	return "low"
}
// generateFinOpsRecommendations generates FinOps-specific recommendations
func (e *RecommendationEngine) generateFinOpsRecommendations(costData []CostDataPoint, patterns []ResourceUsagePattern) ([]FinOpsRecommendation, error) {
	log.Println(" Generating FinOps recommendations...")

	var recommendations []FinOpsRecommendation

	// Calculate total spend
	totalSpend := 0.0
	serviceSpend := make(map[string]float64)
	
	for _, data := range costData {
		totalSpend += data.Cost
		serviceSpend[data.ServiceName] += data.Cost
	}

	// Generate governance recommendations
	if totalSpend > 100.0 {
		recommendations = append(recommendations, e.generateGovernanceRecommendation(totalSpend))
	}

	// Generate visibility recommendations
	recommendations = append(recommendations, e.generateVisibilityRecommendations(serviceSpend)...)

	// Generate optimization recommendations with business context
	recommendations = append(recommendations, e.generateBusinessOptimizationRecommendations(serviceSpend, patterns)...)

	// Store FinOps recommendations in database
	for _, rec := range recommendations {
		if err := e.db.InsertFinOpsRecommendation(rec); err != nil {
			log.Printf(" Failed to store FinOps recommendation: %v", err)
		}
	}

	log.Printf(" Generated %d FinOps recommendations", len(recommendations))
	return recommendations, nil
}

// generateGovernanceRecommendation generates governance-focused recommendations
func (e *RecommendationEngine) generateGovernanceRecommendation(totalSpend float64) FinOpsRecommendation {
	return FinOpsRecommendation{
		RecommendationType:    "cost_governance",
		ServiceName:           "Multi-Service",
		Title:                 "Implement Cost Governance Framework",
		Description:           fmt.Sprintf("With total spend of $%.2f, implementing a cost governance framework will help control and optimize cloud costs across the organization.", totalSpend),
		BusinessJustification: "Cost governance ensures accountability, prevents cost overruns, and enables better budget planning and forecasting.",
		CurrentSpend:          totalSpend,
		ProjectedSavings:      totalSpend * 0.15, // 15% savings through governance
		ROI:                   3.0,               // 3:1 ROI
		PaybackPeriod:         "3-6 months",
		FinOpsCategory:        "governance",
		Stakeholders:          []string{"finance", "engineering", "procurement"},
		ApprovalRequired:      true,
		ImplementationPlan: ImplementationPlan{
			Phases: []ImplementationPhase{
				{
					PhaseName:      "Foundation",
					Description:    "Establish cost governance policies and procedures",
					EstimatedHours: 40,
					Deliverables:   []string{"Cost governance policy", "Tagging strategy", "Budget framework"},
					Order:          1,
				},
				{
					PhaseName:      "Implementation",
					Description:    "Deploy cost controls and monitoring",
					EstimatedHours: 60,
					Deliverables:   []string{"Cost alerts", "Budget controls", "Approval workflows"},
					Order:          2,
				},
				{
					PhaseName:      "Optimization",
					Description:    "Continuous cost optimization processes",
					EstimatedHours: 20,
					Deliverables:   []string{"Regular cost reviews", "Optimization recommendations"},
					Order:          3,
				},
			},
			TotalEstimatedHours: 120,
			RequiredSkills:      []string{"FinOps", "AWS Cost Management", "Policy Development"},
		},
		Metrics: []RecommendationMetric{
			{
				MetricName:   "Cost Variance",
				CurrentValue: 25.0,
				TargetValue:  10.0,
				Unit:         "percentage",
			},
			{
				MetricName:   "Budget Accuracy",
				CurrentValue: 70.0,
				TargetValue:  90.0,
				Unit:         "percentage",
			},
		},
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// generateVisibilityRecommendations generates visibility-focused recommendations
func (e *RecommendationEngine) generateVisibilityRecommendations(serviceSpend map[string]float64) []FinOpsRecommendation {
	var recommendations []FinOpsRecommendation

	totalSpend := 0.0
	for _, spend := range serviceSpend {
		totalSpend += spend
	}

	if totalSpend > 50.0 {
		recommendations = append(recommendations, FinOpsRecommendation{
			RecommendationType:    "cost_visibility",
			ServiceName:           "Multi-Service",
			Title:                 "Enhance Cost Visibility and Reporting",
			Description:           "Implement comprehensive cost visibility tools to provide stakeholders with detailed insights into cloud spending patterns.",
			BusinessJustification: "Better cost visibility enables informed decision-making, identifies cost optimization opportunities, and improves budget accountability.",
			CurrentSpend:          totalSpend,
			ProjectedSavings:      totalSpend * 0.10, // 10% savings through visibility
			ROI:                   5.0,               // 5:1 ROI
			PaybackPeriod:         "1-3 months",
			FinOpsCategory:        "visibility",
			Stakeholders:          []string{"finance", "engineering", "management"},
			ApprovalRequired:      false,
			ImplementationPlan: ImplementationPlan{
				Phases: []ImplementationPhase{
					{
						PhaseName:      "Dashboard Setup",
						Description:    "Create cost dashboards and reports",
						EstimatedHours: 24,
						Deliverables:   []string{"Cost dashboards", "Automated reports", "KPI definitions"},
						Order:          1,
					},
					{
						PhaseName:      "Alerting",
						Description:    "Implement cost alerts and notifications",
						EstimatedHours: 16,
						Deliverables:   []string{"Cost alerts", "Threshold monitoring", "Notification workflows"},
						Order:          2,
					},
				},
				TotalEstimatedHours: 40,
				RequiredSkills:      []string{"Data Visualization", "AWS Cost Explorer", "Business Intelligence"},
			},
			Metrics: []RecommendationMetric{
				{
					MetricName:   "Report Adoption",
					CurrentValue: 30.0,
					TargetValue:  80.0,
					Unit:         "percentage",
				},
			},
			Status:    "active",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
	}

	return recommendations
}

// generateBusinessOptimizationRecommendations generates business-focused optimization recommendations
func (e *RecommendationEngine) generateBusinessOptimizationRecommendations(serviceSpend map[string]float64, patterns []ResourceUsagePattern) []FinOpsRecommendation {
	var recommendations []FinOpsRecommendation

	// Find highest spending services
	type serviceSpendPair struct {
		service string
		spend   float64
	}
	
	var sortedServices []serviceSpendPair
	for service, spend := range serviceSpend {
		sortedServices = append(sortedServices, serviceSpendPair{service, spend})
	}
	
	sort.Slice(sortedServices, func(i, j int) bool {
		return sortedServices[i].spend > sortedServices[j].spend
	})

	// Generate recommendations for top spending services
	for i, serviceData := range sortedServices {
		if i >= 3 || serviceData.spend < 20.0 { // Top 3 services or minimum spend
			break
		}

		recommendations = append(recommendations, FinOpsRecommendation{
			RecommendationType:    "service_optimization",
			ServiceName:           serviceData.service,
			Title:                 fmt.Sprintf("Optimize %s Spending", serviceData.service),
			Description:           fmt.Sprintf("%s represents $%.2f of your cloud spend. Implementing targeted optimization strategies can significantly reduce costs.", serviceData.service, serviceData.spend),
			BusinessJustification: fmt.Sprintf("As one of your top spending services, optimizing %s will have immediate impact on your cloud budget and improve cost efficiency.", serviceData.service),
			CurrentSpend:          serviceData.spend,
			ProjectedSavings:      serviceData.spend * 0.20, // 20% optimization potential
			ROI:                   4.0,
			PaybackPeriod:         "immediate",
			FinOpsCategory:        "optimization",
			Stakeholders:          []string{"engineering", "finance"},
			ApprovalRequired:      false,
			ImplementationPlan: ImplementationPlan{
				Phases: []ImplementationPhase{
					{
						PhaseName:      "Analysis",
						Description:    fmt.Sprintf("Deep dive analysis of %s usage patterns", serviceData.service),
						EstimatedHours: 16,
						Deliverables:   []string{"Usage analysis report", "Optimization opportunities", "Risk assessment"},
						Order:          1,
					},
					{
						PhaseName:      "Implementation",
						Description:    "Execute optimization recommendations",
						EstimatedHours: 32,
						Deliverables:   []string{"Optimized configurations", "Cost savings validation", "Monitoring setup"},
						Order:          2,
					},
				},
				TotalEstimatedHours: 48,
				RequiredSkills:      []string{fmt.Sprintf("%s expertise", serviceData.service), "Cost optimization", "Performance monitoring"},
			},
			Metrics: []RecommendationMetric{
				{
					MetricName:   "Cost Reduction",
					CurrentValue: 0.0,
					TargetValue:  20.0,
					Unit:         "percentage",
				},
			},
			Status:    "active",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
	}

	return recommendations
}

// generateRecommendationSummary creates summary statistics
func (e *RecommendationEngine) generateRecommendationSummary(recommendations []Recommendation, finopsRecommendations []FinOpsRecommendation) RecommendationSummary {
	summary := RecommendationSummary{}

	// Count recommendations by priority
	for _, rec := range recommendations {
		summary.TotalRecommendations++
		switch rec.Priority {
		case "high":
			summary.HighPriorityCount++
		case "medium":
			summary.MediumPriorityCount++
		case "low":
			summary.LowPriorityCount++
		}
		
		summary.TotalPotentialSavings += rec.PotentialSavings
		summary.AverageConfidence += rec.Confidence
		
		// Quick wins: high impact, low effort
		if rec.Priority == "high" && rec.EstimatedEffort == "low" {
			summary.QuickWins++
		}
		
		// Long term initiatives: high effort
		if rec.EstimatedEffort == "high" {
			summary.LongTermInitiatives++
		}
	}

	// Add FinOps recommendations
	for _, rec := range finopsRecommendations {
		summary.TotalPotentialSavings += rec.ProjectedSavings
	}

	// Calculate averages
	if summary.TotalRecommendations > 0 {
		summary.AverageConfidence /= float64(summary.TotalRecommendations)
		summary.AnnualizedSavings = summary.TotalPotentialSavings * (365.0 / float64(e.config.AnalysisPeriodDays))
	}

	// Count unique services analyzed
	services := make(map[string]bool)
	for _, rec := range recommendations {
		services[rec.ServiceName] = true
	}
	summary.ServicesAnalyzed = len(services)

	return summary
}

// createPriorityMatrix creates a priority matrix for recommendations
func (e *RecommendationEngine) createPriorityMatrix(recommendations []Recommendation) PriorityMatrix {
	matrix := PriorityMatrix{}

	for _, rec := range recommendations {
		recID := fmt.Sprintf("%s-%s", rec.ServiceName, rec.RecommendationType)
		
		isHighImpact := rec.Priority == "high" || rec.PotentialSavings > 25.0
		isLowEffort := rec.EstimatedEffort == "low"

		switch {
		case isHighImpact && isLowEffort:
			matrix.HighImpactLowEffort = append(matrix.HighImpactLowEffort, recID)
		case isHighImpact && !isLowEffort:
			matrix.HighImpactHighEffort = append(matrix.HighImpactHighEffort, recID)
		case !isHighImpact && isLowEffort:
			matrix.LowImpactLowEffort = append(matrix.LowImpactLowEffort, recID)
		default:
			matrix.LowImpactHighEffort = append(matrix.LowImpactHighEffort, recID)
		}
	}

	return matrix
}

// generateImplementationRoadmap creates an implementation roadmap
func (e *RecommendationEngine) generateImplementationRoadmap(recommendations []Recommendation, finopsRecommendations []FinOpsRecommendation) []RoadmapItem {
	var roadmap []RoadmapItem

	// Sort recommendations by priority and effort
	sort.Slice(recommendations, func(i, j int) bool {
		// Prioritize high priority, low effort recommendations
		iPriority := e.getPriorityScore(recommendations[i].Priority)
		jPriority := e.getPriorityScore(recommendations[j].Priority)
		
		if iPriority != jPriority {
			return iPriority > jPriority
		}
		
		iEffort := e.getEffortScore(recommendations[i].EstimatedEffort)
		jEffort := e.getEffortScore(recommendations[j].EstimatedEffort)
		
		return iEffort < jEffort
	})

	// Create quarterly roadmap
	quarters := []string{"Q1 2025", "Q2 2025", "Q3 2025", "Q4 2025"}
	recsPerQuarter := len(recommendations) / len(quarters)
	if recsPerQuarter == 0 {
		recsPerQuarter = 1
	}

	for i, quarter := range quarters {
		startIdx := i * recsPerQuarter
		endIdx := startIdx + recsPerQuarter
		if i == len(quarters)-1 {
			endIdx = len(recommendations) // Include remaining recommendations in last quarter
		}
		if startIdx >= len(recommendations) {
			break
		}
		if endIdx > len(recommendations) {
			endIdx = len(recommendations)
		}

		var recIDs []int
		estimatedSavings := 0.0
		estimatedEffort := 0

		for j := startIdx; j < endIdx; j++ {
			recIDs = append(recIDs, j+1) // Assuming 1-based IDs
			estimatedSavings += recommendations[j].PotentialSavings
			estimatedEffort += e.getEffortHours(recommendations[j].EstimatedEffort)
		}

		roadmap = append(roadmap, RoadmapItem{
			Quarter:           quarter,
			RecommendationIDs: recIDs,
			EstimatedSavings:  estimatedSavings,
			EstimatedEffort:   estimatedEffort,
			Milestones: []string{
				fmt.Sprintf("Complete %d recommendations", len(recIDs)),
				fmt.Sprintf("Achieve $%.2f in cost savings", estimatedSavings),
			},
		})
	}

	return roadmap
}

// calculateCostProjections calculates cost projections based on recommendations
func (e *RecommendationEngine) calculateCostProjections(costData []CostDataPoint, recommendations []Recommendation, finopsRecommendations []FinOpsRecommendation) CostProjections {
	// Calculate current monthly cost
	totalCost := 0.0
	for _, data := range costData {
		totalCost += data.Cost
	}
	currentMonthlyCost := totalCost * (30.0 / float64(e.config.AnalysisPeriodDays))

	// Calculate total potential savings
	totalSavings := 0.0
	savingsBreakdown := make(map[string]float64)
	
	for _, rec := range recommendations {
		monthlySavings := rec.PotentialSavings * (30.0 / float64(e.config.AnalysisPeriodDays))
		totalSavings += monthlySavings
		savingsBreakdown[rec.ServiceName] += monthlySavings
	}
	
	for _, rec := range finopsRecommendations {
		monthlySavings := rec.ProjectedSavings * (30.0 / float64(e.config.AnalysisPeriodDays))
		totalSavings += monthlySavings
		savingsBreakdown[rec.ServiceName] += monthlySavings
	}

	projectedMonthlyCost := currentMonthlyCost - totalSavings
	if projectedMonthlyCost < 0 {
		projectedMonthlyCost = 0
	}

	// Estimate implementation cost (10% of first year savings)
	implementationCost := totalSavings * 12 * 0.10

	// Calculate payback period
	paybackPeriodMonths := 0
	if totalSavings > 0 {
		paybackPeriodMonths = int(math.Ceil(implementationCost / totalSavings))
	}

	// Calculate ROI
	roi := 0.0
	if implementationCost > 0 {
		roi = ((totalSavings * 12) - implementationCost) / implementationCost * 100
	}

	return CostProjections{
		CurrentMonthlyCost:   currentMonthlyCost,
		ProjectedMonthlyCost: projectedMonthlyCost,
		MonthlySavings:       totalSavings,
		AnnualSavings:        totalSavings * 12,
		SavingsBreakdown:     savingsBreakdown,
		ImplementationCost:   implementationCost,
		PaybackPeriodMonths:  paybackPeriodMonths,
		ROI:                  roi,
		ConfidenceLevel:      0.75, // Average confidence level
	}
}

// Helper methods for roadmap generation
func (e *RecommendationEngine) getPriorityScore(priority string) int {
	switch priority {
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func (e *RecommendationEngine) getEffortScore(effort string) int {
	switch effort {
	case "low":
		return 1
	case "medium":
		return 2
	case "high":
		return 3
	default:
		return 2
	}
}

func (e *RecommendationEngine) getEffortHours(effort string) int {
	switch effort {
	case "low":
		return 8
	case "medium":
		return 24
	case "high":
		return 80
	default:
		return 24
	}
}