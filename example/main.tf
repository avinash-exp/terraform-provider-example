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
  bucket = "avinash-test-12345-unique"  # Must be globally unique
}