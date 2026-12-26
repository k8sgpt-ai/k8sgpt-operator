# Auto Remediation

Status: Alpha. By default the operator only proposes changes. Do not let it apply changes to production workloads without independent review.

Auto-remediation repairs one kind of failure: a workload whose container image cannot be pulled (`ErrImagePull`, `ImagePullBackOff`, `InvalidImageName`). It replaces that one image reference and nothing else.

## Enable it

```yaml
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: default
spec:
  ai:
    autoRemediation:
      enabled: true
      mode: Propose
      resources:
        - Pod
        - Deployment
```

| Field | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Turns the feature on. Setting it to `false` stops all writes to workloads, including rollbacks, for changes in progress. |
| `mode` | `Propose` | `Propose` records proposals only. `Approve` applies a change once a person approves that exact patch. `Auto` applies changes unattended. |
| `resources` | `Pod`, `Deployment` | Kinds that may be remediated: `Kind`, `group/Kind` or `group/version/Kind`. |
| `allowedRepositories` | none | Image repositories that may be used besides the one the container already uses. An exact repository (`ghcr.io/acme/app`) or a prefix (`ghcr.io/acme/*`). |
| `registryLookup` | `Anonymous` | Whether the operator asks the registry of the failing image which references exist. `PullSecrets` signs in with the `imagePullSecrets` of the pod template. `Disabled` makes no requests. |
| `maxAttempts` | `2` | Changes tried for one failing image before giving up. |
| `cooldown` | `10m` | Minimum time between two changes to the same target. |
| `verificationTimeout` | `10m` | Time a change has to become healthy before it is rolled back. |
| `maxInFlight` | `1` | Unverified changes allowed in the whole cluster before another one starts. |

## Review and approve

```sh
kubectl get mutations -o wide
kubectl patch mutation <name> --type=merge \
  -p '{"spec":{"approvedPatchHash":"<status.patchHash>"}}'
```

The hash covers the target, the container, the current image and the proposed image. If any of them changes, the approval no longer applies. Status updates and scaling do not affect it.

## How an image is chosen

The operator collects images that are known to exist, in this order:

1. The image of an earlier revision of the workload that still has available pods. The operator returns to it without asking the model.
2. Images of earlier revisions that no longer run, if the registry confirms them.
3. Up to eight tags of the same repository that resemble the failing tag.

For 2 and 3 the model chooses a number from the list, or declines. It cannot supply an image. It receives the container name, the image references, the reason and the finding text. It does not receive the manifest. With `anonymized: true` the names that the analyzer marked as sensitive are masked in the finding text; container names and image references are not.

The operator proposes nothing when:

- the image exists in the registry, or the registry denied access, is unavailable or is rate limited. Another image would hide the real problem.
- more than one container of the workload fails.
- no allowed image is known to exist.

## What can be changed

| Target | Behavior |
|---|---|
| Deployment, DaemonSet, CronJob, Pod without a controller | Can be applied |
| StatefulSet, DaemonSet with `OnDelete` | Proposal only. Kubernetes does not replace the failing pods by itself. |
| Anything managed by Argo CD, Flux or Helm | Proposal only. Change the source instead. |
| Job, ReplicaSet, targets of another controller | Not supported. The change would be rejected, reverted or have no effect. |

A finding for a pod is resolved to the object that defines its desired state, for example Pod → ReplicaSet → Deployment. Each target has one `Mutation`, however many of its pods fail.

## Lifecycle

| Phase | Meaning |
|---|---|
| 0 Not started | Waiting to make a proposal |
| 6 Proposed | Recorded in `status`; waiting for approval, a free slot, or a manual change |
| 1 Applying | The intent is recorded; the patch follows |
| 2 Applied, 4 Verifying | Waiting for the rollout |
| 3 Successful | Every replica runs the new image and is available, or the failure went away without a change |
| 7 Rolling back | The change did not become healthy in time |
| 5 Aborted | No safe change, or somebody else changed the image |
| 8 Failed | All attempts were rolled back |

The operator checks everything against live objects right before it writes: the switch, the mode, the approval, the target UID and the policy. The patch is dry-run first and fails if the object changed in the meantime. An aborted or failed `Mutation` starts again when the target fails with a different image.

Deleting a `Mutation` cancels it. It does not revert a change that was already applied. A CronJob is verified at its next run and has no verification timeout.

`k8sgpt_remediation_outcomes_total` counts the outcomes `fixed`, `resolved`, `failed` and `declined`.

## Permissions

The operator changes workloads as a separate `remediator` ServiceAccount, which can only get and patch the kinds that can be applied. The operator's own ServiceAccount can read the cluster and write what it deploys: K8sGPT Deployments, Services, ServiceAccounts and their cluster roles.

The Helm chart also installs a `ValidatingAdmissionPolicy` on Kubernetes 1.30 and later. It lets only the operator create Mutations or change their target, owner and status. Other users with update access can only set `approvedPatchHash`. `make deploy` does not install this policy, so restrict access to `mutations` with RBAC there.

The registry lookup connects from the operator to the registry host named in the workload. Loopback and link-local addresses are refused. Use `registryLookup: Disabled` if the operator must not make outbound requests.

## Upgrade

Helm does not upgrade CRDs. Apply them before you upgrade the operator:

```sh
kubectl apply --server-side --force-conflicts -f chart/operator/crds/
```

- `mode` defaults to `Propose`. To keep applying changes unattended, set `mode: Auto`.
- Unfinished Mutations of earlier versions are aborted. Delete old Mutations: they can contain full manifests, including literal secrets.
- `similarityRequirement` and the `similarityScore`, `originConfiguration` and `targetConfiguration` fields of a Mutation are no longer used.
- The `core.k8sgpt.ai/auto-remediation-allowed-paths` annotation is no longer supported.

## Tests

- `go test ./internal/controller/remediation -run TestEvaluationSet -v` runs the evaluation set: broken workloads with their only acceptable answer, which is often no change. It uses a scripted model. To measure a real one, set `K8SGPT_EVAL_ADDRESS` and `K8SGPT_EVAL_BACKEND` to a running K8sGPT server.
- `make e2e-remediation` installs the chart on a new Kind cluster and checks proposal, approval, admission, rollout and rollback with a real K8sGPT server.
