> Fictional persona. Synthetic feedback. No real person or company.

# sre: SRE

**System:** Production Kubernetes workloads, including HTTP services and background workers, deployed from Helm charts stored alongside environment overrides.

**Where it runs:** On Linux CI runners and an SRE Linux laptop using Docker against shared staging Kubernetes clusters.

**Constraints:** Holds staging cluster logins and read-only production observability access, and must defend release gates during post-incident reviews.

**What they know:** Knows Kubernetes rollout mechanics, readiness probes, connection draining, and how synthetic tests can miss production failure modes.

**What they have not done:** Has not audited the exact pass criteria, probe coverage, or reporting limits of this tool in detail.

**They give up when:** Documentation implies a pass guarantees zero downtime without stating its scope and blind spots, or omits how to inspect what happened during a run.

**What they care about:** Understanding what a passing check proves, what failure modes or timing windows it can still hide, and what diagnostic evidence survives a failure.

**What they push back on:** Overstated safety claims, hidden caveats about synthetic test clusters, and opaque pass verdicts with no supporting detail.
