package main

import (
    "context"
    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/aws/aws-sdk-go-v2/service/s3/types"
    "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceS3Bucket() *schema.Resource {
    return &schema.Resource{
        Create: resourceS3BucketCreate,
        Read:   resourceS3BucketRead,
        Delete: resourceS3BucketDelete,

        Importer: &schema.ResourceImporter{
            StateContext: schema.ImportStatePassthroughContext,
        },

        Schema: map[string]*schema.Schema{
            "bucket": {
                Type:     schema.TypeString,
                Required: true,
                ForceNew: true, // Bucket name cannot be changed
            },
        },
    }
}

func resourceS3BucketCreate(d *schema.ResourceData, m interface{}) error {
    meta := m.(*ProviderMeta)
    client := meta.S3Client
    region := meta.Region
    bucket := d.Get("bucket").(string)

    input := &s3.CreateBucketInput{
        Bucket: aws.String(bucket),
    }

    // For regions other than us-east-1, specify LocationConstraint
    if region != "us-east-1" {
        input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
            LocationConstraint: types.BucketLocationConstraint(region),
        }
    }

    _, err := client.CreateBucket(context.TODO(), input)
    if err != nil {
        return err
    }
    d.SetId(bucket)
    return resourceS3BucketRead(d, m)
}

func resourceS3BucketRead(d *schema.ResourceData, m interface{}) error {
    meta := m.(*ProviderMeta)
    client := meta.S3Client
    bucket := d.Id()

    _, err := client.HeadBucket(context.TODO(), &s3.HeadBucketInput{
        Bucket: aws.String(bucket),
    })
    if err != nil {
        d.SetId("")
        return nil
    }

    d.Set("bucket", bucket)
    return nil
}

func resourceS3BucketDelete(d *schema.ResourceData, m interface{}) error {
    meta := m.(*ProviderMeta)
    client := meta.S3Client
    bucket := d.Id()

    _, err := client.DeleteBucket(context.TODO(), &s3.DeleteBucketInput{
        Bucket: aws.String(bucket),
    })
    if err != nil {
        return err
    }

    d.SetId("")
    return nil
}