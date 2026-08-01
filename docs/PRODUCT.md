# dockerhub-image-retention

Semver-based tag cleanup for Docker Hub repositories in the homelab. Runs as a scheduled job on **wise-k8s** with credentials from AWS SSM via **IRSA**.

---

## Product requirements

- Written in **Go**
- Uses Docker Hub API credentials from AWS SSM:
  - `/dockerhub/api/username`
  - `/dockerhub/api/token` — Docker Hub **personal access token (PAT)**; see [Docker Hub token scope](#docker-hub-token-scope-locked) below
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

**Implementation:** CronJob ServiceAccount needs **read-only RBAC** on the workload types above **plus `namespaces` list/get** (cluster scan walks every namespace). IRSA remains for SSM only.

---

## Docker Hub token scope (locked)

The SSM token at `/dockerhub/api/token` is shared by **GHA image push** (`release.yml` via `dockerhub-role`) and **this CronJob** (via IRSA). Both read it at runtime; it is SOPS-managed in `wise-aws-terraform-bootstrap`.

Docker Hub PAT scopes in the Hub UI are **not** all equivalent for Hub API operations:

| Hub UI scope | Registry push/pull (GHA) | Hub API list tags | Hub API **delete tag** |
|--------------|--------------------------|-------------------|-------------------------|
| **Read, write** | ✅ | ✅ | ❌ — `403 insufficient scope` |
| **Read, write, delete** | ✅ | ✅ | ✅ |

**Locked requirement:** the SSM PAT must use **Read, write, delete** so live retention can call `DELETE /v2/repositories/{ns}/{repo}/tags/{tag}/`.

- **Read, write alone is insufficient** for step 2 (enable deletes), even though dry-run and CI push work fine with it.
- After rotating the PAT, update `wise-aws-terraform-bootstrap/secrets/dockerhub.yaml` and apply bootstrap terraform so SSM reflects the new value.
- A failed delete returns `403` with `"access denied: insufficient scope"`; the job logs `"action":"delete"` *before* the API call, so the tag may not have been removed.

Reference: [Docker access tokens](https://docs.docker.com/security/access-tokens/) (Read / Write / Delete permissions).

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
4. **`wise-aws-terraform-bootstrap`** — immutable OIDC trust for GHA push + SSM PAT with **Read, write, delete** ✅

Follow homelab **ENGINEERING.md**: branch → PR → merge → Flux deploy → cluster verify.

---

## Rollout (locked)

No separate `ROLLOUT.md` — this product is small enough to roll out in two steps documented here.

| Step | Action | Verify |
|------|--------|--------|
| **1 — Deploy (dry-run)** | Merge app + wise-k8s + terraform; ConfigMap **`dryRun: true`** | CronJob runs (schedule or manual Job); logs list **would-delete** tags per repo; confirm keep set matches retention rules |
| **2 — Enable deletes** | Confirm SSM PAT has **Read, write, delete**; set **`dryRun: false`** in ConfigMap; reconcile via Flux | Next CronJob run deletes expected tags only (`"action":"delete"` in logs, not `would_delete`); Flux-managed repos still have retained semver history |

Bootstrap: apply **`wise-aws-terraform-bootstrap`** GHA trust change before first `release.yml` push. Rotate the shared Docker Hub PAT to **Read, write, delete** before step 2.

**Rollout complete (2026-08-01).** Dry-run verified; first live run deleted **56 tags** across configured repos (`acruet-user` 27, `acruet-admin` 28, `wise-home-index` 1). CronJob runs daily at 03:00 UTC with **`dryRun: false`**.

---

## Follow-ups (optional, homelab hygiene)

Exposed while rolling out — not blockers for v1:

| Item | Repo | Notes |
|------|------|-------|
| **`revisionHistoryLimit: 3`** on Deployments/StatefulSets using `sbwise/` images | `wise-k8s` | Default is 10; old ReplicaSets keep many tags in `in_cluster_use`. Lower limit reduces stale tag pins after Flux rollouts. |
| **ClusterRole `namespaces` list/get** | `wise-k8s` | Required for cluster scan; added during rollout. |
| **Immutable OIDC trust** for GHA | `wise-aws-terraform-bootstrap` | Repo-specific immutable `sub` patterns; repos opted in to immutable claims. |

---

## Status

Product requirements **locked** (2026-07-20). **v1 rollout complete** (2026-08-01): deployed on wise-k8s, dry-run verified, live deletes enabled, first successful retention run. Image **`sbwise/dockerhub-image-retention:1.0.0`**.
