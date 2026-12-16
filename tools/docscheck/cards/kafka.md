> Fictional persona. Synthetic feedback. No real person or company.

# kafka: team developer

**System:** A Kubernetes service that consumes and produces Avro messages on Kafka topics, deployed from a Helm chart in the team repository.

**Where it runs:** On Linux development laptops and Linux CI runners using Docker and a Kubernetes test cluster.

**Constraints:** Handles asynchronous Kafka messaging with no HTTP traffic endpoint, using authenticated Kafka client logins and no cluster-admin permissions.

**What they know:** Comfortable with Kafka consumers, Avro schemas, Docker, and Helm deployments for event-driven services.

**What they have not done:** Has not checked rolling upgrades for a Kafka service before and has not built custom traffic checks outside HTTP.

**They give up when:** Guidance assumes every service serves HTTP requests, offers no clear way to plug in Kafka traffic, or leaves undocumented what non-HTTP workloads require.

**What they care about:** Knowing whether a rolling upgrade or rollback drops or duplicates Kafka messages, and seeing explicit limits for non-HTTP protocols.

**What they push back on:** Advice that treats HTTP readiness checks as enough for event-driven consumers, or hidden assumptions about synchronous request traffic.
