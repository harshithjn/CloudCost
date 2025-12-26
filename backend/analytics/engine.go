package main

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"
)

// AnalyticsEngine handles cost analysis and spike detection
type AnalyticsEngine struct {
	db     *DatabaseService
	config *Config
}

// NewAnalyticsEngine creates a new analytics engine
func NewAnalyticsEngine(db *DatabaseService, config *Config) *AnalyticsEngine {
	return &AnalyticsEngine{
		db:     db,
		config: config,
	}
}

// RunAnalysis performs comprehensive cost analysis
func (e *AnalyticsEngine) RunAnalysis() (*AnalyticsReport, error) {
	log.Println(" Starting comprehensive cost analysis...")

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -e.config.TrendAnalysisDays)

	// Get cost data
	costData, err := e.db.GetDailyCostData(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get cost data: %w", err)
	}

	if len(costData) == 0 {
		log.Println(" No cost data found for analysis")
		return &AnalyticsReport{
			GeneratedAt:    time.Now(),
			AnalysisPeriod: fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
			Summary:        AnalyticsSummary{},
		}, nil
	}

	log.Printf(" Analyzing %d cost records", len(costData))

	// Detect cost spikes
	spikes, err := e.detectCostSpikes(costData)
	if err != nil {
		log.Printf(" Failed to detect cost spikes: %v", err)
		spikes = []CostSpike{}
	}

	// Analyze service trends
	trends, err := e.analyzeServiceTrends(costData)
	if err != nil {
		log.Printf(" Failed to analyze service trends: %v", err)
		trends = []ServiceTrend{}
	}

	// Generate service insights
	insights := e.generateServiceInsights(costData, spikes, trends)

	// Find optimization opportunities
	opportunities, err := e.findOptimizationOpportunities(costData)
	if err != nil {
		log.Printf(" Failed to find optimization opportunities: %v", err)
		opportunities = []CostOptimizationOpportunity{}
	}

	// Generate summary
	summary := e.generateSummary(costData, spikes, trends, opportunities)

	// Generate recommendations
	recommendations := e.generateRecommendations(spikes, trends, opportunities)

	report := &AnalyticsReport{
		GeneratedAt:               time.Now(),
		AnalysisPeriod:           fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
		Summary:                  summary,
		CostSpikes:               spikes,
		ServiceTrends:            trends,
		ServiceInsights:          insights,
		OptimizationOpportunities: opportunities,
		Recommendations:          recommendations,
	}

	log.Printf(" Analysis complete: %d spikes, %d trends, %d opportunities", 
		len(spikes), len(trends), len(opportunities))

	return report, nil
}

// detectCostSpikes identifies unusual cost increases
func (e *AnalyticsEngine) detectCostSpikes(costData []DailyCostData) ([]CostSpike, error) {
	log.Println("🚨 Detecting cost spikes...")

	// Group data by service
	serviceData := make(map[string][]DailyCostData)
	for _, data := range costData {
		serviceData[data.ServiceName] = append(serviceData[data.ServiceName], data)
	}

	var spikes []CostSpike

	for serviceName, data := range serviceData {
		// Sort by date
		sort.Slice(data, func(i, j int) bool {
			return data[i].Date.Before(data[j].Date)
		})

		// Detect spikes for this service
		serviceSpikes := e.detectServiceSpikes(serviceName, data)
		spikes = append(spikes, serviceSpikes...)
	}

	// Store spikes in database
	for _, spike := range spikes {
		if err := e.db.InsertCostSpike(spike); err != nil {
			log.Printf(" Failed to store spike for %s: %v", spike.ServiceName, err)
		}
	}

	log.Printf("🚨 Detected %d cost spikes", len(spikes))
	return spikes, nil
}

// detectServiceSpikes detects spikes for a specific service
func (e *AnalyticsEngine) detectServiceSpikes(serviceName string, data []DailyCostData) []CostSpike {
	var spikes []CostSpike

	if len(data) < e.config.SpikeDetectionWindow+1 {
		return spikes // Not enough data
	}

	for i := e.config.SpikeDetectionWindow; i < len(data); i++ {
		current := data[i]
		
		// Skip if cost is too low
		if current.Cost < e.config.MinSpikeAmount {
			continue
		}

		// Calculate baseline from previous days
		baseline := e.calculateBaseline(data[i-e.config.SpikeDetectionWindow:i])
		
		if baseline <= 0 {
			continue
		}

		// Check for spike
		multiplier := current.Cost / baseline
		if multiplier >= e.config.SpikeThresholdMultiplier {
			severity := e.calculateSpikeSeverity(multiplier)
			reason := e.generateSpikeReason(current, baseline, multiplier)

			spike := CostSpike{
				DetectedDate:    current.Date,
				ServiceName:     serviceName,
				SpikeCost:       current.Cost,
				BaselineCost:    baseline,
				SpikeMultiplier: multiplier,
				SpikeReason:     reason,
				Severity:        severity,
				Status:          "detected",
				CreatedAt:       time.Now(),
			}

			spikes = append(spikes, spike)
		}
	}

	return spikes
}

// calculateBaseline calculates the baseline cost from historical data
func (e *AnalyticsEngine) calculateBaseline(data []DailyCostData) float64 {
	if len(data) == 0 {
		return 0
	}

	// Use median to avoid outliers affecting baseline
	costs := make([]float64, len(data))
	for i, d := range data {
		costs[i] = d.Cost
	}

	sort.Float64s(costs)
	
	if len(costs)%2 == 0 {
		return (costs[len(costs)/2-1] + costs[len(costs)/2]) / 2
	}
	return costs[len(costs)/2]
}

// calculateSpikeSeverity determines spike severity based on multiplier
func (e *AnalyticsEngine) calculateSpikeSeverity(multiplier float64) string {
	switch {
	case multiplier >= 5.0:
		return "critical"
	case multiplier >= 3.0:
		return "high"
	case multiplier >= 2.0:
		return "medium"
	default:
		return "low"
	}
}

// generateSpikeReason generates a human-readable reason for the spike
func (e *AnalyticsEngine) generateSpikeReason(current DailyCostData, baseline, multiplier float64) string {
	increase := current.Cost - baseline
	percentIncrease := ((current.Cost - baseline) / baseline) * 100

	return fmt.Sprintf("Cost increased by $%.2f (%.1f%%) from baseline of $%.2f on %s",
		increase, percentIncrease, baseline, current.Date.Format("2006-01-02"))
}

// analyzeServiceTrends analyzes cost trends for each service
func (e *AnalyticsEngine) analyzeServiceTrends(costData []DailyCostData) ([]ServiceTrend, error) {
	log.Println(" Analyzing service trends...")

	// Group data by service and week
	serviceWeekData := make(map[string]map[time.Time][]DailyCostData)
	
	for _, data := range costData {
		// Get start of week (Monday)
		weekStart := e.getWeekStart(data.Date)
		
		if serviceWeekData[data.ServiceName] == nil {
			serviceWeekData[data.ServiceName] = make(map[time.Time][]DailyCostData)
		}
		
		serviceWeekData[data.ServiceName][weekStart] = append(
			serviceWeekData[data.ServiceName][weekStart], data)
	}

	var trends []ServiceTrend

	for serviceName, weekData := range serviceWeekData {
		// Sort weeks
		var weeks []time.Time
		for week := range weekData {
			weeks = append(weeks, week)
		}
		sort.Slice(weeks, func(i, j int) bool {
			return weeks[i].Before(weeks[j])
		})

		// Calculate trends for each week
		for i, week := range weeks {
			weekCosts := weekData[week]
			totalCost := 0.0
			for _, cost := range weekCosts {
				totalCost += cost.Cost
			}
			
			avgDailyCost := totalCost / float64(len(weekCosts))
			
			// Calculate change from previous week
			var changePercent float64
			var direction string
			
			if i > 0 {
				prevWeekCosts := weekData[weeks[i-1]]
				prevTotalCost := 0.0
				for _, cost := range prevWeekCosts {
					prevTotalCost += cost.Cost
				}
				
				if prevTotalCost > 0 {
					changePercent = ((totalCost - prevTotalCost) / prevTotalCost) * 100
					direction = e.getTrendDirection(changePercent)
				}
			}

			trend := ServiceTrend{
				ServiceName:       serviceName,
				WeekStartDate:     week,
				TotalCost:         totalCost,
				AvgDailyCost:      avgDailyCost,
				CostChangePercent: changePercent,
				TrendDirection:    direction,
				CreatedAt:         time.Now(),
			}

			trends = append(trends, trend)
			
			// Store in database
			if err := e.db.InsertServiceTrend(trend); err != nil {
				log.Printf(" Failed to store trend for %s: %v", serviceName, err)
			}
		}
	}

	log.Printf(" Analyzed %d service trends", len(trends))
	return trends, nil
}

// getWeekStart returns the start of the week (Monday) for a given date
func (e *AnalyticsEngine) getWeekStart(date time.Time) time.Time {
	// Get Monday of the week
	weekday := date.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	return date.AddDate(0, 0, -int(weekday-time.Monday))
}

// getTrendDirection determines trend direction based on change percentage
func (e *AnalyticsEngine) getTrendDirection(changePercent float64) string {
	switch {
	case changePercent > 10:
		return "increasing"
	case changePercent < -10:
		return "decreasing"
	default:
		return "stable"
	}
}

// generateServiceInsights creates insights for each service
func (e *AnalyticsEngine) generateServiceInsights(costData []DailyCostData, spikes []CostSpike, trends []ServiceTrend) []ServiceInsight {
	log.Println(" Generating service insights...")

	// Group data by service
	serviceData := make(map[string][]DailyCostData)
	for _, data := range costData {
		serviceData[data.ServiceName] = append(serviceData[data.ServiceName], data)
	}

	// Group spikes by service
	serviceSpikes := make(map[string][]CostSpike)
	for _, spike := range spikes {
		serviceSpikes[spike.ServiceName] = append(serviceSpikes[spike.ServiceName], spike)
	}

	var insights []ServiceInsight

	for serviceName, data := range serviceData {
		insight := e.generateServiceInsight(serviceName, data, serviceSpikes[serviceName])
		insights = append(insights, insight)
	}

	log.Printf(" Generated %d service insights", len(insights))
	return insights
}

// generateServiceInsight creates insight for a specific service
func (e *AnalyticsEngine) generateServiceInsight(serviceName string, data []DailyCostData, spikes []CostSpike) ServiceInsight {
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

	// Calculate variability (coefficient of variation)
	variance := 0.0
	for _, cost := range costs {
		variance += math.Pow(cost-avgCost, 2)
	}
	stdDev := math.Sqrt(variance / float64(len(costs)))
	variability := stdDev / avgCost

	// Determine trend
	trendDirection := "stable"
	trendPercentage := 0.0
	if len(data) >= 7 {
		// Compare first and last week
		firstWeek := data[:7]
		lastWeek := data[len(data)-7:]
		
		firstWeekAvg := 0.0
		lastWeekAvg := 0.0
		
		for _, d := range firstWeek {
			firstWeekAvg += d.Cost
		}
		firstWeekAvg /= float64(len(firstWeek))
		
		for _, d := range lastWeek {
			lastWeekAvg += d.Cost
		}
		lastWeekAvg /= float64(len(lastWeek))
		
		if firstWeekAvg > 0 {
			trendPercentage = ((lastWeekAvg - firstWeekAvg) / firstWeekAvg) * 100
			trendDirection = e.getTrendDirection(trendPercentage)
		}
	}

	// Find last spike date
	var lastSpikeDate *time.Time
	if len(spikes) > 0 {
		latest := spikes[0].DetectedDate
		for _, spike := range spikes {
			if spike.DetectedDate.After(latest) {
				latest = spike.DetectedDate
			}
		}
		lastSpikeDate = &latest
	}

	// Generate recommendations
	recommendations := e.generateServiceRecommendations(serviceName, totalCost, variability, len(spikes), trendDirection)

	return ServiceInsight{
		ServiceName:        serviceName,
		TotalCost:          totalCost,
		AvgDailyCost:       avgCost,
		CostTrend:          trendDirection,
		TrendPercentage:    trendPercentage,
		DaysAnalyzed:       len(data),
		SpikeCount:         len(spikes),
		LastSpikeDate:      lastSpikeDate,
		HighestDailyCost:   maxCost,
		LowestDailyCost:    minCost,
		CostVariability:    variability,
		RecommendedActions: recommendations,
	}
}

// generateServiceRecommendations generates recommendations for a service
func (e *AnalyticsEngine) generateServiceRecommendations(serviceName string, totalCost, variability float64, spikeCount int, trend string) []string {
	var recommendations []string

	// High variability recommendations
	if variability > 0.5 {
		recommendations = append(recommendations, "High cost variability detected - consider implementing cost monitoring alerts")
	}

	// Spike-based recommendations
	if spikeCount > 2 {
		recommendations = append(recommendations, "Multiple cost spikes detected - review resource scaling policies")
	}

	// Trend-based recommendations
	if trend == "increasing" {
		recommendations = append(recommendations, "Increasing cost trend - investigate resource usage patterns")
	}

	// Service-specific recommendations
	switch serviceName {
	case "AmazonEC2":
		if totalCost > 50 {
			recommendations = append(recommendations, "Consider using Reserved Instances or Spot Instances for cost optimization")
		}
	case "AmazonS3":
		recommendations = append(recommendations, "Review storage classes and lifecycle policies for cost optimization")
	case "AmazonRDS":
		if variability > 0.3 {
			recommendations = append(recommendations, "Consider RDS Reserved Instances for predictable workloads")
		}
	case "AmazonElastiCache":
		recommendations = append(recommendations, "Monitor cache hit rates and consider right-sizing instances")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Cost patterns appear normal - continue monitoring")
	}

	return recommendations
}

// findOptimizationOpportunities identifies potential cost savings
func (e *AnalyticsEngine) findOptimizationOpportunities(costData []DailyCostData) ([]CostOptimizationOpportunity, error) {
	log.Println(" Finding optimization opportunities...")

	// Group by service
	serviceData := make(map[string][]DailyCostData)
	for _, data := range costData {
		serviceData[data.ServiceName] = append(serviceData[data.ServiceName], data)
	}

	var opportunities []CostOptimizationOpportunity

	for serviceName, data := range serviceData {
		serviceOpportunities := e.findServiceOptimizations(serviceName, data)
		opportunities = append(opportunities, serviceOpportunities...)
	}

	// Store opportunities in database
	for _, opp := range opportunities {
		if err := e.db.InsertOptimizationOpportunity(opp); err != nil {
			log.Printf(" Failed to store opportunity for %s: %v", opp.ServiceName, err)
		}
	}

	log.Printf(" Found %d optimization opportunities", len(opportunities))
	return opportunities, nil
}

// findServiceOptimizations finds optimization opportunities for a specific service
func (e *AnalyticsEngine) findServiceOptimizations(serviceName string, data []DailyCostData) []CostOptimizationOpportunity {
	var opportunities []CostOptimizationOpportunity

	if len(data) < 7 {
		return opportunities // Need at least a week of data
	}

	totalCost := 0.0
	for _, d := range data {
		totalCost += d.Cost
	}
	avgDailyCost := totalCost / float64(len(data))

	// Low utilization opportunity
	if avgDailyCost > 5.0 {
		// Check for consistently low usage (simplified heuristic)
		lowUsageDays := 0
		for _, d := range data {
			if d.Cost < avgDailyCost*0.3 {
				lowUsageDays++
			}
		}

		if lowUsageDays > len(data)/2 {
			potentialSavings := avgDailyCost * 0.3 * float64(len(data))
			opportunities = append(opportunities, CostOptimizationOpportunity{
				ServiceName:         serviceName,
				OpportunityType:     "underutilized",
				CurrentCost:         totalCost,
				PotentialSavings:    potentialSavings,
				SavingsPercent:      (potentialSavings / totalCost) * 100,
				Confidence:          0.7,
				Description:         fmt.Sprintf("Service shows low utilization patterns with %d low-usage days out of %d", lowUsageDays, len(data)),
				RecommendedAction:   "Consider right-sizing resources or implementing auto-scaling",
				ImplementationRisk:  "medium",
				EstimatedEffort:     "medium",
				CreatedAt:           time.Now(),
			})
		}
	}

	// Service-specific opportunities
	switch serviceName {
	case "AmazonEC2":
		if totalCost > 100 {
			opportunities = append(opportunities, CostOptimizationOpportunity{
				ServiceName:         serviceName,
				OpportunityType:     "reserved_instances",
				CurrentCost:         totalCost,
				PotentialSavings:    totalCost * 0.3,
				SavingsPercent:      30,
				Confidence:          0.8,
				Description:         "High EC2 costs detected - Reserved Instances could provide significant savings",
				RecommendedAction:   "Purchase Reserved Instances for predictable workloads",
				ImplementationRisk:  "low",
				EstimatedEffort:     "low",
				CreatedAt:           time.Now(),
			})
		}
	case "AmazonS3":
		if totalCost > 20 {
			opportunities = append(opportunities, CostOptimizationOpportunity{
				ServiceName:         serviceName,
				OpportunityType:     "storage_optimization",
				CurrentCost:         totalCost,
				PotentialSavings:    totalCost * 0.2,
				SavingsPercent:      20,
				Confidence:          0.6,
				Description:         "S3 costs could be optimized through storage class transitions",
				RecommendedAction:   "Implement lifecycle policies to transition to cheaper storage classes",
				ImplementationRisk:  "low",
				EstimatedEffort:     "low",
				CreatedAt:           time.Now(),
			})
		}
	}

	return opportunities
}

// generateSummary creates analysis summary
func (e *AnalyticsEngine) generateSummary(costData []DailyCostData, spikes []CostSpike, trends []ServiceTrend, opportunities []CostOptimizationOpportunity) AnalyticsSummary {
	totalCost := 0.0
	services := make(map[string]bool)
	
	for _, data := range costData {
		totalCost += data.Cost
		services[data.ServiceName] = true
	}

	potentialSavings := 0.0
	for _, opp := range opportunities {
		potentialSavings += opp.PotentialSavings
	}

	// Calculate cost efficiency score (simplified)
	efficiencyScore := 100.0
	if len(spikes) > 0 {
		efficiencyScore -= float64(len(spikes)) * 5
	}
	if potentialSavings > 0 {
		efficiencyScore -= (potentialSavings / totalCost) * 50
	}
	if efficiencyScore < 0 {
		efficiencyScore = 0
	}

	return AnalyticsSummary{
		TotalCost:                 totalCost,
		ServicesAnalyzed:          len(services),
		SpikesDetected:            len(spikes),
		TrendsIdentified:          len(trends),
		OptimizationOpportunities: len(opportunities),
		PotentialSavings:          potentialSavings,
		CostEfficiencyScore:       efficiencyScore,
	}
}

// generateRecommendations creates high-level recommendations
func (e *AnalyticsEngine) generateRecommendations(spikes []CostSpike, trends []ServiceTrend, opportunities []CostOptimizationOpportunity) []string {
	var recommendations []string

	if len(spikes) > 0 {
		recommendations = append(recommendations, "Set up cost alerts to detect future spikes early")
	}

	if len(opportunities) > 0 {
		recommendations = append(recommendations, "Implement identified cost optimization opportunities")
	}

	increasingTrends := 0
	for _, trend := range trends {
		if trend.TrendDirection == "increasing" {
			increasingTrends++
		}
	}

	if increasingTrends > len(trends)/2 {
		recommendations = append(recommendations, "Multiple services showing increasing cost trends - review resource scaling policies")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Cost patterns appear healthy - continue regular monitoring")
	}

	return recommendations
}