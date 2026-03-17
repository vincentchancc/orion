V1 Acceptance Criteria (Custom Scheduler Plugin)

Verification date: 2026-03-17

1. Custom scheduler binary builds successfully.
   - Command: `go build ./cmd/scheduler`
   - Status: PASS

2. Unit tests for GPU-aware filter and scoring logic pass.
   - Command: `go test ./...`
   - Status: PASS

3. GPU simulation baseline is present on all cluster nodes.
   - Command: `./scripts/verify-node-gpu.sh`
   - Expected: all nodes show `nvidia.com/gpu` capacity=2 allocatable=2
   - Status: PASS

4. Filter behavior rejects GPU pods on non-GPU-capable node targets.
   - Command: `./scripts/validate-step27-filter.sh`
   - Expected: test pod remains Pending and events include `Insufficient nvidia.com/gpu`
   - Status: PASS

5. Score behavior follows configured strategy.
   - Command: `./scripts/validate-step28-score.sh`
   - Expected (pack): probe pod schedules to node with less leftover GPU
   - Expected (spread): probe pod schedules to node with more leftover GPU
   - Status: PASS

6. Basic observability is wired into plugin code.
   - Structured logs added in plugin initialization plus filter/score decision paths.
   - Metrics counters added for filter, score, and normalize calls.
   - Unit coverage: `internal/metrics/gpuaware_test.go`
   - Status: PASS

7. Run/deploy/test commands are documented in README.
   - File: `README.md`
   - Status: PASS
