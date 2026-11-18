# Contributing to Feyns

Thanks for helping. Feyns is pre-alpha, so the API and the code layout still change often. If you plan anything bigger than a small fix, open an issue first so we can agree on the approach before you write code.

## Ways to help

- Report a bug or a confusing behaviour in an issue. Include your Kubernetes version, container runtime (containerd or CRI-O), CRIU version and what you ran.
- Pick up an issue labelled `good first issue` or `help wanted`. Comment on it so nobody else starts the same work.
- Improve the docs, the samples or the error messages.
- Write a proposal for a design change (see below).

Please do not report security issues in public issues. Follow [SECURITY.md](SECURITY.md) instead.

Everyone taking part in Feyns follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Set up

You need Go (the version in `go.mod`), Docker, [kind](https://kind.sigs.k8s.io/), kubectl and make. On macOS, Docker needs a Linux VM such as Colima.

```sh
git clone https://github.com/feyns/feyns.git
cd feyns
kind create cluster --name feyns-dev
kubectl config current-context    # must print kind-feyns-dev before you go on
make install                      # install the CRDs into that cluster
```

Always check your kube context before `make install`, `make deploy` or `make run`. They act on whatever cluster your kubeconfig points at.

## Make a change

1. Fork the repo and create a branch from `main`.
2. Make one logical change. Keep unrelated fixes for a separate pull request.
3. Run the checks:

   ```sh
   make generate   # regenerates CRDs, RBAC and DeepCopy code, then runs go fmt
   make lint       # golangci-lint, including formatting and spelling
   make test       # unit tests against a local API server (envtest)
   ```

4. Commit with a sign-off and a conventional commit message (see below).
5. Open a pull request against `main` and describe what changed and why.

### Working with kubebuilder

Feyns is scaffolded with [kubebuilder](https://book.kubebuilder.io/).

- API types live in `api/v1alpha1/*_types.go`. Validation and defaults are kubebuilder markers in comments above each field.
- After you change a type or a marker, run `make generate` and commit the generated files with your change.
- Never edit generated files by hand: `config/crd/bases/*`, `config/rbac/role.yaml`, `**/zz_generated.*.go` and `PROJECT`.
- Never remove `// +kubebuilder:scaffold:*` comments. The CLI adds code at those lines.
- Scaffold new APIs and webhooks with `kubebuilder create api` and `kubebuilder create webhook` rather than creating the files yourself.
- Every field needs a one-line comment. It becomes the description users see in `kubectl explain`.

## Commits

Sign off every commit under the [Developer Certificate of Origin](https://developercertificate.org/). The sign-off says you wrote the change or have the right to submit it.

```sh
git commit -s -m "feat(api): add maxPauseSeconds to MigrationPolicy"
```

Use [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): what changed`, in the imperative and in lower case. Common types are `feat`, `fix`, `docs`, `test`, `refactor`, `build` and `chore`. Common scopes are `api`, `controller`, `agent`, `samples` and `docs`.

Keep each commit to one logical change, and make sure every commit builds and passes the tests on its own.

## Pull requests and review

- Every pull request needs approval from at least one maintainer who did not write it. Nobody merges their own pull request.
- CI runs lint, unit tests and the e2e suite on kind. A pull request merges only when all of them pass.
- Reviewers aim to answer within two working days. If you hear nothing, ping the pull request.
- Expect questions. Review is how we keep the design consistent, not a judgement of you.

## Proposals

Changes larger than a bug fix go through a short proposal before the code: a new resource or field, a change to how migration works, a new dependency, or anything that changes user-facing behaviour.

Write it as a Markdown file in `docs/proposals/` named `NNNN-short-title.md` and open it as a pull request. Cover:

- The problem, and who has it.
- The proposed change, with example YAML if it touches the API.
- Alternatives you considered and why you rejected them.
- What could go wrong: failure modes, upgrade impact and security.

The proposal is discussed on the pull request and in the community call. Implementation starts once it is merged.

## Decisions

Decisions are made in the open: on issues, pull requests, proposals and community call notes. Chat is fine for coordination, but anything decided there gets written down on the relevant issue or pull request.

## Licence

By contributing you agree that your contribution is licensed under the Apache License 2.0, the same as the rest of the project.
