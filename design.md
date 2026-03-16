# Orion Architecture

Orion is a Kubernetes-style GPU scheduler simulator.

Goal:
Simulate ML job scheduling on GPU clusters to study utilization and fragmentation.

Core Components

Cluster
- nodes
- running jobs
- pending queue

Scheduler
- prefer to use Volcano
- order jobs
- filter nodes
- score nodes
- bind job to node

Simulation Engine
- discrete time ticks
- job submission
- job completion
- scheduling cycle

Resources
- CPU
- Memory
- GPU

V1 Features
- FIFO scheduling
- first-fit placement
- cluster metrics

Future Work
- GPU bin packing
- queue priorities
- preemption
- gang scheduling