# Tuchanka Chaos Lab

A Kubernetes chaos engineering dashboard built on GKE — deliberately break a live cluster and watch it heal itself in real time.

Pods die. ReplicaSets replace them. The HorizontalPodAutoscaler scales under load. PodDisruptionBudgets throttle node drains. An AI layer reads the Kubernetes event stream and explains each control plane decision as a Mass Effect Codex entry, rendered in a four-species themed dashboard (Krogan, Turian, Salarian, Asari).

![Tuchanka Proving Grounds](screenshot.png)

Built as an experiment in AI-assisted infrastructure — architecture and decisions directed via Claude Sonnet 4.6, implementation by Google Antigravity using Gemini 3.5 Flash. The goal was to see how far a 2026 agentic coding tool could take a non-trivial GCP project with a non-expert operator at the wheel.

**Stack:** Go · React · GKE Autopilot · Cloud Run · Cloud Build · Artifact Registry · Secret Manager · Workload Identity · Gemini API
