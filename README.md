# dockerhub-image-retention

Semver-based Docker Hub tag cleanup for homelab images. Runs as a **CronJob** on wise-k8s; credentials from **AWS SSM** via **IRSA**.

## Docs

- [`docs/PRODUCT.md`](docs/PRODUCT.md) — requirements, retention rules, rollout

## Development

```bash
go test ./...
docker build --build-arg VERSION=dev -t dockerhub-image-retention:local .
```

## Release

Follow the homelab standard change process: branch → PR (Conventional Commit title) → merge → `release.yml` pushes `sbwise/dockerhub-image-retention:<VERSION>`.

**First release:** seed the git tag once so PR CI passes:

```bash
git tag 1.0.0 origin/main && git push origin 1.0.0
```

## Cluster rollout

1. Apply `wise-aws-terraform-bootstrap` (GHA trust) and `wise-k8s` terraform (IRSA role)
2. Merge `wise-k8s` kustomize — ConfigMap ships with **`dryRun: true`**
3. Verify CronJob logs for `would_delete` actions
4. Set **`dryRun: false`** in the ConfigMap when satisfied

## Configuration

ConfigMap `dockerhub-image-retention-config` (`config.yaml`):

- `dryRun` — when `true`, log only; no deletes
- `retention` — global `majors` / `minors` / `patches` counts
- `repositories` — Docker Hub `namespace/name` list + optional `keepTags`

The job also keeps any tag referenced by a **tagged** container image on cluster workloads (Deployments, Pods, Jobs, etc.).
