V3 Roadmap Steps (Volcano Batch Scheduling Integration)

Execution status (2026-04-10):

- [ ] Steps 1-30 pending
- [ ] Planning artifacts created for direct Volcano adoption
- [ ] Orion will use Volcano for batch scheduling features instead of rebuilding them

1. Confirm V3 scope: integrate Volcano for batch scheduling experiments in Orion.
2. Freeze V3 non-goals: no in-house reimplementation of queues, priorities, preemption, or gang scheduling.
3. Capture V2 baseline workloads, metrics, and dashboards as the comparison starting point.
4. Select a Volcano release compatible with the target Kubernetes and mini-kube version.
5. Decide the Volcano installation method (`helm`, manifests, or script) and document the chosen path.
6. Add repo-managed Volcano deployment assets or install helper scripts.
7. Install Volcano into the dev cluster and verify core components are healthy.
8. Define the scheduler names and queue objects Orion experiments will target.
9. Define namespace and RBAC conventions for Volcano experiments.
10. Add base Volcano queue manifests.
11. Add priority class manifests for batch workloads.
12. Add representative batch workload examples that target Volcano scheduling.
13. Add gang-scheduling example workloads using Volcano-native resources.
14. Add preemption scenario workloads that exercise priority behavior.
15. Add helper scripts to deploy and clean up Volcano experiment resources.
16. Validate queue admission and scheduling flow.
17. Validate priority ordering behavior.
18. Validate gang scheduling behavior.
19. Validate preemption behavior.
20. Validate GPU resource accounting for Volcano-managed workloads.
21. Keep the Orion custom scheduler path available for side-by-side experiments.
22. Define comparison methodology between Orion GPU-aware scheduling and Volcano scheduling.
23. Extend metrics capture to include Volcano experiment runs.
24. Extend Grafana dashboards or add a dedicated comparison dashboard for Volcano runs.
25. Add smoke and validation scripts for Volcano scenarios.
26. Add regression checks so Volcano integration does not break V1 and V2 Orion scheduler flow.
27. Document install, run, cleanup, and troubleshooting commands in README.
28. Define V3 acceptance criteria and record evidence.
29. Run end-to-end comparison smoke tests between Orion and Volcano.
30. Summarize tradeoffs and future extension points after initial Volcano integration.

Assumptions and defaults:

- Volcano is the source of truth for batch orchestration features in V3.
- Orion remains focused on GPU-aware policy experimentation and workload orchestration around Kubernetes.
- V3 may add manifests and scripts, but should avoid forked logic that duplicates Volcano scheduler behavior.
- Comparison workflows should preserve the ability to run Orion-only experiments.
