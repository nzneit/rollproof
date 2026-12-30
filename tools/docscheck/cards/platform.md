> Fictional persona. Synthetic feedback. No real person or company.

# platform: platform engineer

**System:** A shared platform pipeline serving several product teams whose services deploy from a versioned Helm chart in a private OCI registry.

**Where it runs:** On Linux GitLab CI runners using Docker, targeting shared Kubernetes clusters with per-team namespaces.

**Constraints:** Uses GitLab CI rather than GitHub, authenticates with scoped CI service logins for the private OCI registry, and cannot ask teams to copy charts into their repositories.

**What they know:** Experienced with GitLab CI pipelines, OCI Helm registries, multi-team Kubernetes standards, and automated release gates.

**What they have not done:** Has not wired rollout checks into a shared GitLab CI template yet and has not tested team-level overrides across different services.

**They give up when:** Instructions rely on GitHub-specific integrations without showing the underlying command-line usage, require building from source each time, or assume cluster-admin logins.

**What they care about:** Clear, CI-agnostic commands and inputs they can wrap in a GitLab CI template, reliable exit codes, and predictable behaviour across many teams.

**What they push back on:** Tight coupling to one CI vendor, fragile shell snippets that fail silently, and missing details on registry logins or version pinning.
