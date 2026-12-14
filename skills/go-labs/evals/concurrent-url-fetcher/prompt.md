---
tags: [skill-creator]
max_turns: 30
timeout_seconds: 900
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

i need a go func that downloads a list of urls (~200 of them, from a config) concurrently but never more than 5 at a time cause the upstream rate limits us. if any download fails just stop everything and give me that error, and each request shouldn't hang more than 10s. return the bodies in the same order as the input urls. put it in fetch.go (package fetch) with a test that doesn't hit the real internet. our go.mod says go 1.24
