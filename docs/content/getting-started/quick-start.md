---
title: "Quick start"
description: "Run your first hr command."
weight: 30
---

Once `hr` is on your `PATH`:

```bash
hr --help       # see the command tree
hr version      # build info
```

This is a fresh scaffold, so the command tree is just `version` for now. Add
your first real command in `cli/`, build on the `hackerrank` library package,
and document it here.

A good first command usually fetches one thing and prints it as JSON, so the
output pipes straight into `jq` and the rest of your tools.
