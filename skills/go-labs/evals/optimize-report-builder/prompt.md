---
tags: [skill-creator]
max_turns: 30
timeout_seconds: 900
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

BuildReport in report.go is our hottest function in the pprof (called on every dashboard refresh with 5k-50k rows). make it faster and use less memory without changing its output, and show me actual numbers before/after so i can put them in the PR.

Input files: go.mod, report.go, report_test.go
