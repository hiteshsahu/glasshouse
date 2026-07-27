variable "name" {
  type        = string
  description = "Resource name prefix"
}

variable "instance_type" {
  type        = string
  default     = "g4dn.xlarge"
  description = "T4 16GB per docs/SPEC.md. g4dn.2xlarge+ if you need more host RAM/CPU headroom."
}

variable "spot_max_price" {
  type        = string
  default     = ""
  description = "Max Spot price per hour. Empty string = cap at the on-demand price (Terraform/AWS default)."
}

variable "root_volume_size_gb" {
  type        = number
  default     = 120
  description = "gp3 root volume. Model weights + container images + CUDA toolkit add up fast on the default 8-20GB Ubuntu AMI size."
}

variable "subnet_id" {
  type = string
}

variable "security_group_ids" {
  type = list(string)
}

variable "key_name" {
  type        = string
  description = "Existing EC2 key pair name for SSH access"
}

variable "tags" {
  type    = map(string)
  default = {}
}
