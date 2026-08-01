# dockerhub-image-retention

Semver-based tag cleanup for Docker Hub repositories in the homelab. Runs as a scheduled job on **wise-k8s** with credentials from AWS SSM via **IRSA**.

---

## Product requirements

- Written in **Go**
- Uses Docker Hub API credentials from AWS SSM:
  - `/dockerhub/api/username`
  - `/dockerhub/api/token`
- **IRSA** role (cluster) with permission to read those SSM parameters
- Operates only on a **configured list** of Docker Hub repositories (GitOps ConfigMap)
- Applies **hierarchical semver retention** to **release semver tags only** (optional leading `v`)
- Deletes tags excluded by keep rules (when not in dry-run mode)
- Supports a **manual keep-tags** list per repository (always retained)
- **GHA** CI/CD: PR checks + semver bump + release push to Docker Hub (same pattern as `route53-ddns`)

---

## Retention model (locked)

**Hierarchical defaults** (global; no per-repo count overrides in v1):

1. Keep the **3 highest major** version numbers among release semver tags
2. Let **M** = the highest kept major. For major **M**:
   - Keep the **3 highest minor** lines
   - For each kept `(M, minor)` line, keep the **5 highest patch** tags
3. For each **older** kept major (`< M`): keep **only the single latest semver tag** in that major (one tag per older major)

**Worked example** (acceptance test):

| Tag | Kept? |
|-----|-------|
| `3.1.0` | ✅ — major 3 (M), minor line 1 |
| `3.0.2` | ✅ — major 3 (M), minor line 0 |
| `2.5.1` | ✅ — major 2; sole latest tag in that major |
| `1.9.9` | ✅ — major 1; sole latest tag in that major |
| `2.5.0` | ❌ delete — superseded on same `2.5` line; major 2 keeps one tag only |
| `1.0.0` | ❌ delete — major 1 keeps one tag only (`1.9.9` wins) |

**Tags never deleted**

| Tag type | Behavior |
|----------|----------|
| Non-semver (`latest`, SHAs, branch names) | **Never touched** |
| Prerelease semver (`1.0.0-rc.1`) | **Ignored** — not counted, not deleted |
| Manual **keep-tags** (ConfigMap) | **Always kept** |
| **In-use on cluster** (see below) | **Always kept** |

**Delete candidates** — release semver tags that fall outside the hierarchical keep set, are not in manual keep-tags, and are **not referenced by any cluster workload**.

---

## Hard constraints — cluster image refs (locked)

**Never delete** a Docker Hub tag that is referenced by an **image tag** (not digest-only) on any of these Kubernetes resources anywhere in the cluster:

- `Pod`
- `Deployment`, `StatefulSet`, `DaemonSet`, `ReplicaSet`
- `Job`, `CronJob` (including pod templates / job templates)

Scan **container and init container** `image` fields. If the reference parses as `registry/repo:tag` for a **configured** repository, that **tag is kept** regardless of semver retention rules.

| Reference | Treatment |
|-----------|-----------|
| `sbwise/acruet-user:2.0.0` | Keep tag `2.0.0` on `sbwise/acruet-user` |
| `sbwise/acruet-user@sha256:…` (digest pin, no tag) | Out of scope for this rule — retention applies as usual |
| Image for a repo **not** in the ConfigMap list | Ignored (not scanned for keep) |

Log kept tags with reason `in_cluster_use` in structured JSON output.

**Implementation:** CronJob ServiceAccount needs **read-only RBAC** on the workload types above (cluster-scoped list/get). IRSA remains for SSM only.

---

## Runtime & config (locked)

| Item | Decision |
|------|----------|
| **Runtime** | Kubernetes **CronJob** on wise-k8s |
| **Schedule** | Daily **03:00 UTC** (when live deletes enabled) |
| **Config source** | **ConfigMap** (YAML), mounted into the job |
| **Initial repos** | `sbwise/acruet-user`, `sbwise/acruet-admin`, `sbwise/wise-home-index`, `sbwise/route53-ddns`, `sbwise/pms-docker`, `sbwise/dockerhub-image-retention` |

ConfigMap fields (v1): `dryRun`, global major/minor/patch counts, repository list, manual keep-tags per repo.

**Observability (locked):** structured **JSON logs** to stdout (one object per repo summary and per delete/would-delete action — fields TBD in implementation, e.g. `repo`, `tag`, `action`, `dryRun`).

---

## Safety — dry-run first (locked)

- **`dryRun: true` is the default** in the ConfigMap and in the **first cluster deployment**
- First deploy runs on schedule (or manual Job) in dry-run only
- Operator **reviews logs** for tags that *would* be deleted
- Flip **`dryRun: false`** in Git only after verification — no separate env override required for v1

---

## Delivery scope (v1)

1. **`dockerhub-image-retention` repo** — Go app, Dockerfile, GHA (`pr.yml`, `release.yml`)
2. **`wise-k8s`** — namespace, IRSA ServiceAccount, **ClusterRole + binding** (read workloads for in-use tags), ConfigMap, CronJob, Flux kustomization + image automation
3. **Terraform** — new IRSA role + SSM read policy (pattern: `route53-ddns` in `wise-k8s/iac/terraform`)
4. **`wise-aws-terraform-bootstrap`** — `repo:sbwise01/dockerhub-image-retention:*` in `dockerhub_trusted_repos` for GHA push ✅

Follow homelab **ENGINEERING.md**: branch → PR → merge → Flux deploy → cluster verify.

---

## Rollout (locked)

No separate `ROLLOUT.md` — this product is small enough to roll out in two steps documented here.

| Step | Action | Verify |
|------|--------|--------|
| **1 — Deploy (dry-run)** | Merge app + wise-k8s + terraform; ConfigMap **`dryRun: true`** | CronJob runs (schedule or manual Job); logs list **would-delete** tags per repo; confirm keep set matches retention rules |
| **2 — Enable deletes** | Set **`dryRun: false`** in ConfigMap; reconcile via Flux | Next CronJob run deletes expected tags only; Flux-managed repos still have retained semver history |

Bootstrap: apply **`wise-aws-terraform-bootstrap`** GHA trust change before first `release.yml` push.

---

## Status

Product requirements **locked** (2026-07-20). Implementation in progress across `dockerhub-image-retention`, `wise-k8s`, and `wise-aws-terraform-bootstrap`.
