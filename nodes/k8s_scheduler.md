# Kubernetes Scheduler Plugin Phases

This document summarizes the scheduler framework plugin extension points and their execution order.

1. `PreEnqueue`  
   Runs before a Pod is accepted into the active scheduling queue.

2. `QueueSort`  
   Orders Pods in the scheduling queue.

3. `PreFilter`  
   Performs Pod-level preparation and validation before per-node checks.

4. `Filter`  
   Runs per node to decide if the Pod can be scheduled on that node.

5. `PostFilter`  
   Runs when no node passed `Filter` (for example, preemption-related logic).

6. `PreScore`  
   Prepares state before scoring candidate nodes.

7. `Score`  
   Produces per-node ranking values.

8. `NormalizeScore` (`ScoreExtensions`)  
   Normalizes plugin scores into Kubernetes score range (`0..100`).

9. Node selection  
   Scheduler picks the best node from weighted final scores.

10. `Reserve`  
    Tentatively reserves resources on the selected node.

11. `Permit`  
    Optional approval/wait gate before binding.

12. `PreBind`  
    Final checks before binding the Pod.

13. `Bind`  
    Binds the Pod to the selected node.

14. `PostBind`  
    Runs after successful bind.

## Notes

- If a later phase fails after `Reserve`, `Unreserve` is called for rollback.
- Not all phases run for every Pod (`PostFilter` and `Permit` are conditional).

## Scheduling Cycle Example (ResourceClaims)

This is a practical scheduling cycle when a Pod uses Dynamic Resource Allocation (`resourceClaims`).

1. Before scheduling  
   Pod already references `resourceClaims` (or templates that became claims).

2. `PreFilter`  
   Scheduler loads claim state and validates claim references.

3. `Filter`  
   Checks each node against claim/device constraints (can this node satisfy the claims?).

4. `Reserve`  
   Tentatively reserves or assumes allocations for the chosen node.

5. `PreBind`  
   Finalizes or confirms claim allocation state before Pod bind.

6. `Bind`  
   Pod is bound only after claim requirements are satisfied.

## Score Strategy: Pack vs Spread

Orion's `OrionGPUAware` score plugin uses leftover GPU on each candidate node:

- Raw score input: `leftoverGPU = availableGPU - podRequestedGPU`
- Then `NormalizeScore` maps plugin scores to Kubernetes range `0..100`

### `pack`

- Goal: place Pods on nodes that leave less leftover GPU.
- Effect: tends to fill nodes more tightly (bin-packing behavior).
- Useful when you want to reduce fragmentation and keep other nodes free.

### `spread`

- Goal: place Pods on nodes that leave more leftover GPU.
- Effect: tends to distribute workload across nodes.
- Useful when you want headroom on each node and smoother load distribution.

### What to expect in tests

- Same Pod + same candidate nodes:
  - `pack` should rank tighter-fit nodes higher.
  - `spread` should rank roomier nodes higher.
