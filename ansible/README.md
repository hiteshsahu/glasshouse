# ansible/

Configures the GPU node [terraform/](../terraform/) provisions: NVIDIA
driver + CUDA, then single-node k3s wired for GPU workloads. Terraform only
creates the instance (VPC/EC2/SG) — everything that runs *on* it lives here.

**Structure deliberately matches the `Nvidia-Super-Pod` project's `ansible/`**
(a sibling project on this machine), root-level in both repos: flat numbered
`playbooks/` (no `roles/`), `inventory/` with a static YAML fallback + an AWS
dynamic-inventory plugin, `group_vars/gpu_nodes.yml` for shared version pins,
and the same `ansible.cfg` conventions — so anyone who's worked in one can
navigate the other. That also means matching its style choices intentionally,
including a couple `ansible-lint` flags (`fqcn[action-core]` for short module
names like `apt:`/`command:` instead of `ansible.builtin.apt:`;
`partial-become[task]` for `become_user` relying on play-level `become: true`)
— the sibling project has the same findings, unmodified. Consistency with it
mattered more here than lint-purity.

One real difference from the sibling project: there, cloud-init installs the
driver and Ansible only bootstraps Kubernetes (kubeadm + Flannel). Here,
`terraform/` ships **no** bootstrap at all — the driver install lives in
`01-bootstrap-k8s.yml` too, so it's idempotent/re-runnable rather than a
cloud-init one-shot, and k3s (not kubeadm) since Glasshouse brings its own
Gateway (Envoy Gateway + GIE) instead of a default CNI/ingress stack.

**No GPU Operator, on purpose.** This playbook already manages the driver,
CUDA, and containerd's toolkit/RuntimeClass by hand — running the full GPU
Operator on top would fight it (its toolkit component wants to own
containerd's config itself). Instead, `01-bootstrap-k8s.yml` installs Helm,
then the standalone [NVIDIA k8s-device-plugin](https://github.com/NVIDIA/k8s-device-plugin)
via its official chart (`nvdp/nvidia-device-plugin`, pinned to `0.19.3`).
That's the piece that makes `nvidia.com/gpu` show up as an allocatable
resource at all — the containerd RuntimeClass alone only lets an
*already-scheduled* pod use the GPU, it doesn't make the scheduler aware one
exists. Skipping the device plugin was a real gap here until this session;
every GPU pod (vLLM included) would have sat `Pending` forever, the same
class of mistake as the KWOK sim's missing `pods:` field
(see `infra/sim/kwok/README.md`).

The chart, not a raw manifest, because `kubernetes/controlplane/gpu-timeslicing.yaml`
needs it: that ConfigMap gets wired into the running device plugin via
`helm upgrade ... --set config.name=...` (part of `make deploy-controlplane`)
to turn on GPU time-slicing — the chart's own sidecar handles hot-reloading
the config; a raw DaemonSet apply would need that volume/sidecar wiring
built by hand instead.

## Evidence tier — read before running

| Piece | Tier | What was actually checked |
|---|---|---|
| Playbook structure | ✅ | `ansible-playbook <playbook> --syntax-check` and `--list-tasks` pass for all three playbooks; `ansible-lint playbooks/` produces only the style findings described above (confirmed identical in the sibling project). |
| Device plugin + time-slicing wiring | ✅ | `helm template nvdp/nvidia-device-plugin` (both the real chart, version `0.19.3`, resolved via `helm search repo`) rendered with `--set config.name=time-slicing-config --set config.default=t4` this session — confirmed the ConfigMap volume mount matches `kubernetes/controlplane/gpu-timeslicing.yaml` exactly. |
| Actually running it against a real T4 node | 📄 | **Not run.** Needs the real instance from `terraform/` up first. |
| Exact package names (`driver_version`, `cuda_version` in `group_vars/gpu_nodes.yml`) | 📄 | Match NVIDIA's documented naming for the Driver 580 / CUDA 12.9 branch pinned in `docs/SPEC.md`, but unverified against the real apt repo — driver branch package names shift. |

## Layout

```
ansible.cfg
inventory/
  hosts.yml.example   # tracked placeholder — copy to hosts.yml, or let
                      # `terraform apply` write hosts.yml directly (gitignored,
                      # real IP)
  aws_ec2.yml         # dynamic inventory — needs: pip install boto3 botocore + amazon.aws collection
group_vars/
  gpu_nodes.yml   # k3s_version, driver_version, cuda_version — keep in sync with docs/SPEC.md
playbooks/
  01-bootstrap-k8s.yml   # driver + CUDA + reboot + k3s + containerd nvidia RuntimeClass +
                         # Helm + nvdp device plugin (nvidia.com/gpu allocatable) + kubeconfig fetch
  02-upgrade-driver.yml  # day-2: cordon/drain, swap driver package, reboot, uncordon
  03-validate.yml        # nvidia-smi, nvcc, node Ready, nvidia.com/gpu allocatable — pass/fail summary
```

## Run it

```bash
cd ../terraform
terraform apply    # writes ../ansible/inventory/hosts.yml automatically
                    # (local_file.ansible_inventory resource)

cd ../ansible
ansible-playbook playbooks/01-bootstrap-k8s.yml
```

It reboots the instance once, partway through — expected, Ansible's `reboot`
module waits for it and reconnects on its own. When it finishes,
`glasshouse-kubeconfig.yaml` lands next to the playbooks, already pointed at
the node's public IP instead of `127.0.0.1`:

```bash
export KUBECONFIG=ansible/glasshouse-kubeconfig.yaml
kubectl get nodes   # should show Ready with nvidia.com/gpu allocatable
```

Then run the validation playbook, and continue with the Gateway API / GIE /
Kueue prerequisites and `make deploy-controlplane && make deploy-hotpath` as
described in the root
[README.md](../README.md#run-the-full-hot-path-needs-a-gpu-node):

```bash
ansible-playbook playbooks/03-validate.yml
```

## Day-2: upgrading the driver

```bash
ansible-playbook playbooks/02-upgrade-driver.yml --extra-vars "new_driver_version=590"
```
Cordons and drains the node first, swaps the package, reboots only if it
actually changed, then uncordons — safe to run against a node with real
workloads on it (once there are any).

## Re-running

Every task in `01-bootstrap-k8s.yml` is idempotent (`stat`/registered-`rc`
guards on the driver and k3s installs) — running it again against an
already-configured node should report changes only where something actually
drifted, not reinstall everything from scratch.
