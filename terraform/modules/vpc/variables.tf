variable "name" {
  type        = string
  description = "Resource name prefix"
}

variable "vpc_cidr" {
  type    = string
  default = "10.0.0.0/16"
}

variable "public_subnet_cidr" {
  type    = string
  default = "10.0.0.0/24"
}

variable "availability_zone" {
  type        = string
  description = "AZ for the subnet"
}

variable "ssh_cidr_blocks" {
  type        = list(string)
  default     = ["0.0.0.0/0"]
  description = "CIDR blocks allowed to SSH to the node. Tighten this before leaving it up."
}

variable "admin_cidr_blocks" {
  type        = list(string)
  default     = ["0.0.0.0/0"]
  description = "CIDR blocks allowed to reach the Kubernetes API and NodePort range. Tighten this before leaving it up."
}

variable "http_cidr_blocks" {
  type        = list(string)
  default     = ["0.0.0.0/0"]
  description = "CIDR blocks allowed to reach the Envoy Gateway on :80"
}

variable "tags" {
  type    = map(string)
  default = {}
}
