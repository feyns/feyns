# Feyns

<!-- logo: to come -->

**`kubectl drain` without killing pods.**

Feyns is a Kubernetes operator that moves a running pod from one node to another. It checkpoints the pod with CRIU through the kubelet checkpoint API, transfers the archive, and restores it on another node. The pod comes back with its memory intact in a new pod, so drains, spot reclaims and node upgrades stop throwing away in-memory work.

Status: pre-alpha. API group `feyns.io/v1alpha1`. 

## Why

Every node drain, spot reclaim, autoscaler scale-down and kernel upgrade kills the pods on that node. Kubernetes deletes the pod and schedules a fresh one from scratch. For stateless services with many replicas that is fine. For training jobs, slow-starting model servers and singletons it means lost work.

| Tool | What it does | What it does not do |
| --- | --- | --- |
| PodDisruptionBudget | Limits how many pods are killed at once | Each pod still restarts from zero |
| Rolling update / surge | Starts a replacement before killing the old pod | Needs 2+ stateless replicas. The replacement still cold-starts. No help for singletons or jobs |
| Application checkpointing | The app saves its own state | Every app has to write it, and it only covers what the author remembered to save |
| Graceful termination | Gives the pod time to finish | Finishing is not continuing. Work in flight is lost |

Feyns aims to be the platform-level answer i.e. move the pod instead of restarting it. If you run stateless web services with many replicas, rolling updates already serve you well and you do not need Feyns.

```mermaid
flowchart LR
    T[Cordon or manual request] --> C[Feyns controller]
    C -->|pick target| C
    C --> A1[Node agent, source node]
    A1 -->|kubelet checkpoint API, CRIU| AR[(Checkpoint archive)]
    AR --> S[(CheckpointStore, S3)]
    S --> A2[Node agent, target node]
    A2 -->|restore| P[New pod, memory intact]
    P -->|Ready| X[Service endpoints flip, source pod deleted]
```

## Custom Resource Definitions

Feyns watches the Kubernetes API server for the objects below and acts when a node they cover is cordoned or a move is requested. All of them live in the `feyns.io/v1alpha1` API group.

**MigrationPolicy** (`mp`), which defines which pods may be migrated, on which triggers, to which kind of node, and how long a pod may stay frozen. A pod is only ever touched if a policy's label selector matches it, and the API server rejects an empty selector.

### Planned

**CheckpointStore**, a cluster-scoped resource which defines where checkpoint archives are written: an S3-compatible bucket first, an OCI registry and direct node-to-node transfer later. Archives hold process memory, so encryption is always on.

**Migration**, which records one move of one pod: source node, target node, phase, pause time, bytes transferred and the reason it failed, if it did. The controller creates one per pod when a policy triggers, and a user can create one to move a pod by hand.

**WarmImage**, which defines a pod template and a warm-up probe. Feyns runs the pod once, waits for it to warm up, checkpoints it, and refreshes that checkpoint on a schedule.

**WarmPool**, which keeps a set number of pods restored from a WarmImage, idle and ready to hand out, so new replicas skip a slow start.

## Getting started (developers)

You need Go (see `go.mod`), Docker, [kind](https://kind.sigs.k8s.io/) and kubectl.

```sh
kind create cluster --name feyns-dev
kubectl config current-context        # should print kind-feyns-dev

make install                          # install the CRDs
kubectl apply -k config/samples/      # create the sample MigrationPolicy
kubectl get mp                        # list it by short name
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up, make a change and get it reviewed. In short:

- Sign off every commit under the [Developer Certificate of Origin](https://developercertificate.org/): `git commit -s`.
- Use [Conventional Commits](https://www.conventionalcommits.org/), one logical change per commit.
- Design changes larger than a bug fix start as a short proposal in `docs/proposals/`.
- Every pull request needs approval from someone other than its author. No self-merge.

Everyone taking part in Feyns follows the [Code of Conduct](CODE_OF_CONDUCT.md). To report a security problem, see [SECURITY.md](SECURITY.md); please do not open a public issue for it. GOVERNANCE and MAINTAINERS files are coming.

## Licence

Apache License 2.0. See the licence header in each source file and <http://www.apache.org/licenses/LICENSE-2.0>.

