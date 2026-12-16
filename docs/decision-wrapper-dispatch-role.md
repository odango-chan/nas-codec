# Decision proposal — Security Protected Wrapper dispatch semantics

Date: 2026-12-16
Status: **proposal for Owner decision**; the public contract was not changed.

## Current behavior

`NasMessageMetadata.message_type_code` is a proto3 `uint32` scalar. In proto3 it
has no presence bit: an omitted field and an explicit `0` both read as zero.
`buildMessageType` currently interprets:

```go
Dispatchable := mm.MessageTypeCode != 0
```

The security-protected wrapper `SecurityProtected5gsNasMessage` declares no
message type, so it is loaded as a non-dispatchable message:

- no invented `message_type_code`;
- no message-type selector;
- excluded from the EPD dispatch groups;
- its fields can still be carried as typed values by `Encode`.

`Decode` targets plain dispatchable messages only. The engine does not perform
ciphering, integrity protection, MAC computation/verification, SQN handling or
NAS security-state management.

## Option A — define 0 as the Non-dispatchable Sentinel

Make the existing meaning explicit:

- `message_type_code = 0` (absent or explicit zero) means "no EPD/message-type
  dispatch selector; this is a non-dispatchable outer message";
- `message_type_code != 0` means a dispatchable message with that type code.

### Impact

- **ProtoBuf presence:** no contract change; proto3 scalar presence is absent,
  so zero and omission remain identical. A dedicated `optional uint32` could
  not distinguish a legitimate type 0 from omission without changing the
  field's presence semantics.
- **Zero ambiguity:** conflates "no selector" with "a declared type code 0".
  The current NAS message-type space does not use 0 for a dispatched plain
  message, so this is currently safe for the formal schema, but it is an
  implicit convention rather than an explicit schema fact.
- **Schema expressiveness:** one bit of meaning (dispatchable vs not); no way
  to distinguish wrapper kinds or other non-dispatchable outer structures.
- **Existing descriptor impact:** none; this is what the engine already does.
- **Future extensibility:** limited; any future non-dispatchable kind or
  explicit dispatch-role semantics would need another mechanism.

## Option B — explicit Dispatch Role / Message Kind

Add an explicit, optional metadata field, for example:

```proto
enum NasMessageDispatchRole {
  NAS_MESSAGE_DISPATCH_ROLE_UNSPECIFIED = 0; // backward-compatible default
  NAS_MESSAGE_DISPATCH_ROLE_EPD_MESSAGE_TYPE = 1;
  NAS_MESSAGE_DISPATCH_ROLE_NON_DISPATCHABLE = 2;
}
// on NasMessageMetadata:
optional NasMessageDispatchRole dispatch_role = 15;
```

The wrapper would declare `NON_DISPATCHABLE`; dispatched messages would declare
`EPD_MESSAGE_TYPE`. An unspecified value would mean "legacy derivation from
`message_type_code`", preserving compatibility for existing schemas.

### Impact

- **ProtoBuf presence:** an `optional` enum has explicit presence; absent,
  unspecified and declared roles remain distinguishable at the metadata level.
- **Zero ambiguity:** a message type code and the dispatch role are separate
  facts. A future message type 0 could still be explicitly dispatchable, and a
  wrapper is not identified merely by a zero scalar.
- **Schema expressiveness:** can represent security-protected wrappers, other
  non-dispatchable outer messages, and future message kinds without overloading
  a numeric type code.
- **Existing descriptor impact:** additive and non-breaking if `UNSPECIFIED`
  retains the legacy behavior. The existing formal descriptor does not need to
  change for current behavior; adopting B would allow a later schema revision
  to declare roles explicitly.
- **Future extensibility:** best fit for an explicit dispatch/security-header
  design and for a future automatic frame classifier.

## Recommendation

Adopt **Option B as the target contract design** once Owner review approves a
contract change. Keep **Option A's current behavior** as the interim
implementation and document it explicitly. Do not change the public contract in
Round 1.1.

A minimal B design should keep `message_type_code` unchanged, add the explicit
role as an optional additive field, and require Load to reject contradictory
combinations (for example `EPD_MESSAGE_TYPE` without a selector, or a
`NON_DISPATCHABLE` message with a message-type selector) once the field exists.
For now, the engine's checks already derive the current behavior from the
formats present.

## Plain-NAS boundary

This remains a **plain NAS** codec:

- `Decode` only accepts EPD/message-type dispatch groups; the wrapper is not in
  those groups.
- The formal `security_header_type` field does not declare a plain-only value
  range. Without such schema metadata the engine cannot validate that a caller
  passed a plain frame; a protected outer frame is the caller's responsibility
  and must be decrypted/verified outside this codec before `Decode`.
- The synthetic `TestWrapperBytesAreNotPlainDispatch` demonstrates that the
  fixture wrapper's bytes are not dispatched in that fixture. It is **not**
  protected-frame detection, and must not be cited as a security guarantee.

The engine still does not implement ciphering, integrity protection, MAC
calculation, SQN state machines or NAS security-state management, and this round
did not add any of them.
