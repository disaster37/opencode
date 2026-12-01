---
description: Full cycle — plan, code+simplify, review+audit
agent: orchestrator
---

Do not write any code. Do not edit any files. Your only job is to call subagents with the Task tool, one at a time, in this exact order. Wait for each to finish before starting the next.

1. Task tool: subagent_type="architect". Tell it: produce a complete implementation plan saved to .opencode/plans/. Include file paths, data structures, function signatures, edge cases, error handling, validation. Plan must be self-contained. After it finishes, read the plan file.

1b. VALIDATE: Read the plan file and present a short summary. Use the question tool to ask: "Proceed with this plan?" with options "Yes, proceed" and "No, revise". Loop back to step 1 if rejected.

2. Task tool: subagent_type="coder". Tell it: implement every item from this plan file exactly as specified. Follow project conventions, linters, tests. Verify compilation and tests pass. Then run its post-implementation simplification pass over its own changes and re-verify.

3. Task tool: subagent_type="code-reviewer". Tell it: review all current changes for bugs, edge cases, plan deviations, project compliance, and run the OWASP/CWE security audit checklist. Fix CRITICAL and WARNING findings.

After all steps, summarize results.

Task: $ARGUMENTS
