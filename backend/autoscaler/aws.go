package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/rds"
)

// AWSService handles AWS operations
type AWSService struct {
	ec2Client *ec2.Client
	rdsClient *rds.Client
	config    *Config
}

// NewAWSService creates a new AWS service instance
func NewAWSService(cfg *Config) (*AWSService, error) {
	// Load AWS configuration
	awsConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(cfg.AWSRegion),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	service := &AWSService{
		ec2Client: ec2.NewFromConfig(awsConfig),
		rdsClient: rds.NewFromConfig(awsConfig),
		config:    cfg,
	}

	log.Printf(" AWS service initialized for region: %s", cfg.AWSRegion)
	return service, nil
}

// TestConnection tests AWS connectivity
func (a *AWSService) TestConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test EC2 connectivity
	_, err := a.ec2Client.DescribeRegions(ctx, &ec2.DescribeRegionsInput{})
	if err != nil {
		return fmt.Errorf("failed to connect to EC2: %w", err)
	}

	// Test RDS connectivity
	_, err = a.rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		MaxRecords: aws.Int32(1),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to RDS: %w", err)
	}

	return nil
}

// GetEC2Instances retrieves EC2 instances matching the filter criteria
func (a *AWSService) GetEC2Instances(filter ResourceFilter) ([]ResourceInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Build EC2 filters
	var filters []types.Filter

	// Filter by state if specified
	if filter.State != "" {
		filters = append(filters, types.Filter{
			Name:   aws.String("instance-state-name"),
			Values: []string{filter.State},
		})
	}

	// Filter by tags
	for key, value := range filter.Tags {
		filters = append(filters, types.Filter{
			Name:   aws.String(fmt.Sprintf("tag:%s", key)),
			Values: []string{value},
		})
	}

	// Add target tags from config
	for _, tagPair := range a.config.TargetTags {
		parts := strings.Split(tagPair, ":")
		if len(parts) == 2 {
			filters = append(filters, types.Filter{
				Name:   aws.String(fmt.Sprintf("tag:%s", parts[0])),
				Values: []string{parts[1]},
			})
		}
	}

	input := &ec2.DescribeInstancesInput{
		Filters: filters,
	}

	result, err := a.ec2Client.DescribeInstances(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to describe EC2 instances: %w", err)
	}

	var resources []ResourceInfo
	for _, reservation := range result.Reservations {
		for _, instance := range reservation.Instances {
			// Skip if excluded by tags
			if a.isExcludedByTags(instance.Tags) {
				continue
			}

			resource := ResourceInfo{
				ID:           aws.ToString(instance.InstanceId),
				Name:         a.getInstanceName(instance.Tags),
				Type:         "ec2",
				State:        string(instance.State.Name),
				Region:       a.config.AWSRegion,
				Tags:         a.convertEC2Tags(instance.Tags),
				InstanceType: string(instance.InstanceType),
				HourlyCost:   a.calculateEC2HourlyCost(string(instance.InstanceType)),
				Metadata: map[string]interface{}{
					"launch_time":    instance.LaunchTime,
					"vpc_id":         aws.ToString(instance.VpcId),
					"subnet_id":      aws.ToString(instance.SubnetId),
					"security_groups": instance.SecurityGroups,
				},
			}

			resources = append(resources, resource)
		}
	}

	log.Printf(" Found %d EC2 instances matching criteria", len(resources))
	return resources, nil
}

// GetRDSInstances retrieves RDS instances matching the filter criteria
func (a *AWSService) GetRDSInstances(filter ResourceFilter) ([]ResourceInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	input := &rds.DescribeDBInstancesInput{}

	result, err := a.rdsClient.DescribeDBInstances(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to describe RDS instances: %w", err)
	}

	var resources []ResourceInfo
	for _, instance := range result.DBInstances {
		// Filter by state if specified
		if filter.State != "" && aws.ToString(instance.DBInstanceStatus) != filter.State {
			continue
		}

		// Get tags for this instance
		tags, err := a.getRDSInstanceTags(aws.ToString(instance.DBInstanceArn))
		if err != nil {
			log.Printf(" Failed to get tags for RDS instance %s: %v", aws.ToString(instance.DBInstanceIdentifier), err)
			tags = make(map[string]string)
		}

		// Skip if excluded by tags
		if a.isExcludedByTagsMap(tags) {
			continue
		}

		// Check if matches target tags
		if !a.matchesTargetTags(tags) {
			continue
		}

		resource := ResourceInfo{
			ID:           aws.ToString(instance.DBInstanceIdentifier),
			Name:         aws.ToString(instance.DBInstanceIdentifier),
			Type:         "rds",
			State:        aws.ToString(instance.DBInstanceStatus),
			Region:       a.config.AWSRegion,
			Tags:         tags,
			InstanceType: aws.ToString(instance.DBInstanceClass),
			HourlyCost:   a.calculateRDSHourlyCost(aws.ToString(instance.DBInstanceClass)),
			Metadata: map[string]interface{}{
				"engine":         aws.ToString(instance.Engine),
				"engine_version": aws.ToString(instance.EngineVersion),
				"allocated_storage": instance.AllocatedStorage,
				"multi_az":       instance.MultiAZ,
				"vpc_id":         aws.ToString(instance.DBSubnetGroup.VpcId),
			},
		}

		resources = append(resources, resource)
	}

	log.Printf(" Found %d RDS instances matching criteria", len(resources))
	return resources, nil
}

// StopEC2Instance stops an EC2 instance
func (a *AWSService) StopEC2Instance(instanceID string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	input := &ec2.StopInstancesInput{
		InstanceIds: []string{instanceID},
		DryRun:      aws.Bool(dryRun),
	}

	if dryRun {
		log.Printf(" DRY RUN: Would stop EC2 instance %s", instanceID)
		return nil
	}

	_, err := a.ec2Client.StopInstances(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to stop EC2 instance %s: %w", instanceID, err)
	}

	log.Printf(" Stopped EC2 instance: %s", instanceID)
	return nil
}

// StartEC2Instance starts an EC2 instance
func (a *AWSService) StartEC2Instance(instanceID string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	input := &ec2.StartInstancesInput{
		InstanceIds: []string{instanceID},
		DryRun:      aws.Bool(dryRun),
	}

	if dryRun {
		log.Printf(" DRY RUN: Would start EC2 instance %s", instanceID)
		return nil
	}

	_, err := a.ec2Client.StartInstances(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to start EC2 instance %s: %w", instanceID, err)
	}

	log.Printf(" Started EC2 instance: %s", instanceID)
	return nil
}

// StopRDSInstance stops an RDS instance
func (a *AWSService) StopRDSInstance(instanceID string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if dryRun {
		log.Printf(" DRY RUN: Would stop RDS instance %s", instanceID)
		return nil
	}

	input := &rds.StopDBInstanceInput{
		DBInstanceIdentifier: aws.String(instanceID),
	}

	_, err := a.rdsClient.StopDBInstance(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to stop RDS instance %s: %w", instanceID, err)
	}

	log.Printf(" Stopped RDS instance: %s", instanceID)
	return nil
}

// StartRDSInstance starts an RDS instance
func (a *AWSService) StartRDSInstance(instanceID string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if dryRun {
		log.Printf(" DRY RUN: Would start RDS instance %s", instanceID)
		return nil
	}

	input := &rds.StartDBInstanceInput{
		DBInstanceIdentifier: aws.String(instanceID),
	}

	_, err := a.rdsClient.StartDBInstance(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to start RDS instance %s: %w", instanceID, err)
	}

	log.Printf(" Started RDS instance: %s", instanceID)
	return nil
}

// CreateEC2Snapshot creates a snapshot of EC2 instance volumes
func (a *AWSService) CreateEC2Snapshot(instanceID string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if dryRun {
		log.Printf(" DRY RUN: Would create snapshot for EC2 instance %s", instanceID)
		return nil
	}

	// Get instance details to find volumes
	describeInput := &ec2.DescribeInstancesInput{
		InstanceIds: []string{instanceID},
	}

	result, err := a.ec2Client.DescribeInstances(ctx, describeInput)
	if err != nil {
		return fmt.Errorf("failed to describe instance %s: %w", instanceID, err)
	}

	if len(result.Reservations) == 0 || len(result.Reservations[0].Instances) == 0 {
		return fmt.Errorf("instance %s not found", instanceID)
	}

	instance := result.Reservations[0].Instances[0]

	// Create snapshots for each volume
	for _, blockDevice := range instance.BlockDeviceMappings {
		if blockDevice.Ebs != nil {
			volumeID := aws.ToString(blockDevice.Ebs.VolumeId)
			
			snapshotInput := &ec2.CreateSnapshotInput{
				VolumeId:    aws.String(volumeID),
				Description: aws.String(fmt.Sprintf("Automated snapshot for instance %s before shutdown", instanceID)),
			}

			_, err := a.ec2Client.CreateSnapshot(ctx, snapshotInput)
			if err != nil {
				log.Printf(" Failed to create snapshot for volume %s: %v", volumeID, err)
				continue
			}

			log.Printf("📸 Created snapshot for volume %s (instance %s)", volumeID, instanceID)
		}
	}

	return nil
}

// Helper methods

// getRDSInstanceTags retrieves tags for an RDS instance
func (a *AWSService) getRDSInstanceTags(arn string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	input := &rds.ListTagsForResourceInput{
		ResourceName: aws.String(arn),
	}

	result, err := a.rdsClient.ListTagsForResource(ctx, input)
	if err != nil {
		return nil, err
	}

	tags := make(map[string]string)
	for _, tag := range result.TagList {
		tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}

	return tags, nil
}

// isExcludedByTags checks if resource should be excluded based on tags
func (a *AWSService) isExcludedByTags(tags []types.Tag) bool {
	tagMap := a.convertEC2Tags(tags)
	return a.isExcludedByTagsMap(tagMap)
}

// isExcludedByTagsMap checks if resource should be excluded based on tag map
func (a *AWSService) isExcludedByTagsMap(tags map[string]string) bool {
	for _, excludeTag := range a.config.ExcludeTags {
		parts := strings.Split(excludeTag, ":")
		if len(parts) == 2 {
			key, value := parts[0], parts[1]
			if tagValue, exists := tags[key]; exists && tagValue == value {
				return true
			}
		}
	}
	return false
}

// matchesTargetTags checks if resource matches target tags
func (a *AWSService) matchesTargetTags(tags map[string]string) bool {
	if len(a.config.TargetTags) == 0 {
		return true // No target tags specified, match all
	}

	for _, targetTag := range a.config.TargetTags {
		parts := strings.Split(targetTag, ":")
		if len(parts) == 2 {
			key, value := parts[0], parts[1]
			if tagValue, exists := tags[key]; exists && tagValue == value {
				return true // At least one target tag matches
			}
		}
	}
	return false
}

// convertEC2Tags converts EC2 tags to map
func (a *AWSService) convertEC2Tags(tags []types.Tag) map[string]string {
	tagMap := make(map[string]string)
	for _, tag := range tags {
		tagMap[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}
	return tagMap
}

// getInstanceName extracts instance name from tags
func (a *AWSService) getInstanceName(tags []types.Tag) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == "Name" {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}

// calculateEC2HourlyCost estimates hourly cost for EC2 instance type
func (a *AWSService) calculateEC2HourlyCost(instanceType string) float64 {
	// Simplified cost calculation based on instance type
	// In a real implementation, you'd use AWS Pricing API
	
	if strings.Contains(instanceType, "nano") {
		return 0.0058
	} else if strings.Contains(instanceType, "micro") {
		return 0.0116
	} else if strings.Contains(instanceType, "small") {
		return 0.023
	} else if strings.Contains(instanceType, "medium") {
		return 0.046
	} else if strings.Contains(instanceType, "large") {
		return 0.092
	} else if strings.Contains(instanceType, "xlarge") {
		return 0.184
	}
	
	// Default fallback
	return a.config.EC2HourlyCost
}

// calculateRDSHourlyCost estimates hourly cost for RDS instance type
func (a *AWSService) calculateRDSHourlyCost(instanceType string) float64 {
	// Simplified cost calculation based on instance type
	// In a real implementation, you'd use AWS Pricing API
	
	if strings.Contains(instanceType, "micro") {
		return 0.017
	} else if strings.Contains(instanceType, "small") {
		return 0.034
	} else if strings.Contains(instanceType, "medium") {
		return 0.068
	} else if strings.Contains(instanceType, "large") {
		return 0.136
	} else if strings.Contains(instanceType, "xlarge") {
		return 0.272
	}
	
	// Default fallback
	return a.config.RDSHourlyCost
}