package main

import (
    "context"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ProviderMeta holds the provider configuration
type ProviderMeta struct {
    S3Client *s3.Client
    Region   string
}

// Provider returns a new schema.Provider for the example Terraform provider.
// It configures the provider with a region schema attribute that can be set
// via the "region" configuration or the AWS_REGION environment variable,
// defaulting to "us-east-1". The provider supports the example_s3_bucket resource
// and uses configureProvider to initialize the provider client.
// Provider returns a new Terraform provider schema for the example provider.

//
// Schema: Defines the configuration parameters that users must or can provide when
// configuring the provider in their Terraform configuration. In this case, it accepts
// a "region" parameter which can be set via configuration or the AWS_REGION environment
// variable, defaulting to "us-east-1".
//
// ResourcesMap: Maps resource type names to their corresponding resource schemas.
// This defines which resources are available for users to manage through this provider.
// For example, "example_s3_bucket" maps to the S3 bucket resource implementation.
//
// ConfigureFunc: Specifies the function to be called during provider initialization.
// This function typically uses the configuration values from Schema to set up API clients,
// authenticate with the service, and prepare the provider for resource operations.
func Provider() *schema.Provider {
    return &schema.Provider{
        Schema: map[string]*schema.Schema{
            "region": &schema.Schema{
                Type:     schema.TypeString,
                Required: true,
                DefaultFunc: schema.EnvDefaultFunc("AWS_REGION", "us-east-1"),
            },
        },
        ResourcesMap: map[string]*schema.Resource{
			"example_s3_bucket": resourceS3Bucket(),
		},
        ConfigureFunc: configureProvider,
    }
}

// configureProvider initializes and returns an AWS S3 client based on the provider configuration.
// It retrieves the AWS region from the schema.ResourceData, loads the default AWS configuration
// with the specified region, and creates a new S3 client from that configuration.
//
// Parameters:
//   - d: A pointer to schema.ResourceData containing the provider configuration, specifically the "region" field
//
// Returns:
//   - interface{}: An S3 client instance that can be type-asserted to *s3.Client for making S3 API calls
//   - error: An error if the AWS configuration cannot be loaded, nil otherwise
//
// The function uses AWS SDK v2's config.LoadDefaultConfig which automatically loads credentials
// from the environment, shared credentials file, or IAM roles when running on AWS infrastructure.
func configureProvider(d *schema.ResourceData) (interface{}, error) {
    region := d.Get("region").(string)
    cfg, err := config.LoadDefaultConfig(context.TODO(),
        config.WithRegion(region),
    )
    if err != nil {
        return nil, err
    }
    return &ProviderMeta{
        S3Client: s3.NewFromConfig(cfg),
        Region:   region,
    }, nil
}