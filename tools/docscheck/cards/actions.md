> Fictional persona. Synthetic feedback. No real person or company.

# actions: team developer

**System:** A backend HTTP service serving JSON, deployed with a Helm chart hosted in a remote OCI registry outside the application repository.

**Where it runs:** On Linux GitHub Actions runners using Docker, against an ephemeral Kubernetes test cluster created during the workflow.

**Constraints:** Runs non-interactively in CI with short-lived job logins for the OCI registry, no local chart folder, and no interactive prompts.

**What they know:** Familiar with GitHub Actions YAML, Docker builds, and pulling versioned Helm charts from an OCI registry.

**What they have not done:** Has not stored the Helm chart inside the service repository and has not run rollout checks in an automated CI job before.

**They give up when:** Instructions assume a chart path inside the repository, rely on interactive logins, or omit how CI observes pass and fail outcomes.

**What they care about:** Having a repeatable CI step that fetches an OCI chart cleanly, uses scoped registry credentials, and fails the job when a rollout drops traffic.

**What they push back on:** Examples that hardcode local chart paths, require copying charts into the repository, or assume persistent state across runs.
