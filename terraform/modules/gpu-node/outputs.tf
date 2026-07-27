output "instance_id" {
  value = aws_instance.gpu.id
}

output "public_ip" {
  value = aws_instance.gpu.public_ip
}

output "ssh_command" {
  value = "ssh ubuntu@${aws_instance.gpu.public_ip}"
}
