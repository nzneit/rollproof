# Registries, credentials and what is masked

This page is for a reader whose cluster pulls from a private registry, through a mirror, or with a certificate authority of its own. The README states the two rules a caller must know before the first run; this page holds the rest.

## 1. Status

This page is written from section 8 ("Secrets") and section 9 ("The run's registry", "Registries: credentials, mirrors and certificate authorities") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. Where the page and the design differ, the design wins.

## 2. The shape of the two blocks

Two blocks of `rollproof.yaml` say what the nodes pull and from where. The design gives their shape, with an entry for a host that needs a login, a certificate authority and a mirror, and an image stored under the repository that the release's manifests use (design, section 8, "The config file"):

```yaml
registries:                 # section 9: what the nodes need in order to pull
  - host: registry.example  # required; one entry for a host
    username: ${env.REGISTRY_USER}
    password: ${env.REGISTRY_PASSWORD}
    ca: certs/corp-ca.pem   # a PEM file with one or more certificates
    mirror: mirror.corp.example/registry-example   # no scheme; replaces the host

images:                     # section 9: images that are not in a registry yet
  orders:
    local: orders:candidate # or: archive: PATH
    as: registry.example/team/orders
```

A path in the file, such as the `ca` file, is relative to the folder that holds the file (design, section 8, "Paths").

## 3. Pulling from a private registry

`registries` tells the cluster's nodes how to pull from a host.

A `mirror` replaces the host: the nodes pull its images from the mirror alone, and a mirror that lacks an image fails the pull.

A `ca` adds a certificate authority for the place the nodes pull from.

## 4. Credentials

`username` and `password` go into a credentials file that every node mounts; any pod that mounts that path of its node can therefore read it, so give credentials that can only read and expire soon.

Write Docker Hub as `docker.io`.

## 5. Storing an image under the repository that the real manifests name

`as` in `images` stores an image under the repository that the real manifests name, so the manifest under test is the one that deploys.

The real manifests are the Kubernetes manifests that deploy the release, the ones its chart renders. `as` repeats the image repository that they use, for example `registry.example/team/orders`, so that the chart under test names the image as it does in that release (design, section 9, "How the caller's image gets in").

## 6. What is masked

A registry password is masked as `***` in the console, in `result.json` and in the evidence folder, in its plain form, its JSON spellings (with and without HTML escaping), its Go-quoted spelling, and the base64 of `USERNAME:PASSWORD` (padded and not); nothing else is masked.

## 7. Proxies

A mirror that the nodes must reach without a proxy goes into the caller's own `NO_PROXY`, which kind passes into the nodes (read in kind's source, not run).

## 8. Where the design says more

- [Section 9 of the design](specs/2026-11-13-rollproof-design.md#9-cluster-images-and-enterprise-settings) says in which order a node tries the run's registry and a mirror, how a mirror's path is read, where an entry's credentials go (a token service included), what becomes of a chart's own `imagePullSecrets` behind a mirror, and that Helm runs with the runner's own configuration.
- [Section 11 of the design](specs/2026-11-13-rollproof-design.md#11-security) ("Security") says what leaves the runner through the tool, and what the security review of 2026-11-25 found; its record is `docs/proofs/p13-security-review.md`.
