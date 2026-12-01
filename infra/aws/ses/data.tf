data "cloudflare_zones" "this" {
  filter {
    name = var.zone_name
  }
}

data "aws_region" "current" {}

locals {
  zone_id   = data.cloudflare_zones.this.zones[0].id
  mail_from = "${var.mail_from_subdomain}.${var.zone_name}"
}
