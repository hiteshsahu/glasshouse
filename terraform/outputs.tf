output "vpc_id" {
  value = module.vpc.vpc_id
}

output "instance_id" {
  value = module.gpu_node.instance_id
}

output "public_ip" {
  value = module.gpu_node.public_ip
}

output "ssh_command" {
  value = module.gpu_node.ssh_command
}

output "ansible_inventory_written_to" {
  description = "terraform apply already wrote this — run ansible-playbook playbooks/01-bootstrap-k8s.yml from ../ansible/ next"
  value       = local_file.ansible_inventory.filename
}
