# Failure Classes

Ten questions to put to the diff in phase 3. Each is a question, not a checklist item to tick: the
answer is a sentence about *this* diff. Record one of three outcomes per class.

- **not applicable** - the diff does not touch that concern; say why in one clause.
- **holds because `<evidence>`** - name the constraint, the transaction, the schema, the test.
- **broken by `<mechanism>`** - an ordered sequence of steps that ends with a violated invariant.

Only the third outcome can become a blocking finding from this sweep, and only when the mechanism
is written out. The contract ledger prevails over these classifications: a non-excluded promised
requirement lacking implementation or evidence blocks even when no failure class applies.
"This looks racy" is not a mechanism; "request A snapshots at T1, request B writes at T2, A commits at
T3 and B's row is absent from the successor" is.

The same questions apply to a design document or an ADR: the mechanism under review is what the
document authorises someone to build. A document that leaves a class open produces the defect during
implementation instead of preventing it during review.

## Who runs the sweep

When the head under review was written in this session, delegate the sweep to a fresh read-only
context scoped to the diff: the context that produced the diff shares the blind spot that produced
the defect, and records `holds` for the class it has just broken. When no fresh context is
available - a host that spawns no subagent, or a session whose rules forbid it - run the sweep here
and write its provenance into the barrier paragraph as a declared limit of the evidence. Skipping the
sweep is not the alternative, and neither is claiming an independence you did not have. The sweep
can add findings; it can neither replace a ledger row nor turn `absent` behaviour-level evidence into
`holds`. A semctx `BLOCK` or `WARN` is one more question for this sweep, and blocks only once a
mechanism is named.

## 1. Atomicity and ordering

**Ask:** is the read that grounds the decision inside the same transaction as the write it authorises?

**Broken when:** a snapshot, a count, or a set of validation checks runs before the transaction opens.
Anything committed in that window is invisible to the decision but visible to everyone afterwards -
the write is authorised by a state that no longer exists.

**Lift:** the read moves inside the transaction, at an isolation level that actually prevents the
interleaving, or the invariant is enforced by a constraint the concurrent write cannot satisfy.

## 2. Retry idempotence

**Ask:** after a conflict, does the retry re-read the winning state, or does it replay the decision it
computed before the conflict?

**Broken when:** the retry loop wraps only the write. The second attempt re-applies a stale decision
and produces a duplicate - a second successor, a second invoice, a second charge - with no error
anywhere.

**Lift:** the retry re-enters the whole read-decide-write unit, or the write is keyed so the duplicate
is rejected by the database.

## 3. Invariant without a constraint

**Ask:** which index or database constraint makes this invariant unfalsifiable?

**Broken when:** the answer is "the service checks it". Application-level uniqueness or ordering does
not exist under concurrency: two processes both read "absent" and both insert. A unique index, an
exclusion constraint or a serialisable transaction is the only thing that survives.

**Lift:** the constraint exists in a migration, and a test proves the second writer receives the
violation rather than succeeding.

## 4. Authorization as a side effect

**Ask:** is the access check named in a dedicated call, or obtained incidentally through a function
called for another reason?

**Broken when:** authorization happens because some loader happens to filter by the caller's scope. A
refactor that swaps that loader for a cheaper query removes the check, every test stays green, and
nothing in the diff looks like a security change.

**Lift:** an explicit authorization call whose removal fails a test written against it.

## 5. Tenant scope

**Ask:** can a client-supplied identifier override the scope established by authentication?

**Broken when:** a tenant, organisation or account id arrives in the request body or path and is used
without being reconciled against the authenticated scope. The endpoint then reads or writes across
tenants for any caller who edits an id.

**Lift:** the authenticated scope is the only source of the identifier, or the supplied value is
verified against it and the mismatch is rejected - with a test for the mismatch.

## 6. Error contract

**Ask:** are the returned status codes documented, and do the documented ones match the real behaviour?

**Broken when:** the code returns 409 where the documentation promises 412, or a new precondition
failure is added and nothing says so. Clients build retry logic on these codes; an undocumented change
is a silent behavioural break in every consumer.

**Lift:** documentation and implementation agree, and the mapping is asserted somewhere that runs in
CI. This class alone is usually a reservation, not a block - unless a consumer's retry path depends on
the code that changed.

## 7. Deferred functionality

**Ask:** does the linked contract promise the absent regulatory or business control, and is any
claimed exclusion backed by an explicit authoritative scope decision?

**Broken when:** a promised control is missing, even when the PR documents a deferral and lift
condition. The promised refusal or protection is unavailable on the reviewed head; merely declaring
the gap does not deliver it.

**Lift:** implement the promised outcome and reproduce its required evidence, or obtain an explicit
authoritative exclusion. In the latter case, retain the ledger row as `excluded` with the decision
link; only that row is exempt from implementation and evidence. A stated deferral alone remains
blocking. Other defects in the changed behaviour remain subject to review.

## 8. Parsing versus assertion

**Ask:** is the external value validated by a schema, or degraded by a ternary that turns anything
unexpected into a plausible default?

**Broken when:** `input.mode === "strict" ? "strict" : "lenient"` - a typo, a renamed enum member or a
null silently selects the permissive branch. The system keeps running and produces wrong results,
which is strictly worse than rejecting the input.

**Lift:** the value is parsed into the type it claims to be - a Zod schema, not an assertion - and the
unparseable case is an error naming what was received.

## 9. Upstream control as a trust boundary

**Ask:** does this diff keep validation or confinement at the trust boundary distinct from every
upstream allowlist, index, internal view or owned schema?

**Broken when:** an upstream control is treated as proof that its output is trustworthy, so the boundary
guard does not run. The upstream mechanism controls selection or representation, not the validity or
confinement of every value it emits, and its drift crosses the boundary unchecked.

**Lift:** the boundary guard still validates or confines the value when it is consumed, independently of
the upstream control, and each mechanism remains explicit.

## 10. Claim stronger than mechanism

**Ask:** does every guarantee claimed by this diff match what its mechanism actually establishes?

**Broken when:** the wording promotes a weaker property into a stronger outcome - intent into effect,
integrity into legal proof, or proposal into authority. A reader then builds or relies on an assurance
that no mechanism delivers.

**Lift:** the claim uses the weaker term the mechanism supports when no external obligation requires
more; otherwise the missing mechanism, evidence or authority makes the stronger guarantee true.

## Reporting

Classes 1, 2, 3, 4, 5, 7 and 9 name mechanisms that lose data, corrupt state or cross a security
boundary: when broken, they block. Classes 6, 8 and 10 are usually reservations - promote class 6 when
a concrete consumer's retry path depends on the changed code, class 8 when the degraded value reaches
a person or a legal act, and class 10 when the claim is legal, evidentiary or contractual.

The contract ledger takes precedence over the classifications above; neither a reservation nor a
not-applicable class can downgrade a missing non-excluded promise or its evidence.

Other findings outside these ten classes are legitimate but non-blocking by default: report at most three of
them, one line each, labelled non-blocking, or drop them. The cap is what stops the sweep from turning
into a second review that competes with the verdict - rank them by whether they would change a
reviewer's decision and keep the top three. If the verdict runs past about thirty lines, that is the
symptom that preferences have crept into the blocking section.
