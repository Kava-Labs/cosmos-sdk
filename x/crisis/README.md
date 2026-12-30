---
sidebar_position: 1
---

# `x/crisis`

## Invariant checks

The application registers invariants with the crisis keeper. It can run the
checks during genesis, at the end of selected blocks and when preparing a
zero-height export. The `--inv-check-period` setting controls periodic checks
on each node. A period of zero disables periodic checks.

A broken invariant in `AssertInvariants` causes the checking process to panic.
Monitor node logs for the invariant route and details. Preserve the evidence
and coordinate any emergency action with validators. A single node stopping
does not guarantee that the network halts.

## Public verification retired in the Kava fork

Activate this change in a coordinated upgrade. The transaction router no
longer exposes `MsgVerifyInvariant`. New verification requests fail basic
validation before the ante handler, including requests inside a batch or
Authz execution. Historical transactions and their responses remain
decodable. The module no longer emits new `invariant` transaction events.

Existing Authz grants for this message can still be revoked. A new generic
grant naming the message can pass CheckTx because it only contains a type
URL. Delivery rejects it after the normal transaction fee and sequence
processing. Check pending governance proposals for retired messages before
the upgrade.

The `tx crisis invariant-broken` command and the Go package
`github.com/cosmos/cosmos-sdk/x/crisis/client/cli` have been removed.
Downstream clients should remove calls to `NewTxCmd` and
`NewMsgVerifyInvariantTxCmd`.

## State and governance

`MsgUpdateParams` remains available to the configured authority. The module
retains the `ConstantFee` coin at key `0x01` for state and genesis compatibility.
Retiring public verification leaves no transaction that charges this extra
fee. The store format and module consensus version are unchanged.
