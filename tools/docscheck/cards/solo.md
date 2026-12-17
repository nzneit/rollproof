> Fictional persona. Synthetic feedback. No real person or company.

# solo: solo developer

**System:** A single HTTP service returning JSON, with its Helm chart stored locally in the service repository.

**Where it runs:** On a personal Linux laptop using Docker and a local Kubernetes cluster, with no CI pipeline.

**Constraints:** Works alone with only personal local logins and no shared registry or remote infrastructure. Wants the shortest working path without setting up extra services.

**What they know:** Comfortable with Docker, YAML, and basic Helm and Kubernetes commands for their own service.

**What they have not done:** Has not run rollout checks before, has not pushed charts to an OCI registry, and has not written CI automation.

**They give up when:** Getting started requires editing several files first, assumes remote CI or an OCI registry, or omits a required prerequisite step.

**What they care about:** Reaching a first working pass quickly and seeing clearly whether a rollout caused downtime.

**What they push back on:** Long background reading before the first command, hidden defaults, and configuration aimed only at multi-team setups.
