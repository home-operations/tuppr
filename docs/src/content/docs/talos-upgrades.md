---
title: Talos upgrades
---

A `TalosUpgrade` declares a target Talos version for a set of nodes. tuppr
health-checks the cluster, then rolls the version out node-by-node (or in
parallel batches), draining and rebooting each node and verifying it returns
`Ready` on the new version before moving on.

The only required field is the target version:

```yaml
apiVersion: tuppr.home-operations.com/v1alpha1
kind: TalosUpgrade
metadata:
  name: cluster
spec:
  talos:
    # renovate: datasource=docker depName=ghcr.io/siderolabs/talos
    version: v1.15.0
```

Everything below is optional and layers onto that. The full set of fields and
defaults lives in the CRD schema; this page covers the ones you'll reach for.

## Upgrade path validation

When a `TalosUpgrade` is created, or its `talos.version` or `nodeSelector`
changes, the admission webhook checks the target against what each selected
node runs now (its `osImage` and `kubeletVersion`), using the compatibility
tables Talos ships with its own tooling. It **rejects** the change when:

- the node's Talos version can't be upgraded (or downgraded) straight to the
  target. Talos's installer would refuse it anyway, but only after the node
  was cordoned and drained.
- the target Talos release doesn't support the Kubernetes version the node
  runs. Talos only checks this when it validates the machine config, after
  the node has already rebooted into the new version. Upgrade Kubernetes
  first (or pick a Talos release that supports it).

A node's own `tuppr.home-operations.com/version` annotation is its target (see
[per-node overrides](#per-node-overrides)), and a rejection names the nodes
it pins. An annotation must use the same `vX.Y.Z` format as `talos.version`,
because tuppr uses it as the installer image tag, so the webhook rejects one
that doesn't (for example `1.13.0` or `latest`). Pre-release targets such as
`v1.14.0-alpha.1`, `v1.14.0-beta.0` and `v1.14.0-rc.2` are checked like the
1.14 release. The webhook also rejects an invalid `nodeSelector`.

The webhook warns when a node would be downgraded, and when the target isn't
in the compatibility data the running tuppr release was built with (such as
a Talos release newer than it). In the second case, the upgrade path and
Kubernetes support aren't checked. If a `KubernetesUpgrade` is in progress,
the target must support both the Kubernetes version each node runs now and
that upgrade's target version. The `TalosUpgrade` waits for the
`KubernetesUpgrade` to finish, but it starts anyway if that upgrade fails. If
only the running version is unsupported, apply the `TalosUpgrade` again after
the `KubernetesUpgrade` completes. Nodes that don't report a Talos version are
skipped. If the nodes can't be listed, the check is skipped
rather than blocking the change.

The check runs at admission only. Changes on the Node side afterwards, such
as a new annotation, a relabel that brings a node into the selector, or a
node joining, aren't re-checked.

## Health checks

Health checks are [CEL](https://cel.dev/) expressions evaluated against live
cluster objects before an upgrade proceeds (for a `TalosUpgrade`, before each
node or batch). Every check must pass. While any fails, the run waits in
`HealthChecking` and re-evaluates them every 30 seconds, backing off to every
5 minutes while they keep failing. The status message names each failing
check (by its `description`, or its kind, namespace and name or label
selector), and `status.healthChecksFailingSince` says since when. A failing
check never fails the upgrade, so the run waits until it passes or you change
the spec. The `timeout` field has no effect.

```yaml
spec:
  healthChecks:
    # All nodes Ready
    - apiVersion: v1
      kind: Node
      expr: status.conditions.filter(c, c.type == "Ready").all(c, c.status == "True")
      description: all nodes Ready

    # A named Deployment fully rolled out
    - apiVersion: apps/v1
      kind: Deployment
      name: critical-app
      namespace: production
      expr: status.readyReplicas == status.replicas

    # Objects selected by labels
    - apiVersion: apps/v1
      kind: Deployment
      namespace: production
      labelSelector:
        matchLabels:
          app.kubernetes.io/part-of: critical-platform
      expr: status.readyReplicas == status.replicas

    # A custom resource
    - apiVersion: ceph.rook.io/v1
      kind: CephCluster
      name: rook-ceph
      namespace: rook-ceph
      expr: status.ceph.health in ["HEALTH_OK"]
```

Results are emitted as Events on the resource: a `HealthChecksFailed` warning
when checks start failing or the failure changes, and `HealthChecksPassed`
when they pass, so a run waiting on failing checks is visible in
`kubectl describe`. The warning also gives the read or CEL error for each
check that tuppr cannot evaluate. The status message does not include that
error.
A check with
`skipAfterPreHooks: true` is left out of every run once
[pre-hooks](#prepost-upgrade-hooks) have completed; a run with no checks left
emits no Events.

Health checks are also available on [`KubernetesUpgrade`](/kubernetes-upgrades/).

### Built-in cluster health gate

Before every batch, before the user health checks above, and before a run that
upgraded nodes completes, a `TalosUpgrade` waits until the nodes it selects and
every control-plane node are healthy:

- the Kubernetes node is `Ready`;
- the node's Talos `MachineStatus` is `running` and ready (what
  `talosctl get machinestatus` shows: time sync, network, required services
  including `etcd` on control-plane nodes, static pods, and the node);
- etcd has exactly one voting member per control-plane node, none still a
  learner, and every member reports a leader and no errors.

Nodes outside the selection that are not control-plane nodes are not checked,
so a powered-off node still registered in another pool does not block the run.

A node that just upgraded reports its new version as soon as the Talos API is
back, before it has rejoined etcd or Kubernetes. Talos 1.13 and newer accept an
upgrade without checking etcd (only the legacy upgrade API used before 1.13 did),
so nothing else stops the next control-plane reboot while etcd is still
degraded. This gate holds the next batch,
and the run's completion (which would unblock a queued `KubernetesUpgrade` and
start post-hooks), until it has. While it waits, the run stays in
`HealthChecking` with the failing condition in its message; the controller log
has the underlying Talos error. Each check gives up after a minute and is
retried 30 seconds later. If the maintenance window closes while the run waits,
the run stays in `HealthChecking` until the nodes recover, because
`MaintenanceWindow` does not hold back a `KubernetesUpgrade`.

`skipAfterPreHooks` does not apply to the gate: a cluster that never becomes
healthy keeps the run waiting rather than upgrading the next node.
`spec.policy.force` skips the etcd check (the node checks still apply), which
is the only way past an etcd that cannot become healthy.

Control-plane nodes are found by the `node-role.kubernetes.io/control-plane`
label; if no node carries it, the etcd membership check is skipped. A cluster
with exactly two control-plane nodes passes the gate, but rebooting either of
them loses etcd quorum until it is back: Talos older than 1.13 refuses that
upgrade, 1.13 and newer do not. Run three or more control-plane nodes.

## Policy

`spec.policy` tunes how the upgrade runs:

| Field                 | Default   | Effect                                                                                                                                                                                                                                                                                                                           |
| --------------------- | --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `debug`               | `false`   | Verbose upgrade logging.                                                                                                                                                                                                                                                                                                         |
| `force`               | `false`   | Skip etcd health checks: the etcd check of the [cluster health gate](#built-in-cluster-health-gate), and Talos's own, which run only on Talos's legacy upgrade API, which talosctl uses when the node or talosctl is older than Talos 1.13. One-at-a-time control-plane upgrades apply either way. Dangerous - can break quorum. |
| `placement`           | `hard`    | How strictly the upgrade Job avoids the target node (`hard` or `soft`).                                                                                                                                                                                                                                                          |
| `rebootMode`          | `default` | `default`, or `powercycle` for nodes that don't reboot cleanly.                                                                                                                                                                                                                                                                  |
| `stage`               | `false`   | Stage the upgrade and apply it on the next reboot (two reboots total). Only takes effect on Talos's legacy upgrade API, which talosctl uses when the node or talosctl is older than Talos 1.13.                                                                                                                                  |
| `waitForVolumeDetach` | `false`   | Drain and wait for CSI volumes to detach before the reboot (see below).                                                                                                                                                                                                                                                          |
| `drainTimeout`        | unset     | Timeout for `talosctl`'s own node drain (talosctl 1.13+, default 5m). If the drain exceeds it the upgrade fails without rebooting; raise it for nodes hosting several PDB-gated workloads. Keep it below `timeout`.                                                                                                              |
| `timeout`             | `30m`     | Per-node upgrade timeout, including how long a node may take to become ready after its reboot before being marked failed.                                                                                                                                                                                                        |

:::tip[waitForVolumeDetach]
Set this when a fast reboot could orphan a mount and pin a volume to the node -
which surfaces as a `Multi-Attach` error when the pod reschedules. tuppr drains
the node and waits for its CSI volumes to detach before rebooting. No effect on
single-node clusters.
:::

## Node selection

Without a selector, a plan targets all nodes. Use `spec.nodeSelector` (a
standard label selector) to scope it - useful for opt-in labels or splitting a
cluster into plans:

```yaml
spec:
  nodeSelector:
    matchExpressions:
      - { key: tuppr.home-operations.com/upgrade, operator: In, values: ["enabled"] }
      - { key: node-role.kubernetes.io/control-plane, operator: DoesNotExist }
```

Multiple plans with different selectors queue; see [Upgrade
coordination](/coordination/).

## Parallel upgrades

By default nodes upgrade one at a time. `spec.parallelism` raises the batch
size:

```yaml
spec:
  talos:
    version: v1.13.7
  parallelism: 3 # up to 3 nodes at once
```

The webhook requires `parallelism >= 1` and no greater than the number of nodes
the selector matches.

Parallelism applies to worker nodes only. Control-plane nodes are always
upgraded one at a time, in a batch of their own, because each reboot takes an
etcd member offline. Talos 1.13 and newer do not prevent two at once (only the
legacy upgrade API before 1.13 did), so tuppr enforces it.

Nodes are queued with the node running the tuppr controller first, then by name.
A control-plane node at the front of the queue is upgraded alone. When a worker
is at the front, the batch fills with the next workers in queue order, and
control-plane nodes wait for their turn at the front.

The rule also holds across `TalosUpgrade` resources: before starting a
control-plane node, tuppr waits while any other control-plane node has an
unfinished upgrade Job from any plan, or still carries the
`tuppr.home-operations.com/upgrading` label. A plan does not wait on the label
of a node it selects and has already upgraded. A label left behind on any other
node (for example by a plan deleted mid-upgrade) holds every control-plane
upgrade until you remove it. The run's message names the node.

When `parallelism > 1`:

- Health checks run once **before each batch**, not per node.
- Drain (if configured) runs on all batch nodes before any upgrade Job starts.
- The batch waits for every node's Job to finish before the next batch begins.
- Any failure in a batch stops further batches.
- `status.currentNodes` lists the active batch.

## Installer pre-pull

Before the first node is cordoned, tuppr pulls each node's resolved installer
image into the node's image store (the per-node resolution described in
[How the upgrade image is resolved](#how-the-upgrade-image-is-resolved)). An
unreachable registry, a missing schematic, or a wrong tag then parks the run
with a clear `PrePullFailed` status - before anything is drained - instead of
failing mid-roll with one node down. The upgrade's own image pull becomes a
no-op, since Talos skips images that are already present.

Pre-pull is on by default. It requires the node to be running Talos v1.13 or
newer (the `ImageService` API); older nodes are skipped with an event and
upgrade exactly as before. Disable it for airgapped clusters that seed images
out of band, or when the extra pull is unwanted on constrained links:

```yaml
spec:
  talos:
    version: v1.13.7
    prePull: false
```

A pull that reports no progress for 90 seconds fails fast (a registry serving
errors that the node retries internally would otherwise be indistinguishable
from a slow link), while a slow but progressing pull gets up to 10 minutes. A
parked run retries with backoff (1 minute doubling to a 5 minute cap) and
resumes on its own once the registry serves the image; partial pulls resume
where they left off. The retry streak is tracked in `status.prePullFailure`
(attempt count and last error) and surfaced in the status message, so a
crash-looping pre-pull is visible in `kubectl get talosupgrade` rather than
only in events. Pulled images are
tracked per node in `status.prePulledNodes`, keyed by the resolved ref and the
Node UID: a node that joins (or becomes eligible) mid-run, is recreated under
the same name, or whose resolved image changes, is pre-pulled before its next
batch.

## Draining

```yaml
spec:
  drain:
    enabled: true
    # disableEviction: false  # force delete instead of evicting
```

:::caution[Deprecated]
`spec.drain` is deprecated. `talosctl` 1.13+ drains the node itself as part of
the upgrade (disable with `policy.nodrain`), and `policy.waitForVolumeDetach`
covers the CSI detach case. Note that `disableEviction: true` deletes pods that
a PodDisruptionBudget would protect, which can stall operators that expect an
orderly eviction (e.g. a CloudNativePG primary switchover).
:::

tuppr cordons the node, evicts its pods, and waits for them to terminate before
the reboot, then uncordons the node after a verified upgrade. While it is set,
`talosctl`'s own drain is disabled so the node isn't drained twice. This also applies
to a single-node cluster, where `talosctl`'s own drain is disabled: evicted pods
stay Pending until the node is uncordoned. `policy.waitForVolumeDetach` on its
own never drains a single node.

Unless `disableEviction` is set, evictions respect PodDisruptionBudgets. Pods are
evicted concurrently, and an eviction that a budget refuses is retried every 5
seconds, as `kubectl drain` does. That gives a budget time to allow it once
another replica is ready, or an operator time to react to the cordon, such as a
database switching its primary to another node. Retries and the wait for evicted
pods to terminate share the node's 10-minute drain timeout. A drain that times
out uncordons the node, and the run retries the batch a minute later.

## Pre/post-upgrade hooks

Run side-effecting Jobs around the whole run - for example, set and clear Ceph
`noout` so brief reboots don't trigger rebalancing:

```yaml
spec:
  talos:
    version: v1.13.7
  hooks:
    pre:
      - name: ceph-set-noout
        image: registry.k8s.io/kubectl:v1.38.0
        args:
          ["-n", "rook-ceph", "exec", "deploy/rook-ceph-tools", "--", "ceph", "osd", "set", "noout"]
        serviceAccountName: tuppr-ceph-hooks
        backoffLimit: 4 # the toolbox pod may be restarting
    post:
      - name: ceph-unset-noout
        image: registry.k8s.io/kubectl:v1.38.0
        args:
          [
            "-n",
            "rook-ceph",
            "exec",
            "deploy/rook-ceph-tools",
            "--",
            "ceph",
            "osd",
            "unset",
            "noout",
          ]
        serviceAccountName: tuppr-ceph-hooks
        backoffLimit: 4 # the toolbox pod may be restarting
  healthChecks:
    # noout puts Ceph in HEALTH_WARN, so this check only gates the initial run
    - apiVersion: ceph.rook.io/v1
      kind: CephCluster
      name: rook-ceph
      namespace: rook-ceph
      expr: status.ceph.health in ["HEALTH_OK"]
      skipAfterPreHooks: true
```

The example runs `ceph` inside the
[Rook toolbox](https://rook.io/docs/rook/latest-release/Troubleshooting/ceph-toolbox/),
so the Ceph credentials stay in the `rook-ceph` namespace. It needs the toolbox
Deployment (`toolbox.enabled: true` in the `rook-ceph-cluster` chart) and a
service account that can exec into it:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: tuppr-ceph-hooks
  namespace: system-upgrade # the namespace tuppr is installed into
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: tuppr-ceph-hooks
  namespace: rook-ceph
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    resourceNames: ["rook-ceph-tools"]
    verbs: ["get"]
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "watch"]
  - apiGroups: [""]
    resources: ["pods/exec"]
    verbs: ["create"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: tuppr-ceph-hooks
  namespace: rook-ceph
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: tuppr-ceph-hooks
subjects:
  - kind: ServiceAccount
    name: tuppr-ceph-hooks
    namespace: system-upgrade
```

This role can exec into every pod in `rook-ceph`, so do not use the service
account for anything else.

- **Pre-hooks** run sequentially after the initial health check, before any node
  is touched. A failed pre-hook skips the upgrade and marks the run `Failed`
  (post-hooks still run as cleanup).
- **Post-hooks** run sequentially once the upgrade reaches a terminal state
  (success or failure), if any pre-hook was attempted. Their failures are logged
  and recorded but don't change the upgrade outcome.
- Health checks still run before every batch after the pre-hooks. A check the
  pre-hooks invalidate for the upgrade window (Ceph is `HEALTH_WARN` while
  `noout` is set) must set `skipAfterPreHooks: true`: it then gates only the
  initial check before the hooks, otherwise every later check fails and the
  upgrade stalls before its first batch. Other checks keep gating each batch,
  so a pre-hook that pauses CI runners doesn't switch off the Ceph check.
- Each hook is a Job in the controller namespace with the same non-root,
  capabilities-dropped posture as the upgrade Job. Mount credentials via
  `volumes` / `envFrom`, and set `serviceAccountName` if you need cluster-API
  access.

Phase progression with hooks:

```text
Pending → HealthChecking → PreHook → (Draining → Upgrading → Rebooting per batch) → PostHook → Completed
```

## Maintenance windows

Restrict when upgrades may **start**. An in-progress upgrade always runs to
completion.

```yaml
spec:
  maintenance:
    windows:
      - start: "0 2 * * 0" # cron: Sunday 02:00
        duration: "4h" # max 168h; warns if < 1h
        timezone: "Europe/Paris" # IANA tz, default UTC
```

- Upgrades stay `Pending` outside every window.
- The webhook rejects a schedule that never fires, such as `0 0 30 2 *`.
- Multiple windows are a union (any open window allows a start).
- A `TalosUpgrade` re-checks the window between nodes.
- No windows configured → upgrades start immediately.

## Alertmanager silences

Every node reboot during an upgrade fires a burst of expected alerts
(`CephMonDown`, `KubeNodeUnreachable`, `TargetDown`, ...). tuppr knows exactly
when that window starts and ends, so it can hold an Alertmanager silence open
for the run.

The connection is operator-level (credentials stay out of CRs - see the
[chart values](/configuration/)); which alerts get silenced is per-resource
and user-authored, same philosophy as `healthChecks`:

```yaml
# Helm values
silences:
  enabled: true
  alertmanager: # where the silences are created
    address: http://alertmanager.monitoring.svc:9093
    secretName: tuppr-alertmanager # optional: Secret of HTTP headers (Authorization, X-Scope-OrgID)
```

```yaml
# TalosUpgrade
spec:
  silences: # requires silences.* configured in the Helm chart
    - matchers:
        - name: alertname
          value: ^(CephMonDown|CephOSDDown|KubeNodeUnreachable|TargetDown)$
          matchType: "=~" # "=", "!=", "=~", "!~"
      maxDuration: 2h # default 4h
```

Each list entry is one Alertmanager silence, held for the whole run.

:::caution[Matchers within one silence are ANDed]
Alertmanager semantics: a silence matches an alert only when **all** its
matchers do. To cover alternatives, use a regex value (as above); to silence
independent scopes - say Ceph alerts only in `namespace=rook-ceph` plus a
cluster-wide `TargetDown` - use separate `silences` entries, one per scope.
:::

Anything speaking the Alertmanager v2 silences API works: Prometheus
Alertmanager, VMAlertmanager, or Grafana-managed alerting behind its prefix.

### The silence is a lease, not a timer

tuppr never guesses how long the run will take. It creates a **short silence
(~25m) and re-extends it on every reconcile** while the run is active, then
expires it down to a ~5m tail at the terminal phase (so the last reboot's
alert tail stays covered). Every failure mode converges to "the silence lapses
within its TTL":

- Controller crash or CR deleted mid-run → lapses on its own.
- Alertmanager unreachable → logged and evented, **never gates the upgrade**;
  a failed creation is retried on the following reconciles, up to
  `maxDuration`.
- Run parked (`MaintenanceWindow`, or a `Pending` wait such as coordination or
  an unreachable node) → lapses; re-established when the run resumes, before
  the next node drains. A cluster parked overnight should alert. The
  brief `Pending` between two batches is not a park.
- Suspending the CR (the `suspend` annotation) expires the silence immediately.

Two details worth knowing:

- The silence is created only once the run **leaves its initial health check**,
  so alerts stay live while the cluster is still being verified - and it keeps
  being extended through inter-batch health checks, so there is no mid-run gap.
- A run that is active but stuck (health checks failing for hours because
  something is genuinely broken) stops extending once the continuous hold
  exceeds an entry's `maxDuration`, emitting a `SilenceMaxDurationReached`
  event (once) - you get paged again instead of masking a real failure. The
  budget re-arms when the hold is released, so a run resumed after a long
  park silences its remaining reboots normally. Without a park, one hold
  spans every batch of the run, so set `maxDuration` above the longest run
  you expect.

The silence IDs are visible in `.status.alertSilenceIDs` (indexed like
`spec.silences`), and their lifecycle is emitted as Events (`SilenceCreated`,
`SilenceExpired`, ...) on the resource. Configuring `spec.silences` without the
operator-level Alertmanager connection warns at apply time (admission webhook)
and as a `SilencesNotConfigured` event.

:::tip[Alternative: Alertmanager inhibition]
If you'd rather keep alert routing entirely in Alertmanager, you can wire an
inhibition rule keyed on tuppr's `tuppr_talos_upgrade_phase` metric (via an
always-firing "upgrade in progress" alert) instead - zero tuppr configuration,
at the cost of maintaining the alert + `inhibit_rules` by hand.
:::

## Per-node overrides

Annotations on a **Node** override the plan for that node - handy for a canary
version or a different installer flavor.

| Annotation                              | Purpose                                                            | Example                           |
| --------------------------------------- | ------------------------------------------------------------------ | --------------------------------- |
| `tuppr.home-operations.com/version`     | Target Talos version for this node.                                | `v1.12.1`                         |
| `tuppr.home-operations.com/factory-url` | Switch the node's installer flavor on the next upgrade.            | `factory.talos.dev/aws-installer` |
| `tuppr.home-operations.com/schematic`   | Companion to `factory-url`; the schematic to build the image with. | `b55fbf...`                       |

```bash
# Pin one node to a different version
kubectl annotate node worker-01 tuppr.home-operations.com/version="v1.12.1"

# Switch a node to a factory flavor at the next upgrade
kubectl annotate node hcloud-01 \
  tuppr.home-operations.com/factory-url="factory.talos.dev/hcloud-installer" \
  tuppr.home-operations.com/schematic="314b18a3f89d..."
```

The `factory-url` and `schematic` annotations take effect only when the node's
Talos version changes too. On their own they never start an upgrade.

### Changing a node's schematic

tuppr compares Talos versions only, so a new system extension or kernel argument
does not start an upgrade. Roll it out with the tool that manages your machine
config:

1. If a run is active, [suspend it](/operations/#suspend-and-resume). An upgrade
   Job that already runs continues, so wait until it finishes and its node is
   `Ready`.
2. Put the new schematic in the node's install image and apply the machine
   config. If the node has the `factory-url` and `schematic` annotations, set
   `schematic` to the new value too. Otherwise the next version upgrade brings
   the old schematic back.
3. Upgrade the node to that image, for example with
   `talosctl upgrade --image <install-image>` or
   [`topf upgrade`](https://postfinance.github.io/topf/latest/commands/upgrade/).
4. If you suspended a run, resume it.

The next version upgrade keeps the new schematic. If you do only step 2 or only
step 3, the install image and the running node can name different schematics. The
next run then stays `Pending` with an error and upgrades no further nodes. It
continues on its own once the two match.

### How the upgrade image is resolved

tuppr derives the image from each node's runtime state and
`.machine.install.image` - no per-platform branching:

1. **`factory-url` override** → builds `<factory-url>/<schematic>:<version>`. The
   schematic comes from the `schematic` annotation if set, otherwise from the
   node's runtime `ExtensionStatus`.
2. **Default** → version-swaps the node's current install image. A factory
   install stays on its factory base + schematic, and a private-registry path is
   preserved. A vanilla install on `ghcr.io/siderolabs/installer` stays vanilla
   up to v1.13; from v1.14, which Talos stopped publishing that image for, it
   moves to the Image Factory installer for the node's platform with the default
   (empty) schematic.
3. **Safety net** → refuses with a clear error when the runtime schematic isn't
   in the install-image path (see
   [Changing a node's schematic](#changing-a-nodes-schematic)), or when reinstalling
   the canonical generic installer would silently wipe installed system
   extensions.

### Private registries

Before each batch, the controller checks that the registry serves the node's
target image. The node pulls the image with the registry credentials from its
machine config, but that check runs in the controller pod, which can't read
them. For a registry that rejects anonymous pulls, give the controller its own
credentials: create a `kubernetes.io/dockerconfigjson` Secret in tuppr's
namespace and mount it as a Docker config through the chart values. Without
it, the upgrade stays `Pending` with reason `WaitingForImage` and an
`UNAUTHORIZED` error.

```yaml
env:
  - name: DOCKER_CONFIG
    value: /var/run/secrets/registry
volumes:
  - name: registry-auth
    secret:
      secretName: my-registry-secret
      items:
        - key: .dockerconfigjson
          path: config.json
volumeMounts:
  - name: registry-auth
    mountPath: /var/run/secrets/registry
    readOnly: true
```

## talosctl image

The upgrade Job's `talosctl` version is auto-detected. Pin it if needed:

```yaml
spec:
  talosctl:
    image:
      repository: ghcr.io/siderolabs/talosctl
      tag: v1.11.0
      pullPolicy: IfNotPresent
```
