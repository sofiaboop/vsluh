# ─────────────────────────────────────────────────────────────────────────────
# Почта сервиса — Amazon SES, домен vsluh.club.
#
#   noreply@vsluh.club — письма подтверждения почты (лямбда funcs, SAM)
#
# Домен подтверждается Easy DKIM (три CNAME в Cloudflare). Конверт письма
# уходит с mail.vsluh.club: свой MX и SPF на поддомене, поэтому корневые
# MX/SPF пересылки Namecheap не трогаем.
#
# Выход из песочницы SES (ProductionAccess) — запрос в AWS, не ресурс
# Terraform: docs/architecture.md, раздел «Почта».
# ─────────────────────────────────────────────────────────────────────────────

terraform {
  required_version = ">= 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "4.52.0"
    }
  }

  backend "s3" {
    bucket         = "vsluh-tfstate-661609779996"
    key            = "aws/ses/terraform.tfstate"
    region         = "eu-central-1"
    dynamodb_table = "vsluh-tflock"
    encrypt        = true
  }
}

provider "aws" {
  region = "eu-central-1"
}

provider "cloudflare" {
  # api_token берётся из переменной окружения CLOUDFLARE_API_TOKEN (.envrc)
}
