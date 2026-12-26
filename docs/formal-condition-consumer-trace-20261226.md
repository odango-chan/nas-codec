# NAS Condition metadata — Proto → internal model → validation/runtime consumers

Fixed source snapshot: `d8a460dd18ba28580d982c0eba4e633198c044b9`, PR #38 integration branch before this audit's documentation commits.

## Scope

Six Proto messages, 20 fields:
- `NasConditionOperand` (7)
- `NasConditionExpression` (4)
- `NasConditionAllOf` (1)
- `NasConditionAnyOf` (1)
- `NasConditionBinding` (5)
- `NasConditionRule` (2)

Machine-readable detail: `docs/formal-condition-consumer-trace-20261226.csv`.

## Conversion and validation

- `NasConditionRule.bindings` → `convertConditionRule` → `ConditionRule.Bindings`; each binding requires a field reference and expression.
- `scope` and `presence_relation` are converted; relation is range-checked from `necessaryOnly` through `advisory`.
- `NasConditionExpression.node` is the real Proto oneof. `convertConditionExpr` rejects a missing selected node and recursively converts operand, all_of, any_of and not.
- AllOf/AnyOf operands are recursively converted by `nestedExpressions`.
- Operand kind/operator/context key/field/integer values/enum values/directions are converted into `ConditionOperand`.
- During Load rule-reference validation, `validateRulePayloadReferences`, `validateConditionExprRefs`, `validateConditionExpression` and `validateConditionOperand` validate references, expression shape, kind-specific operand constraints, operator constraints, enum values, directions and declared context-key shape.

## Runtime consumers

- `condition.go` evaluates expressions and operands; handles all_of/any_of/not recursion; applies binding scope and presence relation; resolves field references and context keys.
- `rule_validation.go` validates condition references, expression shape and kind/operator-specific operand combinations.
- Decode/Encode paths invoke the shared condition evaluator for their respective operation scope; the field-level call paths are retained in the trace table.
- `ContextDescription` is converted but no production Runtime read was found in the inspected paths; it is descriptive metadata.
- `NasConditionBinding.note` is not copied into the runtime object.

## Semantics boundary

This closes the static conversion/validation/consumer trace for the six Condition messages, not a formal semantics proof. It does not prove that three-valued/unknown context outcomes, short-circuit behavior, scope, presence relation, external context inputs, or failure categories match an independent specification.

Context flags must remain explicit external inputs. Do not silently model session history, prior messages, or an external business state machine as implicit Codec state. Their allowed names, value domain and unavailable-context behavior must be defined independently and represented in `WF(Desc)` / `SemDecode` / `SemEncode`.

Next: continue the same trace for LayoutStep, ElementLayoutRule, Placement, LengthWidth, Count, LengthDerivation, Consistency, Delegated and Message/IE/Wire/Envelope metadata. Then derive the independent Condition semantics and corresponding Lean obligations; do not add isolated truth-table theorems without a path to the top-level correctness claims.
