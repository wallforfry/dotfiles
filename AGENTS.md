# Dotfiles Agent Instructions

Single source of truth for every coding agent working in this repository.

> **Conflict rule:** if an agent-specific adapter disagrees with this document, `AGENTS.md` wins.

The user-scope instructions this repository deploys (`harness/`) also apply here, since they are
installed in `~/.claude`. This file only adds what is specific to the repository.

## Scope

- **Prefer small iterations.** Do only what was asked; avoid expanding to every similar item.
- **Keep changes minimal.** Reuse existing structures and ask when the intended scope is ambiguous.
- **Avoid broad refactors.** Do not migrate or reorganise unrelated configuration by default.

## Layout

chezmoi manages this repository: **a source path mirrors its destination under `$HOME`**. Deduce
where a new file goes from where it must land.

| Path | Contents |
| --- | --- |
| `dot_<name>` | deployed to `~/.<name>` |
| `dot_config/` | deployed to `~/.config/` |
| `dot_local/bin/` | commands deployed to `~/.local/bin`, usually symlinks to `~/bin/dotfiles` |
| `private_dot_ssh/` | deployed to `~/.ssh` with restricted permissions |
| `private_dot_gnupg/` | `gpg-agent.conf` only, deployed to `~/.gnupg` with restricted permissions |
| `harness/` | canonical agent instructions, agnostic of any single agent - not deployed as such |
| `dot_config/agent-skills/` | the skills, host-agnostic, one symlink per skill per host |
| `cmd/`, `internal/` | Go CLI source and tests, not deployed; built into `~/bin/dotfiles` |
| `docs/`, `README.md` | documentation, not deployed |

Attributes carry meaning and are not decoration: `private_` restricts permissions, `encrypted_`
stores the file `age`-encrypted, `symlink_` makes the destination a symlink whose target is the
file's rendered content, `executable_` sets the executable bit, `run_onchange_` re-runs a script
when its rendered content changes.

Everything not deployed is listed in `.chezmoiignore` - which is itself a template, so an entry can
be conditioned on `.profile` or on the OS.

## Agent Configuration

- Use `agent-instructions` for `harness/`, adapters, projections and placement decisions; use
  `skill-manager` for anything under `dot_config/agent-skills/`. Their references are the complete
  maintenance map and conventions.
- The canonical instruction sources are `harness/{AGENTS,SOUL,USER}.md`; adapters and projections
  carry host syntax only. Skills have one host-agnostic source and one symlink per host, never a
  symlink over an entire host skill directory, which also contains externally managed state.
- **Never add `exact_` to `dot_claude/`, `dot_codex/` or `private_dot_gnupg/`:** their destinations
  contain live state that chezmoi would delete.

## Architecture Decisions

- `docs/adr/` records decisions still in force. Never contradict one silently: follow it, or expose
  the conflict and the ADR to supersede.
- `docs/adr/README.md` decides when a record is needed; the `adr` skill owns the procedure. Routine
  tool, pinned-version and skill edits need none.

## Language

- Documentation and prose (`README.md`, `docs/`) are written in French: they record reasoning for a
  French-speaking author.
- `AGENTS.md`, `harness/AGENTS.md` and every `SKILL.md` are written in English. They are interfaces
  read by agents, kept portable across agents and hosts.
- `harness/SOUL.md` and `harness/USER.md` are French by exception: they describe a voice and a person
  rather than an interface.
- The exception covers prose only. Identifiers, commands, paths, and quoted commit bodies stay
  verbatim.

## Verification

Verify locally before delivering: CI repeats the same barrier, it does not replace it, and it only
reports once the change is pushed. **`go run ./cmd/dotfiles verify` is the
mechanical barrier**: Go tests, analysis and cross-builds, bootstrap shell syntax, template rendering
across three profile combinations, skill frontmatter and routing, telemetry, the ADR index,
sensitive names in contents and published names, and encryption of every `.age` fragment. It
reports counts and exits non-zero when a check fails.
Run it before every commit.

A green barrier is not correctness. Before committing or pushing a change whose deployed effect
matters, delegate the reading of `chezmoi diff` to the `dotfiles-reviewer` subagent: it judges what
the script cannot decide.

What it cannot decide, verify by hand:

- `chezmoi diff` - the deployed effect of the change. Read it in full; the script says nothing about
  whether the change is correct, only that it is well-formed.
- `chezmoi execute-template < <file>` - render a template in isolation when the diff is unclear.
- `bash -n <script>` - syntax of any shell script touched.
- Templates using `.profile` must be checked against both values, not just the current machine's.
- Say which OS you exercised. This repository targets macOS, Linux and Synology DSM; DSM notably
  mounts `/tmp` with `noexec`, which is why `scriptTempDir` is set in `.chezmoi.toml.tmpl`.

`dotfiles harness-audit --repository "$HOME/dotfiles"` is the measurement counterpart, run by hand and never in
CI: the always-loaded byte total, how far the chezmoi source clone lags `origin/main`, the real activation
count of every observable skill and subagent, the violation rate of the three observable rules before
and after their introduction, and a promise-to-control matrix with mutants and anti-mutants. It
exits non-zero when `dotfiles verify` violates an expectation or a measurement could not be made. The
`harness-audit` skill carries how to read its counts.

`.github/workflows/verify.yml` runs the barrier on Linux and then a real `chezmoi apply` on
`ubuntu-latest` and `macos-latest` for both profiles, on push to `main`, on pull requests and on
demand ([ADR-020](docs/adr/020-verification-en-ci.md)). It needs the `AGE_KEY` secret and never
covers DSM, which has no runner: a DSM-specific change stays a manual check.

**No command added there may write a target's rendered content.** `apply --verbose` and
`chezmoi diff` emit a unified diff of what they write, which on a public runner publishes the
cleartext of every `age` fragment. `dotfiles verify` refuses both in `.github/`; read the deployed effect
with `chezmoi status`, which prints paths only.

## Secrets

**This repository is public.** Every file in it, and every commit message, is world-readable
([ADR-016](docs/adr/016-depot-public-sensible-chiffre.md)).

- Nothing sensitive goes in, in clear or in prose: no hostname, IP address, login, employer, client
  or internal project name, in a template, a script, a log, a commit message, or documentation.
- **Nor the machine's third-party stack.** The list of installed tools - PaaS, CI, secret-manager
  CLIs - maps the infrastructure its owner works on. Name only the tools this repository depends on,
  because a deployed file requires them ([ADR-007](docs/adr/007-outillage-run-onchange.md)).
- What is sensitive and still needed at deploy time is encrypted with `age`: `~/.secrets`,
  `~/.ssh/config.d/nas.conf`, `~/.config/zsh/pro.zsh`, `~/.config/zsh/pro.zprofile`,
  `~/.config/git/pro.gitconfig`, `~/.claude/CONTEXT.md`, `~/.config/dotfiles/sensible.txt` - the
  list of names `dotfiles verify` forbids, which is itself the data to protect. Add or refresh one
  with `chezmoi --source <checkout> add --encrypt <path>`: encryption targets the public key in
  `age-recipients.txt` and needs no secret, so an agent can run it without reading the cleartext
  ([ADR-018](docs/adr/018-chiffrement-par-paire-de-cles.md)). Only decryption needs the private key,
  which the passphrase unlocks once per machine.
- Public files load those fragments without naming what is in them - a `[ -f … ] && source …`, a git
  `[include]`, an `@CONTEXT.md` guarded by the `pro` profile.
- Fragments specific to the `pro` profile are listed in `.chezmoiignore` under
  `{{ if ne .profile "pro" }}`, so other machines never decrypt nor deploy content they do not use.
- An encrypted file is still downloadable by anyone. The passphrase is the only barrier, and it is
  attackable offline: never weaken it, never write it down here.
