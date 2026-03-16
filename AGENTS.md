# Orion Project Rules

This file provides guidance for AI coding agents (Codex, ChatGPT, etc.) working on the Orion repository.

---

# Project Overview

Orion is a Kubernetes-based GPU scheduling experimentation platform.

The system runs on top of a lightweight Kubernetes cluster ("mini-kube") and extends the Kubernetes scheduler framework through scheduler plugins.

The focus of the project is **GPU scheduling policy experimentation**, not cluster infrastructure.

---

# Language

Go only.

Follow standard Go conventions and idiomatic patterns.

---

# Architecture Constraints

Agents must follow these constraints:

- Orion builds on top of Kubernetes
- use the Kubernetes scheduler framework
- do NOT implement a standalone scheduler
- do NOT reimplement cluster state management
- rely on Kubernetes API objects (Pods, Nodes)

Avoid creating simulated cluster models unless needed for unit testing.

---

# Scheduler Framework Integration

Orion integrates with the Kubernetes scheduler framework.

Relevant plugin phases include:

- QueueSort
- Filter
- Score
- Reserve
- Bind

Most experimentation should occur in:

- Filter plugins
- Score plugins

---

# Design Priorities

1. Clean integration with Kubernetes scheduler framework
2. Pluggable scheduling policies
3. Experiment-friendly architecture
4. Observability and metrics
5. Maintainable and testable code

---

# Repository Modules

cmd/                 scheduler binaries
internal/scheduler/  Kubernetes scheduler plugins
internal/policies/   scheduling algorithms
internal/workloads/  workload generation tools
internal/metrics/    experiment metrics
deploy/              Kubernetes manifests

---

# Coding Guidelines

Agents should:

- prefer simple, readable Go code
- avoid unnecessary abstraction
- keep scheduling policies modular
- make policies easy to test
- write unit tests for scheduling logic

---

# Non-Goals

Agents should NOT attempt to implement:

- a Kubernetes control plane
- container runtime
- cluster networking
- a full distributed scheduler

These responsibilities are handled by Kubernetes itself.

Orion focuses only on scheduling logic.

---

# Long-Term Direction

Future versions of Orion may explore:

- GPU bin packing algorithms
- batch scheduling strategies
- fairness policies
- AI agents interacting with the cluster
- ML workload simulation

Agents should maintain flexibility in the architecture to support these future directions.


# Implementation Details

- For each version, create a md files that layout all the steps, i.e. v1_roadmap_steps.md. And store the files in roadmap folder. 
- add concise comments for functions with complex business logic. 
- If possible, when completing a few steps, shows how to build and run the code. Add files for deployment if necessary.