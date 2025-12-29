# Terraform Provider Example - Learning Journey

A hands-on learning project for building custom Terraform providers using Go and the Terraform Plugin SDK v2. This provider manages AWS S3 buckets as an educational example.

## Table of Contents

- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [Project Structure](#project-structure)
- [Key Concepts Learned](#key-concepts-learned)
  - [1. Go Modules](#1-go-modules)
  - [2. Package Main](#2-package-main)
  - [3. Terraform Plugin SDK v2](#3-terraform-plugin-sdk-v2)
  - [4. Provider Configuration](#4-provider-configuration)
  - [5. Resource CRUD Operations](#5-resource-crud-operations)
  - [6. ProviderMeta Pattern](#6-providermeta-pattern)
  - [7. AWS S3 Specifics](#7-aws-s3-specifics)
  - [8. Resource Import](#8-resource-import)
  - [9. Context in Go](#9-context-in-go)
- [Building the Provider](#building-the-provider)
- [Local Development Setup](#local-development-setup)
- [Usage Example](#usage-example)
- [Common Errors & Troubleshooting](#common-errors--troubleshooting)
- [Resources](#resources)

---

## Overview

This project demonstrates how to build a custom Terraform provider from scratch. The provider creates and manages AWS S3 buckets, serving as a minimal but complete example of Terraform provider development.

**What this provider does:**
- Configures AWS credentials and region
- Creates S3 buckets with proper region handling
- Reads bucket state from AWS
- Deletes buckets when destroyed
- Supports importing existing buckets

---

## Prerequisites

- Go 1.21+ installed
- Terraform 1.0+ installed
- AWS credentials configured (`~/.aws/credentials` or environment variables)
- Basic understanding of Terraform and Go

---

## Project Structure

```
terraform-provider-example/
├── main.go                 # Entry point - plugin.Serve
├── provider.go             # Provider schema and configuration
├── resource_s3_bucket.go   # S3 bucket resource CRUD operations
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── build.sh                # Build script
└── example/
    └── main.tf             # Example Terraform configuration
```

---

## Key Concepts Learned

### 1. Go Modules

Go modules are Go's dependency management system, introduced in Go 1.11.

**Key files:**
- `go.mod` - Defines the module name and dependencies
- `go.sum` - Contains checksums for dependency verification (security)

**Essential commands:**
```bash
# Initialize a new module
go mod init terraform-example-provider

# Add a dependency
go get github.com/hashicorp/terraform-plugin-sdk/v2

# Clean up and download dependencies
go mod tidy

# Download dependencies without building
go mod download
```

**Where dependencies are stored:**
```
~/go/pkg/mod/github.com/...
```

---

### 2. Package Main

Terraform providers **must** use `package main` because:

1. **Providers are executables** - Terraform runs providers as separate processes
2. **Go requires it** - Only `package main` with a `func main()` can produce an executable
3. **Plugin architecture** - Terraform communicates with providers via gRPC over stdin/stdout

```go
package main  // Required - makes this an executable

import (
    "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
    "github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

func main() {
    plugin.Serve(&plugin.ServeOpts{
        ProviderFunc: func() *schema.Provider {
            return Provider()
        },
    })
}
```

**Why not a library?**
- Libraries (`package mylib`) cannot be executed directly
- Terraform needs to spawn the provider as a child process
- The provider binary name must follow the convention: `terraform-provider-<name>`

---

### 3. Terraform Plugin SDK v2

The SDK provides the framework for building Terraform providers.

**Key imports:**
```go
import (
    "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"  // Schema definitions
    "github.com/hashicorp/terraform-plugin-sdk/v2/plugin"         // Plugin server
)
```

**Core components:**
- `schema.Provider` - Defines provider configuration and resources
- `schema.Resource` - Defines a Terraform resource
- `schema.Schema` - Defines attributes (inputs/outputs)
- `plugin.Serve` - Starts the gRPC server for Terraform communication

---

### 4. Provider Configuration

The provider is configured in `provider.go`:

```go
func Provider() *schema.Provider {
    return &schema.Provider{
        // Schema: Configuration the user provides in the provider block
        Schema: map[string]*schema.Schema{
            "region": {
                Type:        schema.TypeString,
                Required:    true,
                DefaultFunc: schema.EnvDefaultFunc("AWS_REGION", "us-east-1"),
            },
        },
        
        // ResourcesMap: All resources this provider can manage
        ResourcesMap: map[string]*schema.Resource{
            "example_s3_bucket": resourceS3Bucket(),
        },
        
        // ConfigureFunc: Called once to set up the provider
        ConfigureFunc: configureProvider,
    }
}
```

**Schema Types:**
- `schema.TypeString` - String values
- `schema.TypeInt` - Integer values
- `schema.TypeBool` - Boolean values
- `schema.TypeList` - List of values
- `schema.TypeMap` - Key-value pairs
- `schema.TypeSet` - Unordered unique values

**Schema Options:**
- `Required: true` - User must provide this value
- `Optional: true` - User can optionally provide this
- `Computed: true` - Provider sets this value (read-only)
- `ForceNew: true` - Changing this destroys and recreates the resource
- `DefaultFunc` - Function to compute default value

---

### 5. Resource CRUD Operations

Every Terraform resource implements CRUD (Create, Read, Update, Delete):

```go
func resourceS3Bucket() *schema.Resource {
    return &schema.Resource{
        Create: resourceS3BucketCreate,  // terraform apply (new resource)
        Read:   resourceS3BucketRead,    // terraform plan/refresh
        Delete: resourceS3BucketDelete,  // terraform destroy
        // Update: not needed - bucket name is ForceNew
        
        Schema: map[string]*schema.Schema{
            "bucket": {
                Type:     schema.TypeString,
                Required: true,
                ForceNew: true,  // Cannot rename buckets
            },
        },
    }
}
```

**CRUD Function Signatures:**
```go
// Create, Read, Update, Delete all have the same signature:
func resourceS3BucketCreate(d *schema.ResourceData, m interface{}) error

// d - Access to resource attributes (d.Get, d.Set, d.SetId)
// m - The value returned by ConfigureFunc (usually API client)
```

**Key ResourceData methods:**
```go
d.Get("bucket").(string)  // Get attribute value (type assert required)
d.Set("bucket", value)    // Set attribute value
d.SetId("my-bucket")      // Set resource ID (required in Create)
d.Id()                    // Get resource ID
d.HasChange("bucket")     // Check if attribute changed (for Update)
```

---

### 6. ProviderMeta Pattern

Pass configuration from provider to resources using a struct:

```go
// Define a struct to hold provider-level configuration
type ProviderMeta struct {
    S3Client *s3.Client
    Region   string
}

// ConfigureFunc creates and returns the ProviderMeta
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

// In resource functions, type-assert to access the client
func resourceS3BucketCreate(d *schema.ResourceData, m interface{}) error {
    meta := m.(*ProviderMeta)  // Type assertion
    client := meta.S3Client
    region := meta.Region
    // ... use client and region
}
```

**Why this pattern?**
- `ConfigureFunc` returns `interface{}` - we need a concrete type
- Allows passing multiple values (client, region, config, etc.)
- Type-safe access in resource functions

---

### 7. AWS S3 Specifics

**LocationConstraint for non-us-east-1 regions:**

AWS S3 has a quirk: when creating buckets in `us-east-1`, you must NOT specify a LocationConstraint. For all other regions, you MUST specify it.

```go
input := &s3.CreateBucketInput{
    Bucket: aws.String(bucket),
}

// Only add LocationConstraint for non-us-east-1 regions
if region != "us-east-1" {
    input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
        LocationConstraint: types.BucketLocationConstraint(region),
    }
}
```

**Common error without this check:**
```
Error: IllegalLocationConstraintException: The unspecified location constraint 
is incompatible for the region specific endpoint this request was sent to.
```

---

### 8. Resource Import

Allow users to import existing resources into Terraform state:

```go
func resourceS3Bucket() *schema.Resource {
    return &schema.Resource{
        // ... CRUD functions
        
        Importer: &schema.ResourceImporter{
            StateContext: schema.ImportStatePassthroughContext,
        },
        
        // ... schema
    }
}
```

**Usage:**
```bash
# Import an existing bucket
terraform import example_s3_bucket.my_bucket actual-bucket-name
```

**How it works:**
1. User runs `terraform import <resource_address> <resource_id>`
2. `ImportStatePassthroughContext` sets the ID from the import command
3. Terraform calls the `Read` function to populate the state
4. Resource is now managed by Terraform

---

### 9. Context in Go

Context provides cancellation, deadlines, and request-scoped values.

```go
import "context"

// context.TODO() - Placeholder when unsure which context to use
_, err := client.CreateBucket(context.TODO(), input)

// context.Background() - Empty context, typically the root
ctx := context.Background()

// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
```

**When to use which:**
- `context.TODO()` - Temporary placeholder during development
- `context.Background()` - When you don't need cancellation/timeouts
- `context.WithTimeout()` - When you want automatic cancellation
- `context.WithCancel()` - When you want manual cancellation

---

## Building the Provider

**Build script (build.sh):**
```bash
#!/bin/bash
set -e

echo "📦 Fetching AWS SDK dependencies..."
go get github.com/aws/aws-sdk-go-v2/aws
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/s3

echo "🧹 Tidying modules..."
go mod tidy

echo "🔨 Building provider..."
go build -o terraform-provider-example

echo "✅ Build complete: terraform-provider-example"
```

**Run the build:**
```bash
chmod +x build.sh
./build.sh
```

**Binary naming convention:**
The output MUST be named `terraform-provider-<name>` where `<name>` matches the provider name in Terraform configurations.

---

## Local Development Setup

To test your provider locally, use `dev_overrides` in your Terraform CLI configuration.

**Create/edit `~/.terraformrc`:**
```hcl
provider_installation {
  dev_overrides {
    "hashicorp/example" = "/full/path/to/terraform-provider-example"
  }
  direct {}
}
```

**Important notes:**
- Path must be the directory containing the binary, not the binary itself
- `hashicorp/example` matches the `source` in your Terraform config
- With `dev_overrides`, you don't need `terraform init`
- Remove or comment out `dev_overrides` for production use

---

## Usage Example

**example/main.tf:**
```hcl
terraform {
  required_providers {
    example = {
      source = "hashicorp/example"
    }
  }
}

provider "example" {
  region = "us-east-1"
}

resource "example_s3_bucket" "my_bucket" {
  bucket = "my-globally-unique-bucket-name-12345"
}
```

**Run Terraform:**
```bash
cd example

# With dev_overrides, skip init
terraform plan
terraform apply

# Clean up
terraform destroy
```

---

## Common Errors & Troubleshooting

| Error | Cause | Solution |
|-------|-------|----------|
| `go.mod file not found` | Not in a Go module | Run `go mod init <name>` |
| `module does not contain package` | Wrong import path | Use SDK v2 imports |
| `undefined: terraform.ResourceProvider` | Old SDK API | Use `*schema.Provider` instead |
| `provider does not support resource type` | Resource not registered | Add to `ResourcesMap` in provider |
| `could not find executable terraform-provider-*` | Wrong binary name | Name must be `terraform-provider-<name>` |
| `IllegalLocationConstraintException` | Missing LocationConstraint | Add for non-us-east-1 regions |
| `BucketAlreadyExists` | S3 name taken globally | Use a different bucket name |
| `OperationAborted: conflicting operation` | Recent bucket operation | Wait and retry |
| `resource doesn't support import` | Missing Importer | Add `Importer` to resource schema |

---

## Resources

- [Terraform Plugin SDK v2 Documentation](https://developer.hashicorp.com/terraform/plugin/sdkv2)
- [Terraform Provider Development Tutorial](https://developer.hashicorp.com/terraform/tutorials/providers)
- [AWS SDK for Go v2](https://aws.github.io/aws-sdk-go-v2/docs/)
- [Go Modules Reference](https://go.dev/ref/mod)
- [HashiCups Example Provider](https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework)

---

## Summary

Building a Terraform provider involves:

1. **Setting up Go modules** with the Plugin SDK and cloud SDK dependencies
2. **Creating the entry point** (`main.go`) with `plugin.Serve`
3. **Defining the provider** with schema, resources, and configuration
4. **Implementing resources** with CRUD operations
5. **Handling provider configuration** using the ProviderMeta pattern
6. **Building and testing** with proper binary naming and dev_overrides

Happy provider building! 🚀
