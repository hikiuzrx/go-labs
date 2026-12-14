---
tags: [skill-creator]
max_turns: 30
timeout_seconds: 900
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

can you review store.go and fix whatever's wrong? our catalog service built on it is flaky in prod: sometimes it crashes with "fatal error: concurrent map writes", FetchAll randomly returns empty products, memory and open file count keep growing over the day, and once we saw a product with tags from a different product. explain each problem you find and why it happens, then give me the fixed file.

Input files: go.mod, store.go
