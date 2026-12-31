# FEATURES - Feature Documentation Index

> **Purpose:** Gives anyone starting work on a feature (human or AI agent) the full answer to *"How does this feature work today, and what must I watch out for?"* in one short file-without digging through hundreds of lines across NOTES, TODO.DONE, and ASKED.  
> **When to Enable:** Optional. Create this folder once the project reaches **4+ features** or when a single feature's context starts scattering across 3+ documents. Skip it for small, single-purpose projects.

> **Rules:**  
> 1. **What Counts as a Feature:** A user-named, self-contained capability (e.g., notification pipeline, webhook integration; in data/ML projects, pipeline stages like ingestion/training/eval). Individual functions, classes, or modules are not features-list them under "Related Files".  
> 2. **One Feature = One File:** Copy [`_TEMPLATE.md`](./_TEMPLATE.md) to `docs/features/<feature-name>.md` (max 3 words, ASCII kebab-case, e.g., `image-pipeline`, `scheduled-jobs`).  
> 3. **Current State, Not History:** Describe how the feature behaves **today**. History stays in [`../TODO.DONE.md`](../TODO.DONE.md), decisions in [`../ASKED/`](../ASKED/), and open tasks in [`../TODO.md`](../TODO.md). Link to them-do not duplicate.  
> 4. **Private Details in a Sidecar File:** Feature-specific private notes (people, account IDs, internal IPs/MACs, local paths) go into `docs/features/<feature-name>.local.md` only when genuinely needed. `.gitignore` and `.githooks/pre-commit` keep it out of Git. Never store actual secrets there; never copy its contents into tracked files, commits, PRs, or CHANGELOG.  
> 5. **Update in the Same Commit:** Any commit changing a feature's behavior, settings, limits, or test command must update its feature doc in the **same commit** (and update the index table below when adding, renaming, or removing a feature). Delete the file of a removed feature and record why in `TODO.DONE.md`.  
> 6. **Agent Read Order:** Read this index, then open **only** the single feature file being worked on. Run its "Verification command" before trusting it, follow its "Invariants (DO NOT)", and if Private = `Yes`, read `<feature-name>.local.md` by full path.  
> 7. **Index Row:** One row per feature. Status: `Active`, `Experimental`, or `Paused`. Private: `Yes` or `No`.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## Index

<!-- Add one row per feature. Link the feature file in the first column; write a single plain-language sentence in What It Does. -->

| Feature | What It Does (one sentence) | Status | Private |
| :--- | :--- | :--- | :--- |
| [Command line](./command-line.md) | One binary with Turkish help, aliases, exit codes, `open`, `paths` and `version`. | Active | No |
| [Double-click launch](./double-click-launch.md) | Starts by double click, asks for missing credentials, and keeps protection open in a window. | Active | No |
| [Keep-alive](./keep-alive.md) | Checks connectivity in a loop and logs in again when the portal asks. | Active | No |
| [Single instance](./single-instance.md) | Lets only one `run` work at a time and replaces it cleanly with `--replace`. | Active | No |
| [Settings](./settings.md) | Saves and shows credentials and configuration safely. | Active | No |
| [Status contract](./status-contract.md) | Gives NerveDispatch and wifiSentinel a stable JSON status, paths and actions. | Active | No |
| [Diagnostics](./diagnostics.md) | Live `check` (`doctor`), safe logs, `logs inspect`, and anonymized support bundles. | Active | No |
| [Logging](./logging.md) | Full structured log schema, phase/error/reason map, and safe sharing guide. | Active | No |
| [Quota and logout](./quota-logout.md) | Shows portal quota and ends the internet session via End Session. | Active | No |
| [Usage history](./usage-history.md) | Shows today's and yesterday's outages, logins and quota use, and forecasts when the quota runs out. | Active | No |
| [Update check and automatic update](./update-check.md) | Signed releases install themselves after 72 hours, with a way back; `update --apply` installs at once. | Active | No |
| [Release verification](./release-verification.md) | Lets a user check that a download was built by this repository and signed by the maintainer. | Active | No |
