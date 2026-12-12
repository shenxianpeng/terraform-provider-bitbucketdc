terraform {
  required_providers {
    bitbucketdc = {
      source = "shenxianpeng/bitbucketdc"
    }
  }
}

# server_url and token can also come from BITBUCKET_DC_URL and BITBUCKET_DC_TOKEN.
provider "bitbucketdc" {
  server_url = "https://bitbucket.example.com"
}
