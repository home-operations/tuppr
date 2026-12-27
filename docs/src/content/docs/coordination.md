---
title: Upgrade coordination
---

tuppr keeps upgrades from fighting each other, so you can apply many upgrade
resources at once. A `KubernetesUpgrade` waits while any `TalosUpgrade` is
queued or in progress. A `TalosUpgrade` waits while another upgrade is in
progress. Control-plane nodes are upgraded **one at a time across every plan**.

|                   | `TalosUpgrade`                                         | `KubernetesUpgrade`           |
| ----------------- | ------------------------------------------------------ | ----------------------------- |
| Scope             | Talos on selected nodes                                | Kubernetes cluster-wide       |
| Resources allowed | Many (they take turns between batches)                 | Exactly one                   |
| Within a plan     | Sequential, or parallel workers via `spec.parallelism` | Single controller node        |
| Reboot            | Yes                                                    | No                            |
| Health checks     | Before each node/batch                                 | Before the upgrade            |
| Blocked by        | Any other in-progress upgrade                          | Any other in-progress upgrade |

## Multiple TalosUpgrade plans queue

You may create several `TalosUpgrade` resources targeting different node groups
(for example one per zone). A plan does not start a batch while another plan is
in progress. It waits in `Pending` instead. Within a single plan, use
[`spec.parallelism`](/talos-upgrades/#parallel-upgrades) to upgrade several
worker nodes concurrently.

Plans take turns between batches, not between runs. A running plan shows
`Pending` for a moment between batches and while it retries an error, so
another plan can start in that gap. It first waits for each upgrade or hook Job
of the other plan that still runs, even if that plan is suspended. A worker node
can still be rebooting after its Job finished, so worker nodes of different
plans can be down at the same time.
Control-plane nodes have a guard that does not depend on phases: tuppr never
starts a control-plane upgrade while another control-plane node's upgrade is in
flight, from any plan (see
[Parallel upgrades](/talos-upgrades/#parallel-upgrades)).

```yaml
apiVersion: tuppr.home-operations.com/v1alpha1
kind: TalosUpgrade
metadata:
  name: workers-west
spec:
  talos:
    version: v1.13.7
  nodeSelector:
    matchLabels:
      topology.kubernetes.io/zone: west
---
apiVersion: tuppr.home-operations.com/v1alpha1
kind: TalosUpgrade
metadata:
  name: workers-east
spec:
  talos:
    version: v1.13.7
  nodeSelector:
    matchLabels:
      topology.kubernetes.io/zone: east
```

:::caution[Overlapping node selectors]
If two plans select the same node, the admission webhook issues a warning at
creation. It is allowed but discouraged: alternating plans can repeatedly
upgrade the same node.
:::

## Only one KubernetesUpgrade

A Kubernetes upgrade affects the entire cluster, so tuppr allows **exactly one**
`KubernetesUpgrade` resource - the admission webhook rejects a second. To
upgrade again, edit `spec.kubernetes.version` on the existing resource.

## The two kinds never run concurrently

A `TalosUpgrade` and a `KubernetesUpgrade` cannot run at the same time -
changing Talos on nodes while changing the Kubernetes version could destabilize
the cluster. Whichever reaches `InProgress` first runs to completion; the other
waits in `Pending` with a message like:

> Waiting for Talos upgrade 'cluster' to complete before starting Kubernetes upgrade

and starts **automatically** once the active upgrade reaches `Completed`. If you
only ever apply one kind, it starts immediately with no blocking.
