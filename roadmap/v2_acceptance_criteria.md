V2 Acceptance Criteria (GPU Policy Hardening + Observability)

Verification status (2026-04-10):

- [ ] Not executed yet (planning document only)

1. Scheduler builds and deploys successfully with V2 policy wiring.
   - PASS condition: `go build ./cmd/scheduler` succeeds and `./scripts/deploy-scheduler.sh` rollout completes.
   - Evidence commands:
     - `go build ./cmd/scheduler`
     - `./scripts/deploy-scheduler.sh`
     - `kubectl -n kube-system rollout status deployment/orion-scheduler`
   - Result: [ ] PASS  [ ] FAIL

2. Unit test suite passes, including new policy and fragmentation tests.
   - PASS condition: all tests complete successfully.
   - Evidence command: `go test ./...`
   - Result: [ ] PASS  [ ] FAIL

3. Pack mode places probe workloads on lower-leftover nodes in controlled smoke tests.
   - PASS condition: pack validation script reports expected node placement.
   - Evidence command: `./scripts/validate-step28-score.sh` (with `scoringStrategy: pack`)
   - Result: [ ] PASS  [ ] FAIL

4. Spread mode places probe workloads on higher-leftover nodes in controlled smoke tests.
   - PASS condition: spread validation script reports expected node placement.
   - Evidence command: `./scripts/validate-step28-score.sh` (with `scoringStrategy: spread`)
   - Result: [ ] PASS  [ ] FAIL

5. Fragmentation calculations are deterministic and validated by unit tests.
   - PASS condition: repeated unit runs produce stable expected outputs.
   - Evidence command: `go test ./... -count=3`
   - Result: [ ] PASS  [ ] FAIL

6. Structured policy decision logs are present and actionable.
   - PASS condition: scheduler logs include policy initialization and decision events with key fields.
   - Evidence command: `kubectl -n kube-system logs deploy/orion-scheduler --tail=300 | rg "OrionGPUAware|policy|score|filter"`
   - Result: [ ] PASS  [ ] FAIL

7. Orion scheduler metrics are exposed in Prometheus-compatible form and increment under load.
   - PASS condition: `orion_gpuaware_*` metrics are scrapeable and non-zero after validation traffic.
   - Evidence commands:
     - run load and validation scripts (`validate-step27-filter.sh`, `validate-step28-score.sh`)
     - scrape scheduler metrics through the configured Prometheus path
   - Result: [ ] PASS  [ ] FAIL

8. A repo-managed Grafana dashboard is provisioned for Orion scheduler metrics.
   - PASS condition: dashboard JSON and provisioning assets are committed under `deploy/observability/` and can be imported or provisioned without manual panel recreation.
   - Evidence commands:
     - `find deploy/observability -type f | sort`
     - Grafana import or provisioning logs
   - Result: [ ] PASS  [ ] FAIL

9. Grafana panels populate with recent scheduler data after validation traffic.
   - PASS condition: dashboard panels render non-empty series for filter outcomes, score outcomes, and fragmentation signals.
   - Evidence steps:
     - deploy observability assets
     - run validation traffic
     - inspect dashboard panels
   - Result: [ ] PASS  [ ] FAIL

10. README includes V2 validation commands and the observability flow.
   - PASS condition: README documents metrics scraping, dashboard provisioning, and validation steps.
   - Evidence command: `rg -n "V2|metrics|Grafana|Prometheus|fragmentation" README.md`
   - Result: [ ] PASS  [ ] FAIL
