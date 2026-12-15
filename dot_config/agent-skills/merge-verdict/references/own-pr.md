# Closing out your own PR

Read in phase 7, only when you authored the PR or were asked to drive it and it is not merged yet.
It never applies to another author's PR. The trial status of this phase is recorded under Declared
gaps in `references/cases.md`.

## Procedure

When you authored the PR or were asked to drive it and it is not merged yet, the verdict is your
work list, not a question for the user. Fix every non-blocking finding in the same PR, including one
in code the diff did not write - that one in a commit of its own, so it reverts apart from the
feature - then rerun this skill on the new head unless the user waived the re-review. Open a ticket
through `business-issue` only for a product decision or a separate concern, and name which in the
report. Never merge while a non-blocking finding has neither a fixing commit nor a ticket. Once the
PR is merged, list the leftover findings and let the user choose between a follow-up PR and
tickets: past sessions asked for both. An explicit instruction from the user on a finding wins over
this phase, and it never applies to another author's PR.

## Gotchas

- **Non-blocking findings on your own PR handed back to the user** - asking which to fix, ticketing
  them by default, or merging over them leaves the user to dictate the disposition, which happened
  in 9 of 216 past sessions that ran this skill. Apply this phase: fix them in the PR before the
  merge.
