####################################################################
# Glasshouse — Root Terraform Configuration
# Provisions the single real GPU node in docs/SPEC.md's hardware profile.
####################################################################

terraform {
  required_version = ">= 1.6"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    local = {
      source  = "hashicorp/local"
      version = "~> 2.5"
    }
  }

  # Uncomment to store state remotely (recommended before sharing with anyone else)
  # backend "s3" {
  #   bucket = "my-tf-state-bucket"
  #   key    = "glasshouse/terraform.tfstate"
  #   region = "us-east-1"
  # }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = local.common_tags
  }
}

locals {
  common_tags = {
    Project     = var.project
    Environment = var.environment
    ManagedBy   = "terraform"
  }
}

module "vpc" {
  source = "./modules/vpc"

  name              = "${var.project}-${var.environment}"
  availability_zone = var.availability_zone
  ssh_cidr_blocks   = var.ssh_cidr_blocks
  admin_cidr_blocks = var.admin_cidr_blocks
  http_cidr_blocks  = var.http_cidr_blocks
  tags              = local.common_tags
}

module "gpu_node" {
  source = "./modules/gpu-node"

  name                = "${var.project}-${var.environment}"
  instance_type       = var.instance_type
  spot_max_price      = var.spot_max_price
  root_volume_size_gb = var.root_volume_size_gb
  subnet_id           = module.vpc.public_subnet_id
  security_group_ids  = [module.vpc.node_security_group_id]
  key_name            = var.key_name
  tags                = local.common_tags

  depends_on = [module.vpc]
}

# Writes the Ansible static inventory automatically so `terraform apply` +
# `ansible-playbook playbooks/01-bootstrap-k8s.yml` is the whole flow — no
# manual copy/paste of the IP between the two tools. Matches the structure of
# ../ansible/inventory/hosts.yml.example.
resource "local_file" "ansible_inventory" {
  filename = "${path.module}/../ansible/inventory/hosts.yml"
  content  = <<-EOT
    ---
    all:
      children:
        gpu_nodes:
          hosts:
            ${var.project}-node-01:
              ansible_host: "${module.gpu_node.public_ip}"
              ansible_user: ubuntu
              ansible_ssh_private_key_file: ~/.ssh/${var.key_name}.pem
  EOT
}
