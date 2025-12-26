package main

import (
	"fmt"
	"log"
	"time"
	"github.com/google/uuid"
)

// AutomationEngine handles automation logic and execution
type AutomationEngine struct {
	config    *Config
	db        *DatabaseService
	aws       *AWSService
}

// NewAutomationEngine creates a new automation engine
func NewAutomationEngine(config *Config, db *DatabaseService, aws *AWSService) *AutomationEngine {
	return &AutomationEngine{
		config: config,
		db:     db,
		aws:    aws,
	}
}

// ExecuteShutdownJob executes a shutdown automation job
func (e *AutomationEngine) ExecuteShutdownJob() (*ActionResponse, error) {
	log.Println("🌙 Starting night-time shutdown automation...")

	jobID := uuid.New().String()
	
	// Create automation job
	job := AutomationJob{
		ID:          jobID,
		JobType:     "shutdown",
		Status:      "running",
		Environment: e.config.Environment,
		DryRun:      e.config.DryRun,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := e.db.CreateAutomationJob(job); err != nil {
		return nil, fmt.Errorf("failed to create automation job: %w", err)
	}

	// Get resources to shutdown
	resources, err := e.getTargetResources("running")
	if err != nil {
		e.updateJobStatus(jobID, "failed", fmt.Sprintf("Failed to get target resources: %v", err))
		return nil, fmt.Errorf("failed to get target resources: %w", err)
	}

	if len(resources) == 0 {
		log.Println("ℹ No resources found for shutdown")
		e.updateJobStatus(jobID, "completed", "No resources found for shutdown")
		return &ActionResponse{
			JobID:             jobID,
			Status:            "completed",
			ResourcesTargeted: 0,
			Actions:           []AutomationAction{},
			EstimatedSavings:  0,
			Message:           "No resources found for shutdown",
		}, nil
	}

	// Limit resources per run for safety
	if len(resources) > e.config.MaxResourcesPerRun {
		log.Printf(" Limiting resources from %d to %d for safety", len(resources), e.config.MaxResourcesPerRun)
		resources = resources[:e.config.MaxResourcesPerRun]
	}

	log.Printf(" Targeting %d resources for shutdown", len(resources))

	// Update job with target count
	e.db.UpdateAutomationJob(jobID, map[string]interface{}{
		"resources_targeted": len(resources),
	})

	// Execute shutdown actions
	actions, totalSavings := e.executeShutdownActions(resources)

	// Update job completion
	successfulActions := 0
	failedActions := 0
	for _, action := range actions {
		if action.Success {
			successfulActions++
		} else {
			failedActions++
		}
	}

	e.db.UpdateAutomationJob(jobID, map[string]interface{}{
		"status":                   "completed",
		"resources_processed":      len(actions),
		"successful_actions":       successfulActions,
		"failed_actions":           failedActions,
		"total_estimated_savings":  totalSavings,
		"execution_end_time":       time.Now(),
	})

	// Generate response
	response := &ActionResponse{
		JobID:             jobID,
		Status:            "completed",
		ResourcesTargeted: len(resources),
		Actions:           actions,
		EstimatedSavings:  totalSavings,
		Message:           fmt.Sprintf("Shutdown job completed: %d successful, %d failed", successfulActions, failedActions),
	}

	if failedActions > 0 {
		response.Warnings = []string{fmt.Sprintf("%d actions failed", failedActions)}
	}

	log.Printf(" Shutdown job completed: %d resources processed, $%.2f estimated daily savings", 
		len(actions), totalSavings)

	return response, nil
}

// ExecuteStartupJob executes a startup automation job
func (e *AutomationEngine) ExecuteStartupJob() (*ActionResponse, error) {
	log.Println("🌅 Starting morning startup automation...")

	jobID := uuid.New().String()
	
	// Create automation job
	job := AutomationJob{
		ID:          jobID,
		JobType:     "startup",
		Status:      "running",
		Environment: e.config.Environment,
		DryRun:      e.config.DryRun,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := e.db.CreateAutomationJob(job); err != nil {
		return nil, fmt.Errorf("failed to create automation job: %w", err)
	}

	// Get resources to startup (stopped resources)
	resources, err := e.getTargetResources("stopped")
	if err != nil {
		e.updateJobStatus(jobID, "failed", fmt.Sprintf("Failed to get target resources: %v", err))
		return nil, fmt.Errorf("failed to get target resources: %w", err)
	}

	if len(resources) == 0 {
		log.Println("ℹ No resources found for startup")
		e.updateJobStatus(jobID, "completed", "No resources found for startup")
		return &ActionResponse{
			JobID:             jobID,
			Status:            "completed",
			ResourcesTargeted: 0,
			Actions:           []AutomationAction{},
			EstimatedSavings:  0,
			Message:           "No resources found for startup",
		}, nil
	}

	// Limit resources per run for safety
	if len(resources) > e.config.MaxResourcesPerRun {
		resources = resources[:e.config.MaxResourcesPerRun]
	}

	log.Printf(" Targeting %d resources for startup", len(resources))

	// Update job with target count
	e.db.UpdateAutomationJob(jobID, map[string]interface{}{
		"resources_targeted": len(resources),
	})

	// Execute startup actions
	actions, _ := e.executeStartupActions(resources)

	// Update job completion
	successfulActions := 0
	failedActions := 0
	for _, action := range actions {
		if action.Success {
			successfulActions++
		} else {
			failedActions++
		}
	}

	e.db.UpdateAutomationJob(jobID, map[string]interface{}{
		"status":              "completed",
		"resources_processed": len(actions),
		"successful_actions":  successfulActions,
		"failed_actions":      failedActions,
		"execution_end_time":  time.Now(),
	})

	response := &ActionResponse{
		JobID:             jobID,
		Status:            "completed",
		ResourcesTargeted: len(resources),
		Actions:           actions,
		EstimatedSavings:  0, // Startup doesn't save money
		Message:           fmt.Sprintf("Startup job completed: %d successful, %d failed", successfulActions, failedActions),
	}

	log.Printf(" Startup job completed: %d resources processed", len(actions))

	return response, nil
}

// getTargetResources gets resources that match the automation criteria
func (e *AutomationEngine) getTargetResources(state string) ([]ResourceInfo, error) {
	var allResources []ResourceInfo

	filter := ResourceFilter{
		Environment: e.config.Environment,
		State:       state,
		Tags:        make(map[string]string),
		ExcludeTags: make(map[string]string),
	}

	// Get EC2 instances if enabled
	if e.isResourceTypeEnabled("ec2") {
		ec2Resources, err := e.aws.GetEC2Instances(filter)
		if err != nil {
			log.Printf(" Failed to get EC2 instances: %v", err)
		} else {
			allResources = append(allResources, ec2Resources...)
		}
	}

	// Get RDS instances if enabled
	if e.isResourceTypeEnabled("rds") {
		// For RDS, map states appropriately
		rdsState := state
		if state == "running" {
			rdsState = "available"
		} else if state == "stopped" {
			rdsState = "stopped"
		}
		
		filter.State = rdsState
		rdsResources, err := e.aws.GetRDSInstances(filter)
		if err != nil {
			log.Printf(" Failed to get RDS instances: %v", err)
		} else {
			allResources = append(allResources, rdsResources...)
		}
	}

	log.Printf(" Found %d total resources in state '%s'", len(allResources), state)
	return allResources, nil
}

// executeShutdownActions executes shutdown actions on resources
func (e *AutomationEngine) executeShutdownActions(resources []ResourceInfo) ([]AutomationAction, float64) {
	var actions []AutomationAction
	totalSavings := 0.0

	for _, resource := range resources {
		action := AutomationAction{
			ActionType:       "shutdown",
			ResourceType:     resource.Type,
			ResourceID:       resource.ID,
			ResourceName:     resource.Name,
			PreviousState:    resource.State,
			NewState:         "stopping",
			EstimatedSavings: resource.HourlyCost * e.config.GetShutdownHours(),
			ExecutionTime:    time.Now(),
			DryRun:           e.config.DryRun,
			Tags:             e.convertTagsToSlice(resource.Tags),
			Metadata:         resource.Metadata,
			CreatedAt:        time.Now(),
		}

		// Create backup if configured
		if e.config.BackupBeforeShutdown && !e.config.DryRun {
			if resource.Type == "ec2" {
				if err := e.aws.CreateEC2Snapshot(resource.ID, e.config.DryRun); err != nil {
					log.Printf(" Failed to create snapshot for %s: %v", resource.ID, err)
					action.Metadata["snapshot_error"] = err.Error()
				} else {
					action.Metadata["snapshot_created"] = true
				}
			}
		}

		// Execute shutdown
		var err error
		switch resource.Type {
		case "ec2":
			err = e.aws.StopEC2Instance(resource.ID, e.config.DryRun)
		case "rds":
			err = e.aws.StopRDSInstance(resource.ID, e.config.DryRun)
		default:
			err = fmt.Errorf("unsupported resource type: %s", resource.Type)
		}

		if err != nil {
			action.Success = false
			action.ErrorMessage = err.Error()
			action.NewState = resource.State // Keep original state
			log.Printf(" Failed to shutdown %s %s: %v", resource.Type, resource.ID, err)
		} else {
			action.Success = true
			if resource.Type == "ec2" {
				action.NewState = "stopped"
			} else if resource.Type == "rds" {
				action.NewState = "stopped"
			}
			totalSavings += action.EstimatedSavings
			log.Printf(" Successfully shutdown %s %s (estimated daily savings: $%.2f)", 
				resource.Type, resource.ID, action.EstimatedSavings)
		}

		// Store action in database
		if err := e.db.InsertAutomationAction(action); err != nil {
			log.Printf(" Failed to store automation action: %v", err)
		}

		actions = append(actions, action)
	}

	return actions, totalSavings
}

// executeStartupActions executes startup actions on resources
func (e *AutomationEngine) executeStartupActions(resources []ResourceInfo) ([]AutomationAction, float64) {
	var actions []AutomationAction

	for _, resource := range resources {
		action := AutomationAction{
			ActionType:       "startup",
			ResourceType:     resource.Type,
			ResourceID:       resource.ID,
			ResourceName:     resource.Name,
			PreviousState:    resource.State,
			NewState:         "starting",
			EstimatedSavings: 0, // Startup doesn't save money
			ExecutionTime:    time.Now(),
			DryRun:           e.config.DryRun,
			Tags:             e.convertTagsToSlice(resource.Tags),
			Metadata:         resource.Metadata,
			CreatedAt:        time.Now(),
		}

		// Execute startup
		var err error
		switch resource.Type {
		case "ec2":
			err = e.aws.StartEC2Instance(resource.ID, e.config.DryRun)
		case "rds":
			err = e.aws.StartRDSInstance(resource.ID, e.config.DryRun)
		default:
			err = fmt.Errorf("unsupported resource type: %s", resource.Type)
		}

		if err != nil {
			action.Success = false
			action.ErrorMessage = err.Error()
			action.NewState = resource.State // Keep original state
			log.Printf(" Failed to startup %s %s: %v", resource.Type, resource.ID, err)
		} else {
			action.Success = true
			if resource.Type == "ec2" {
				action.NewState = "running"
			} else if resource.Type == "rds" {
				action.NewState = "available"
			}
			log.Printf(" Successfully started %s %s", resource.Type, resource.ID)
		}

		// Store action in database
		if err := e.db.InsertAutomationAction(action); err != nil {
			log.Printf(" Failed to store automation action: %v", err)
		}

		actions = append(actions, action)
	}

	return actions, 0
}

// ExecuteManualAction executes a manual automation action
func (e *AutomationEngine) ExecuteManualAction(request ActionRequest) (*ActionResponse, error) {
	log.Printf("🔧 Executing manual %s action for %s resources", request.ActionType, request.ResourceType)

	jobID := uuid.New().String()
	
	// Create automation job
	job := AutomationJob{
		ID:          jobID,
		JobType:     request.ActionType,
		Status:      "running",
		Environment: request.Environment,
		DryRun:      request.DryRun,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := e.db.CreateAutomationJob(job); err != nil {
		return nil, fmt.Errorf("failed to create automation job: %w", err)
	}

	var resources []ResourceInfo
	var err error

	// Get target resources
	if len(request.ResourceIDs) > 0 {
		// Specific resource IDs provided
		resources, err = e.getResourcesByIDs(request.ResourceIDs, request.ResourceType)
	} else {
		// Use filter to find resources
		resources, err = e.getResourcesByFilter(request.Filter)
	}

	if err != nil {
		e.updateJobStatus(jobID, "failed", fmt.Sprintf("Failed to get target resources: %v", err))
		return nil, fmt.Errorf("failed to get target resources: %w", err)
	}

	if len(resources) == 0 {
		e.updateJobStatus(jobID, "completed", "No resources found matching criteria")
		return &ActionResponse{
			JobID:             jobID,
			Status:            "completed",
			ResourcesTargeted: 0,
			Actions:           []AutomationAction{},
			EstimatedSavings:  0,
			Message:           "No resources found matching criteria",
		}, nil
	}

	// Execute actions based on type
	var actions []AutomationAction
	var totalSavings float64

	switch request.ActionType {
	case "shutdown":
		actions, totalSavings = e.executeShutdownActions(resources)
	case "startup":
		actions, totalSavings = e.executeStartupActions(resources)
	default:
		e.updateJobStatus(jobID, "failed", fmt.Sprintf("Unsupported action type: %s", request.ActionType))
		return nil, fmt.Errorf("unsupported action type: %s", request.ActionType)
	}

	// Update job completion
	successfulActions := 0
	failedActions := 0
	for _, action := range actions {
		if action.Success {
			successfulActions++
		} else {
			failedActions++
		}
	}

	e.db.UpdateAutomationJob(jobID, map[string]interface{}{
		"status":                   "completed",
		"resources_targeted":       len(resources),
		"resources_processed":      len(actions),
		"successful_actions":       successfulActions,
		"failed_actions":           failedActions,
		"total_estimated_savings":  totalSavings,
		"execution_end_time":       time.Now(),
	})

	response := &ActionResponse{
		JobID:             jobID,
		Status:            "completed",
		ResourcesTargeted: len(resources),
		Actions:           actions,
		EstimatedSavings:  totalSavings,
		Message:           fmt.Sprintf("Manual %s completed: %d successful, %d failed", request.ActionType, successfulActions, failedActions),
	}

	log.Printf(" Manual %s completed: %d resources processed", request.ActionType, len(actions))

	return response, nil
}

// Helper methods

// updateJobStatus updates the status of an automation job
func (e *AutomationEngine) updateJobStatus(jobID, status, errorMessage string) {
	updates := map[string]interface{}{
		"status": status,
	}
	
	if errorMessage != "" {
		updates["error_message"] = errorMessage
	}
	
	if status == "completed" || status == "failed" {
		updates["execution_end_time"] = time.Now()
	}

	if err := e.db.UpdateAutomationJob(jobID, updates); err != nil {
		log.Printf(" Failed to update job status: %v", err)
	}
}

// isResourceTypeEnabled checks if a resource type is enabled for automation
func (e *AutomationEngine) isResourceTypeEnabled(resourceType string) bool {
	for _, enabled := range e.config.ResourceTypes {
		if enabled == resourceType {
			return true
		}
	}
	return false
}

// convertTagsToSlice converts tag map to slice for storage
func (e *AutomationEngine) convertTagsToSlice(tags map[string]string) []string {
	var tagSlice []string
	for key, value := range tags {
		tagSlice = append(tagSlice, fmt.Sprintf("%s:%s", key, value))
	}
	return tagSlice
}

// getResourcesByIDs gets specific resources by their IDs
func (e *AutomationEngine) getResourcesByIDs(resourceIDs []string, resourceType string) ([]ResourceInfo, error) {
	var resources []ResourceInfo

	for _, resourceID := range resourceIDs {
		// This is a simplified implementation
		// In a real system, you'd query AWS for specific resource details
		resource := ResourceInfo{
			ID:   resourceID,
			Type: resourceType,
			Name: resourceID, // Simplified
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

// getResourcesByFilter gets resources matching a filter
func (e *AutomationEngine) getResourcesByFilter(filter ResourceFilter) ([]ResourceInfo, error) {
	var allResources []ResourceInfo

	// Get EC2 instances if requested
	if filter.ResourceType == "ec2" || filter.ResourceType == "all" {
		ec2Resources, err := e.aws.GetEC2Instances(filter)
		if err != nil {
			return nil, fmt.Errorf("failed to get EC2 instances: %w", err)
		}
		allResources = append(allResources, ec2Resources...)
	}

	// Get RDS instances if requested
	if filter.ResourceType == "rds" || filter.ResourceType == "all" {
		rdsResources, err := e.aws.GetRDSInstances(filter)
		if err != nil {
			return nil, fmt.Errorf("failed to get RDS instances: %w", err)
		}
		allResources = append(allResources, rdsResources...)
	}

	return allResources, nil
}