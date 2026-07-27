# Ubuntu 24.04 (noble) — pinned per docs/SPEC.md's hardware profile.
data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"] # Canonical

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-noble-24.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

resource "aws_instance" "gpu" {
  ami           = data.aws_ami.ubuntu.id
  instance_type = var.instance_type
  key_name      = var.key_name

  subnet_id                   = var.subnet_id
  vpc_security_group_ids      = var.security_group_ids
  associate_public_ip_address = true

  # Spot — this is a dev/portfolio node, not a reserved production instance.
  instance_market_options {
    market_type = "spot"
    spot_options {
      max_price                      = var.spot_max_price != "" ? var.spot_max_price : null
      instance_interruption_behavior = "terminate"
      spot_instance_type             = "one-time"
    }
  }

  root_block_device {
    volume_type = "gp3"
    volume_size = var.root_volume_size_gb
    encrypted   = true
  }

  # No user_data / bootstrap here — Terraform only creates the instance.
  # ../../ansible/playbooks/01-bootstrap-k8s.yml owns the driver/CUDA/k3s
  # configuration (and the reboot that requires), run separately once this is
  # up. Stock Ubuntu 24.04 ships python3, so Ansible needs nothing extra to
  # connect over SSH.

  tags = merge(var.tags, { Name = "${var.name}-gpu-node" })
}
