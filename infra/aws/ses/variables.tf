variable "zone_name" {
  description = "Зона Cloudflare и домен отправителя"
  type        = string
  default     = "vsluh.club"
}

variable "mail_from_subdomain" {
  description = "Поддомен конверта (MAIL FROM)"
  type        = string
  default     = "mail"
}

variable "project" {
  type    = string
  default = "vsluh"
}
