locals {
  aliases = concat([var.domain], var.extra_domains)
}

resource "aws_cloudfront_origin_access_control" "site" {
  name                              = var.bucket_name
  description                       = "OAC для ${var.domain}"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# Кешем управляем заголовками Cache-Control, которые проставляет CI при заливке:
# хэшированные ассеты — `immutable` на год, html и payload — `max-age=0` для
# браузера и `s-maxage=86400` для edge. Managed-политика CachingOptimized
# уважает заголовки origin'а и сжимает ответы, поэтому своей не заводим.
# После выката CI шлёт инвалидацию `/*`, иначе edge сутки отдавал бы старое.
data "aws_cloudfront_cache_policy" "optimized" {
  name = "Managed-CachingOptimized"
}

resource "aws_cloudfront_response_headers_policy" "security" {
  name    = "${var.project}-${var.environment}-security-headers"
  comment = "Security-заголовки для ${var.domain}"

  security_headers_config {
    content_type_options {
      override = true
    }
    frame_options {
      frame_option = "SAMEORIGIN"
      override     = true
    }
    referrer_policy {
      referrer_policy = "strict-origin-when-cross-origin"
      override        = true
    }
    strict_transport_security {
      access_control_max_age_sec = var.hsts_max_age
      include_subdomains         = false
      preload                    = false
      override                   = true
    }
    xss_protection {
      mode_block = true
      protection = true
      override   = true
    }
  }
}

resource "aws_cloudfront_function" "rewrite" {
  name    = "${var.project}-${var.environment}-rewrite"
  runtime = "cloudfront-js-2.0"
  comment = "Путь страницы -> index.html для ${var.domain}"
  publish = true
  code    = file("${path.module}/functions/rewrite.js")
}

resource "aws_cloudfront_distribution" "site" {
  enabled             = true
  is_ipv6_enabled     = true
  comment             = "${var.domain} (${var.environment})"
  default_root_object = "index.html"
  aliases             = local.aliases
  price_class         = var.price_class

  origin {
    domain_name              = aws_s3_bucket.site.bucket_regional_domain_name
    origin_id                = var.bucket_name
    origin_access_control_id = aws_cloudfront_origin_access_control.site.id
  }

  default_cache_behavior {
    target_origin_id           = var.bucket_name
    allowed_methods            = ["GET", "HEAD", "OPTIONS"]
    cached_methods             = ["GET", "HEAD"]
    viewer_protocol_policy     = "redirect-to-https"
    compress                   = true
    cache_policy_id            = data.aws_cloudfront_cache_policy.optimized.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.security.id

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.rewrite.arn
    }
  }

  # Все страницы пререндерены, поэтому неизвестный путь — честный 404, а не главная
  # с кодом 200 (поисковики считают такое мягкой ошибкой). Закрытый бакет на
  # отсутствующий ключ отвечает 403 — его приводим к тому же 404.
  custom_error_response {
    error_caching_min_ttl = 60
    error_code            = 403
    response_code         = 404
    response_page_path    = "/404.html"
  }

  custom_error_response {
    error_caching_min_ttl = 60
    error_code            = 404
    response_code         = 404
    response_page_path    = "/404.html"
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    acm_certificate_arn      = aws_acm_certificate_validation.site.certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  tags = {
    Product     = var.project
    Environment = var.environment
  }
}
