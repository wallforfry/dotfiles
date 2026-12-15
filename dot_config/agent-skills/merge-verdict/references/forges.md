# Forges

Read this before the first CLI call of phase 1.

## Detection

```sh
git remote get-url origin
```

- contains `github.com` → `gh`; used both at work and personally
- contains `bitbucket.org` → `bkt`, Bitbucket **Cloud** shapes; work only
- a Bitbucket Data Center host → `bkt` too, but different JSON shapes and some flags; confirm every
  path against the actual payload rather than assuming Cloud

**A repository's own forge skill or wrapper wins over this file.** A validated wrapper encodes house PR
conventions - required reviewers, ticket prefixes, merge policy - that these raw commands do not know
about. Look for one before falling back here.

## Command parity

| Step | GitHub (`gh`) | Bitbucket (`bkt`) |
| --- | --- | --- |
| Metadata | `gh pr view <n> --json headRefOid,baseRefName,mergeStateStatus,title,body` | `bkt pr view <n> --json` |
| Head SHA | `.headRefOid` | Cloud `.pull_request.source.commit.hash`, DC `.fromRef.latestCommit` |
| Fetch the head | `gh pr checkout <n>` | `bkt pr checkout <n>` |
| CI state | `gh pr checks <n>` | `bkt pr checks <n>` |
| Wait for CI | `gh pr checks <n> --watch --fail-fast` | `bkt pr checks <n> --wait --fail-fast` |
| Diff | `gh pr diff <n>` | `bkt pr diff <n>` |
| Existing comments | `gh pr view <n> --json comments` | `bkt pr comments <n> --json` |
| Publish | `gh pr comment <n> --body-file verdict.md` | `bkt pr comment <n> --text "$(cat verdict.md)"` |
| Update | `gh api -X PATCH /repos/{owner}/{repo}/issues/comments/<id> -F body=@verdict.md` | `bkt api -X PUT /2.0/repositories/{ws}/{repo}/pullrequests/<n>/comments/<id> --input -` |
| Enforceable verdict | `gh pr review <n> --request-changes --body-file verdict.md` - refused on your own PR | no reliable equivalent |

Re-check `--help` when a command is rejected rather than guessing a flag; `bkt pr comments --state` is
Cloud-only, and the two Bitbucket flavours diverge on more than one option.

## Waiting for the checks

A verdict needs finished checks, and pending ones are not a reason to hand CI watching to the user.
Hosts block a foreground `sleep`, so a `sleep N; gh pr checks` loop dies on its first iteration. Wait
in this order:

1. **The host's own PR or CI monitor** when it offers one, such as a pull-request status tool or
   Claude Code's `Monitor`. Some hosts forbid polling the forge yourself once their monitor tracks
   the PR; their rule wins over the two fallbacks below.

2. **The forge's own wait**, launched as a background command so the host notifies you on exit: it
   outlives a foreground timeout, and its exit code is the result.

   ```sh
   gh pr checks 1042 --watch --fail-fast    # non-zero exit when a check fails
   bkt pr checks 1042 --wait --fail-fast    # 0 passed, 1 failed, 8 still pending at --timeout
   ```

3. **A background `until` loop** when the installed CLI lacks that flag. `gh pr checks` exits `8` while
   checks are pending; the `sleep` is harmless here because the whole loop runs in the background:

   ```sh
   until gh pr checks 1042 >/dev/null; [ $? -ne 8 ]; do sleep 30; done; gh pr checks 1042
   ```

Never put `sleep` in a foreground command, and never ask the user to watch the CI for you. Re-anchor if
the head SHA changed while you waited: the checks you watched belong to the old commit.

## Checking out the exact head

Neither `gh pr checkout` nor `bkt pr checkout` guarantees the recorded SHA: both land on a local branch
tracking a ref that may have moved between the metadata read and the checkout. Detach on the SHA and
prove it:

```sh
gh pr checkout 1042           # or: bkt pr checkout 1042 - brings the objects local
git checkout a1b2c3d4e5f6     # the SHA recorded in phase 1
test "$(git rev-parse HEAD)" = "$(git rev-parse a1b2c3d4e5f6)" || echo "head moved: re-anchor"
```

If the SHA is gone from the local objects, the head was force-pushed while you were reading it. Stop and
re-anchor: everything measured so far belongs to a commit nobody will merge.

## Finding the real base

The base the forge reports is the merge target, not the review base, and it errs in both directions.
A PR that targets its parent branch hides what the parent still owes; a PR that targets the
integration branch while sitting on an unmerged parent swells with the parent's work. Recompute the
base from the parent's head and put retargeting in the lift criterion. Ask git what the PR actually
carries before reading a line of diff:

```sh
git log --oneline <dest>..<head>          # every commit the merge would bring in
git diff --stat <parent-head>..<head>     # the PR's own work, when a parent PR is named
```

When the PR description names a parent PR, resolve that parent's head through the forge and diff against
it. When the two counts disagree - the forge's diff much larger than the commit range belonging to this
author's feature - the branch is stacked and the reported diff includes the parent's work. Say so, and
require the rebase or the change of target once the parent merges.

## Pass the body through a file, never inline

A verdict contains apostrophes, backticks and accented text. Inline in a shell argument, they break
quoting or silently truncate the comment. Write `verdict.md`, then pass it:

- `gh`: `--body-file verdict.md` natively; for the API, `-F body=@verdict.md` (`-F` reads `@<path>`, `-f`
  does not).
- `bkt`: no `--body-file`. Use `--text "$(cat verdict.md)"`, or build the JSON with `jq` so the text never
  reaches the shell as syntax:

```sh
jq -n --rawfile b verdict.md '{content: {raw: $b}}' |
  bkt api -X PUT /2.0/repositories/{ws}/{repo}/pullrequests/1042/comments/1001 --input -
```

Data Center takes `{"text": …, "version": <n>}` instead and rejects the update without the comment's
current `version` - read it from `bkt pr comments <n> --json` first.

## Finding a previous verdict

The marker is the lookup key. Search the comment bodies for `<!-- merge-verdict:` before publishing:

```sh
gh pr view 1042 --json comments \
  --jq '.comments[] | select(.body | startswith("<!-- merge-verdict:")) | {id, body: .body[0:60]}'

bkt pr comments 1042 --json --jq '.[] | select(.content.raw // .text | startswith("<!-- merge-verdict:"))'
```

Same `<pr>:<sha>` → update that comment. Different SHA → publish a new verdict and leave the old one in
place; it is the record of what was judged on the superseded head.

## The two forges are not equivalent on enforcement

On GitHub, *changes required* is a repository state: `gh pr review --request-changes` blocks the merge
button until it is dismissed, so the comment text documents a block that already exists.

Bitbucket has no equivalent an agent can set reliably - `bkt pr approve` exists, its negation does not;
declining a PR is a different act with a different meaning. There the comment **is** the verdict, which
is why the closing sentence ("do not approve or merge this head") carries the whole enforcement and must
never be softened or dropped. This is the default case on every Bitbucket repository.

GitHub falls back to that same situation whenever the authenticated account authored the PR: it rejects
the call with `Can not request changes on your own pull request`, and no flag works around it. Compare
the author against the token yourself, in phase 1:

```sh
test "$(gh pr view 1042 --json author --jq .author.login)" = "$(gh api user --jq .login)" &&
  echo "own PR: no native blocking state"
```

When it is your own PR, publish the comment alone and state inside the verdict that nothing mechanical
holds the merge button. A blocking verdict whose reader believes the forge is enforcing it, while the
forge is not, is worse than no verdict: it buys a false sense of a gate.
