---
name: deploy
description: >-
  Commit local changes, push main, create the next semver patch tag, and push
  the tag to trigger the GitHub release build. Use when the user asks to
  /deploy, deploy, ship a release, or trigger the build process.
disable-model-invocation: true
---

# Deploy

Goal: trigger the build process.

When the user runs `/deploy`, do these steps in order:

1. check all changes in the local folder
2. commit with the appropriate message
3. push on main
4. create a new tag
5. push the tag

Pushing a `v*` tag starts `.github/workflows/release.yml` (GitHub release, GHCR images, tablet binaries). A push to `main` also starts CI.

## Safety

- Never update git config.
- Never skip hooks (`--no-verify`, `--no-gpg-sign`).
- Never force-push, amend, or rewrite history.
- Never commit secrets (`.env`, credentials, tokens). `.gitignore` already excludes `.env`, `data/`, `dist/`, and local binaries.
- Stop and report if any step fails. Do not continue to tag or push after a failed commit or failed push.

## Workflow

Copy this checklist and track progress:

```
Deploy Progress:
- [ ] 1. Check all changes in the local folder
- [ ] 2. Commit with the appropriate message
- [ ] 3. Push on main
- [ ] 4. Create a new tag
- [ ] 5. Push the tag
```

### 1. Check all changes in the local folder

Run these in parallel:

```bash
git status
git diff
git diff --cached
git log -10 --oneline
git branch --show-current
git tag -l "v*" --sort=-v:refname
```

Then:

- Confirm the current branch is `main`. If it is not, stop and tell the user.
- Review every modified, staged, and untracked file. Stage project files that belong in the release. Leave ignored files unstaged.
- If there are no local changes and `main` is already pushed, skip the commit and push steps and continue at tagging only when the user still wants a new release of the current `main` HEAD. If the user only asked to deploy local work and there is nothing new, stop and report that.
- If `main` is behind `origin/main`, stop and report. Do not rebase or merge unless the user asks.

### 2. Commit with the appropriate message

Draft a concise 1–2 sentence message that matches this repo’s style: one sentence, present tense, focused on why the change exists.

Examples from this repo:

- `Tighten homepage and article layout, add news refresh, and keep Home-hold from opening Yomi.`
- `Recover from server errors, restore homepage dots, and keep sleep from failing when the server is down.`

Stage the reviewed files, then commit. On Windows PowerShell:

```powershell
git add <files>
git commit -m "$(@'
Commit message here.

'@)"
```

If a hook rejects the commit, fix the issue and create a new commit. Do not amend.

After the commit, run `git status` and confirm the working tree is clean of the files that were meant to ship.

### 3. Push on main

```bash
git push origin main
```

Confirm `git status` shows `main` is up to date with `origin/main`.

### 4. Create a new tag

Use the latest `vMAJOR.MINOR.PATCH` tag and bump the patch:

- `v0.1.4` → `v0.1.5`

If no `v*` tag exists, start at `v0.1.0`.

Create an annotated tag on the commit that was just pushed:

```bash
git tag -a v0.1.5 -m "v0.1.5"
```

Do not reuse or move an existing tag.

### 5. Push the tag

```bash
git push origin v0.1.5
```

That tag push triggers the release build.

## Report

When finished, tell the user:

- commit hash and message (or that there was nothing to commit)
- that `main` was pushed
- the new tag
- that the tag push should start the Release workflow on GitHub
