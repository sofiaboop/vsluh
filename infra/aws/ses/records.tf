# Все почтовые записи служебные: прокси Cloudflare их сломает.
resource "cloudflare_record" "dkim" {
  count   = 3
  zone_id = local.zone_id
  name    = "${aws_sesv2_email_identity.domain.dkim_signing_attributes[0].tokens[count.index]}._domainkey"
  type    = "CNAME"
  content = "${aws_sesv2_email_identity.domain.dkim_signing_attributes[0].tokens[count.index]}.dkim.amazonses.com"
  proxied = false
  ttl     = 3600
  comment = "SES Easy DKIM"
}

resource "cloudflare_record" "mail_from_mx" {
  zone_id  = local.zone_id
  name     = var.mail_from_subdomain
  type     = "MX"
  content  = "feedback-smtp.${data.aws_region.current.name}.amazonses.com"
  priority = 10
  proxied  = false
  ttl      = 3600
  comment  = "SES MAIL FROM: отбойники"
}

resource "cloudflare_record" "mail_from_spf" {
  zone_id = local.zone_id
  name    = var.mail_from_subdomain
  type    = "TXT"
  content = "\"v=spf1 include:amazonses.com ~all\""
  proxied = false
  ttl     = 3600
  comment = "SES MAIL FROM: SPF"
}

# Начинаем с наблюдения: p=none не режет почту пересылки Namecheap.
resource "cloudflare_record" "dmarc" {
  zone_id = local.zone_id
  name    = "_dmarc"
  type    = "TXT"
  content = "\"v=DMARC1; p=none\""
  proxied = false
  ttl     = 3600
  comment = "DMARC"
}
