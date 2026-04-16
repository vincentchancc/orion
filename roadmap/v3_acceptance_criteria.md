V3 Acceptance Criteria (Volcano Batch Scheduling Integration)

Verification status (2026-04-10):

- [ ] Not executed yet (planning document only)

1. Volcano installs successfully and its core components become healthy in the target cluster.
   - PASS condition: Volcano controller and scheduler pods are running and ready.
   - Evidence commands:
     - Volcano install command or script
     - `kubectl get pods -A | rg volcano`
   - Result: [ ] PASS  [ ] FAIL

2. Repo-managed Volcano deploy assets and example workloads are present.
   - PASS condition: install assets, queue manifests, and example workloads are committed to the repo.
   - Evidence command: `find deploy -type f | rg "volcano|queue|priority"`
   - Result: [ ] PASS  [ ] FAIL

3. Queue-based scheduling behavior is validated.
   - PASS condition: workloads only schedule when admitted through the intended Volcano queue configuration.
   - Evidence commands:
     - apply queue manifests
     - apply batch workload examples
     - inspect workload and queue status
   - Result: [ ] PASS  [ ] FAIL

4. Priority and preemption behavior is validated.
   - PASS condition: higher-priority workloads preempt or outrank lower-priority workloads as designed.
   - Evidence commands:
     - apply priority scenario workloads
     - inspect scheduling events
   - Result: [ ] PASS  [ ] FAIL

5. Gang scheduling behavior is validated.
   - PASS condition: gang workloads wait for the required group capacity before scheduling.
   - Evidence commands:
     - apply gang scheduling examples
     - inspect PodGroup or Volcano job status
   - Result: [ ] PASS  [ ] FAIL

6. GPU-oriented workloads run successfully through Volcano-managed examples.
   - PASS condition: representative GPU workloads can be submitted and observed through the Volcano path.
   - Evidence commands:
     - apply GPU workload examples targeting Volcano
     - inspect pod placement and events
   - Result: [ ] PASS  [ ] FAIL

7. Orion custom scheduler flow continues to build and test successfully alongside Volcano assets.
   - PASS condition: Orion scheduler still builds, deploys, and passes tests without regressions.
   - Evidence commands:
     - `go build ./cmd/scheduler`
     - `go test ./...`
   - Result: [ ] PASS  [ ] FAIL

8. Repo documentation explains how to install, run, compare, and clean up Volcano experiments.
   - PASS condition: README includes the end-to-end V3 flow and comparison guidance.
   - Evidence command: `rg -n "Volcano|queue|gang|preemption|comparison" README.md`
   - Result: [ ] PASS  [ ] FAIL

9. Comparison metrics or dashboards exist for Orion vs Volcano experiment runs.
   - PASS condition: repo includes a documented way to compare scheduler behavior across Orion and Volcano runs.
   - Evidence steps:
     - inspect metrics or dashboard assets
     - run at least one comparison scenario
   - Result: [ ] PASS  [ ] FAIL
