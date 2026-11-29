---
title: Requirements
---

## Cluster

- A **Talos Linux** cluster with the Talos API reachable from the controller.
- A **namespace** for the controller (the examples use `system-upgrade`).

## Talos API access

The controller upgrades nodes over the Talos API, so the namespace it runs in
must be granted `os:admin` access. Apply this machine config to **every** node
(control plane and workers):

```yaml
machine:
  features:
    kubernetesTalosAPIAccess:
      enabled: true
      allowedRoles:
        - os:admin
      allowedKubernetesNamespaces:
        - system-upgrade # the namespace tuppr is installed into
```

:::caution[Namespace must match]
`allowedKubernetesNamespaces` must list the exact namespace tuppr runs in. If it
does not, upgrade jobs cannot authenticate to the Talos API and every upgrade
fails at the first node.
:::

## Network policies

If your cluster restricts egress by default, two kinds of pod need a route to
the Talos API (port 50000 on every node): the controller pod and the pods of
the Talos and Kubernetes upgrade Jobs. The Job that upgrades Kubernetes also
needs a route to the Kubernetes API.

All of these pods run in the controller namespace, so a policy that selects
that namespace covers them. If your policies select pods by label instead, set
the same labels on both kinds of pod in the chart values:

```yaml
podLabels:
  egress.example.com/talos-api: allow
controller:
  jobPodLabels:
    egress.example.com/talos-api: allow
```

The label keys that tuppr and Kubernetes set on a Job pod are reserved, and the
controller does not start if `jobPodLabels` contains one of them:
`app.kubernetes.io/name`, `app.kubernetes.io/instance`,
`app.kubernetes.io/part-of`, `tuppr.home-operations.com/target-node`,
`batch.kubernetes.io/job-name`, `batch.kubernetes.io/controller-uid`,
`job-name` and `controller-uid`. The pods of
[hook](/talos-upgrades/#prepost-upgrade-hooks) Jobs do not get `jobPodLabels`, because a hook runs an
image that you choose.

## Versions

- tuppr upgrades Talos to exactly the version you set in a
  [`TalosUpgrade`](/talos-upgrades/); it does **not** enforce Talos's supported
  upgrade path. Step through minor versions yourself - see
  [Versioning and safe upgrade paths](/versioning/).
- The upgrade Job uses `talosctl`; its version is auto-detected but can be
  pinned per resource (`spec.talosctl.image`).

## Next

Install the chart and run your first upgrade in the
[Quickstart](/quickstart/).
