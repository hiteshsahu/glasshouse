variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "availability_zone" {
  type    = string
  default = "us-east-1a"
}

variable "project" {
  type    = string
  default = "glasshouse"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "instance_type" {
  type        = string
  default     = "g4dn.xlarge"
  description = "T4 16GB per docs/SPEC.md"
}

variable "spot_max_price" {
  type        = string
  default     = ""
  description = "Empty = cap at on-demand price. g4dn.xlarge on-demand is ~$0.526/hr in us-east-1 (verify current pricing before applying)."
}

variable "root_volume_size_gb" {
  type    = number
  default = 120
}

variable "key_name" {
  type        = string
  description = "Existing EC2 key pair name for SSH access — create one first: aws ec2 create-key-pair --key-name glasshouse-dev"
}

variable "ssh_cidr_blocks" {
  type        = list(string)
  default     = ["0.0.0.0/0"]
  description = "Tighten to your own IP/32 before applying"
}

variable "admin_cidr_blocks" {
  type        = list(string)
  default     = ["0.0.0.0/0"]
  description = "Tighten to your own IP/32 before applying — this reaches the Kubernetes API"
}

variable "http_cidr_blocks" {
  type    = list(string)
  default = ["0.0.0.0/0"]
}
