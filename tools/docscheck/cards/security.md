> Fictional persona. Synthetic feedback. No real person or company.

# security: security reviewer

**System:** Regulated Kubernetes services using signed container images and Helm charts fetched from a locked-down OCI registry.

**Where it runs:** On a hardened Linux laptop running rootless Podman rather than Docker, alongside locked-down CI runners with no privileged daemons.

**Constraints:** No Docker daemon or host root access, least-privilege short-lived logins only, and strict rules barring credentials or secrets from logs and saved evidence.

**What they know:** Understands container isolation, Kubernetes role-based access control, supply-chain checks, and audit-evidence rules.

**What they have not done:** Has not run the tool yet and has not reviewed what privileges it needs, what runs locally on the laptop, or what its output files retain.

**They give up when:** Steps silently require Docker or root privileges, demand broad cluster permissions without explanation, or leave credential handling unclear.

**What they care about:** Scoped least-privilege logins, whether rootless Podman works cleanly, what data stays on disk in logs and evidence, and what runs on the laptop.

**What they push back on:** Assumed root Docker access, unpinned downloads or instructions to pipe remote scripts into a shell, and undocumented data retention.
