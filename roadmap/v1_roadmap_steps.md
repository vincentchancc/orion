V1 Roadmap Steps (Custom Scheduler Plugin)

Execution status (2026-03-17):

- [x] Steps 1-33 completed
- [x] Step 25 verified on cluster (2026-03-16): all nodes report `nvidia.com/gpu` capacity=2, allocatable=2
- [x] Step 26 verified in repo (2026-03-16): sample GPU workloads use `schedulerName: orion-scheduler` in `examples/`
- [x] Step 27 verified on cluster (2026-03-16): pod forced to non-GPU node remained Pending with FailedScheduling (`Insufficient nvidia.com/gpu`)
- [x] Step 28 verified on cluster (2026-03-17): score probe scheduled to better-fit node for configured strategy (`pack` and `spread`)
- [x] Step 29 verified by unit tests in `internal/scheduler/gpuaware` (filter/score edge cases and normalization)
- [x] Step 30 implemented with structured logs + counters in `internal/metrics/gpuaware.go`
- [x] Step 31 verified with `go test ./...` and in-cluster smoke scripts (`validate-step27-filter.sh`, `validate-step28-score.sh`)
- [x] Step 32 acceptance criteria defined and marked PASS in `roadmap/v1_acceptance_criteria.md`
- [x] Step 33 run/deploy/test commands documented in `README.md`

1. Confirm V1 scope: run on mini-kube, add Kubernetes scheduler plugin, GPU-aware filtering, basic node scoring.
2. Freeze non-goals for V1: no standalone scheduler, no cluster-state reimplementation, no simulator-only path.
3. Decide mini-kube target for local dev (kind, k3s, or minikube) and standardize on one for reproducibility.
4. Create the repo layout from README (cmd/scheduler, internal/scheduler, internal/policies, internal/metrics, deploy).
5. Add Kubernetes scheduler framework dependencies in go.mod (version aligned with your cluster version).
6. Create cmd/scheduler/main.go as an out-of-tree scheduler binary entrypoint.
7. Build plugin registration wiring in main so custom plugins are added to the scheduler framework registry.
8. Define plugin package under internal/scheduler (for example gpuaware).
9. Implement plugin constructor (New) and Name() method.
10. Implement Filter phase: reject nodes that cannot satisfy pod GPU request.
11. Parse GPU request from Pod resource limits/requests (nvidia.com/gpu).
12. Read node allocatable/available GPU capacity using Kubernetes node info from framework handles.
13. Return clear framework.Status reasons for unschedulable decisions.
14. Implement Score phase: compute simple score favoring nodes with better GPU fit.
15. Keep scoring policy basic for V1 (for example first-fit-ish or least leftover GPU fragmentation heuristic).
16. Normalize/weight scores to Kubernetes expected score range.
17. Add plugin config args struct (if needed) for easy policy tuning.
18. Wire plugin enablement in KubeSchedulerConfiguration profile.
19. Add deploy manifests for scheduler config (ConfigMap) and scheduler workload (Deployment/Pod).
20. Configure scheduler RBAC (ServiceAccount, ClusterRole, ClusterRoleBinding).
21. Ensure custom scheduler uses unique schedulerName and does not break default scheduler.
22. Build scheduler binary (go build ./cmd/scheduler) and container image.
23. Load image into mini-kube cluster (or push/pull as needed).
24. Deploy scheduler manifests to cluster.
25. Prepare cluster nodes with simulated GPU extended resources for local testing.
26. Create sample GPU workloads with schedulerName set to Orion scheduler.
27. Validate filter behavior: pods fail scheduling on non-GPU-capable nodes.
28. Validate score behavior: pods prefer better-fit nodes according to scoring rule.
29. Add unit tests for filter/score logic with fake pods/nodes.
30. Add basic observability: structured logs and minimal scheduling metrics counters.
31. Run test suite and smoke tests in cluster.
32. Define V1 acceptance criteria and verify all pass.
33. Document run/deploy/test commands in README once implementation is complete.
