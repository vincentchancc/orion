V2 Roadmap Steps (GPU Policy Hardening + Observability)

Execution status (2026-04-10):

- [ ] Steps 1-34 pending
- [ ] Planning artifacts refreshed to include metrics and a Grafana dashboard
- [ ] Implementation intentionally deferred

1. Confirm V2 scope: harden GPU scheduling policy in scheduler framework phases (`Filter/Score`) and add scheduler observability.
2. Freeze V2 non-goals: no standalone scheduler, no control-plane reimplementation, no full cluster monitoring platform redesign.
3. Capture V1 baseline behavior, tests, scripts, and current metrics as V2 starting point.
4. Define V2 success metrics: placement quality, fragmentation reduction, reproducibility, and dashboard usefulness.
5. Formalize primary optimization target: minimize post-placement leftover GPU.
6. Define secondary objective handling for spread mode.
7. Define internal policy evaluator interface in `internal/policies`.
8. Define policy input model sourced from Kubernetes `Pod` and `NodeInfo` only.
9. Define policy output model (raw score inputs, rationale fields, and metric labels).
10. Refactor current scoring logic into policy evaluator wiring plan.
11. Specify explicit pack policy behavior and tie-breaking rules.
12. Specify explicit spread policy behavior and tie-breaking rules.
13. Define fragmentation helper calculations (node-level residuals and cluster aggregate).
14. Specify score normalization invariants and edge-case handling.
15. Define deterministic behavior for equal-score nodes.
16. Define compatibility behavior for non-GPU pods.
17. Define compatibility behavior for missing node info and defensive fallbacks.
18. Plan plugin config validation and defaulting checks for policy selection.
19. Plan unit tests for pack policy scoring scenarios.
20. Plan unit tests for spread policy scoring scenarios.
21. Plan unit tests for fragmentation helper computations.
22. Plan unit tests for normalization and tie cases.
23. Plan unit tests for config parsing, defaults, and invalid inputs.
24. Plan plugin integration tests for filter and score interplay with fake `NodeInfo`.
25. Define a V2 metrics surface for scheduler decisions, policy outcomes, leftover GPU, and fragmentation signals.
26. Decide how Orion scheduler metrics will be exposed and scraped in-cluster (scheduler metrics endpoint, `Service`, `ServiceMonitor`, or equivalent).
27. Add Prometheus scrape documentation and deploy assets for Orion scheduler metrics.
28. Design a first Grafana dashboard covering filter outcomes, score outcomes, strategy selection, leftover GPU, and fragmentation trends.
29. Add repo-managed Grafana dashboard JSON and provisioning assets under `deploy/observability/`.
30. Plan cluster smoke validation for pack behavior using scripted workload pressure.
31. Plan cluster smoke validation for spread behavior using scripted workload pressure.
32. Plan observability validation: generate workload traffic, verify non-zero metrics, and confirm dashboard panels populate.
33. Plan regression validation against V1 guarantees (`go test ./...` plus existing smoke scripts).
34. Plan documentation updates: README run/deploy/test/validation flow and roadmap status update.

Assumptions and defaults:

- V2 remains within Kubernetes scheduler framework plugin architecture.
- Keep external scheduler config shape stable around `scoringStrategy: pack|spread`.
- Initial dashboard scope is scheduler-specific; broader cluster dashboards remain future work.
- Prefer repo-committed dashboard JSON and provisioning assets over manual Grafana setup steps.
- Add no new mandatory user-facing config in V2 unless implementation proves necessary.
