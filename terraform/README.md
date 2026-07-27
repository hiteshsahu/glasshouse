## terraform

Provisions the single real GPU node described in [docs/SPEC.md](../docs/SPEC.md)'s
hardware profile: an AWS `g4dn.xlarge` Spot instance (NVIDIA T4 16GB), Ubuntu
24.04 — the bare instance only. 

Configuring what runs on it (NVIDIA driver,
CUDA, k3s) is [ansible/](../ansible/)'s job, run as a separate step after
this.

That split exists on purpose: Ansible handles the reboot the driver
needs and is idempotent/re-runnable in a way embedding it all in `user_data`
wasn't.

**Flat root layout (`main.tf`/`variables.tf`/`outputs.tf` + `modules/`, no
`environments/` wrapper) deliberately matches the `Nvidia-Super-Pod` project's
`terraform/`** — a sibling project on this machine — for the same reason
[ansible/](../ansible/) does: consistent structure across related repos.

## Evidence tier — read before applying

| Piece                                                            | Tier | What that means                                                                                                                   |
|------------------------------------------------------------------|------|-----------------------------------------------------------------------------------------------------------------------------------|
| HCL itself (`main.tf`, `variables.tf`, `outputs.tf`, `modules/`) | ✅    | `terraform fmt` and `terraform validate` both pass against the real `hashicorp/aws` provider schema — see below.                  |
| Actual `apply` against real AWS                                  | 📄   | **Not run.** Applying costs real money and needs your AWS credentials — neither is something to do without you explicitly asking. |

What was actually verified, this session:

```bash
terraform init -backend=false   # downloads the aws provider — succeeded
terraform validate               # schema/type-checked against the real provider — succeeded
terraform plan                   # fails at the credentials step (no AWS session on this
                                  # machine) — confirms the config is structurally sound
                                  # up to the point it needs to actually talk to AWS
```

## Layout

```
main.tf, variables.tf, outputs.tf   # root config — no environments/ wrapper,
                                     # this is the only environment that exists
terraform.tfvars.example
modules/
  vpc/       # 1 VPC, 1 public subnet, IGW, route table, SG — no NAT (single
             # public node, not a private cluster; NAT would add ~$32/mo for
             # no benefit here)
  gpu-node/  # the g4dn.xlarge Spot instance, bare — no bootstrap logic
```

`main.tf` also writes `../ansible/inventory/hosts.yml` automatically
(`local_file.ansible_inventory`) so the IP never needs copy-pasting between
the two tools.

## Run it

```bash
cp terraform.tfvars.example terraform.tfvars
# edit terraform.tfvars: your key_name, and tighten ssh_cidr_blocks /
# admin_cidr_blocks to your own IP (curl -s ifconfig.me) — the example
# defaults are wide open

aws ec2 create-key-pair --key-name glasshouse-dev \
  --query 'KeyMaterial' --output text > ~/.ssh/glasshouse-dev.pem
chmod 400 ~/.ssh/glasshouse-dev.pem

terraform init
terraform plan    # review before applying — this creates a real, billable Spot instance
terraform apply
```

Then hand off to Ansible for everything that runs on the node — see
[ansible/README.md](../ansible/README.md).

## Tear down

```bash
terraform destroy
```

This is a Spot instance with no data you'd want to keep — destroy freely
between sessions to stop paying for it.

## Cost

`g4dn.xlarge` on-demand is roughly $0.50-0.55/hr in `us-east-1` (verify
current pricing — it moves). 

Spot is typically 60-70% cheaper but can be
interrupted; `spot_max_price` defaults to capping at the on-demand rate.

Nothing here runs multi-AZ or keeps a NAT Gateway alive, so the Spot instance
itself is close to the whole bill.
