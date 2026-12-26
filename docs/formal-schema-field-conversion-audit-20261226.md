# P1.5 — NAS Options Proto 字段转换与 Load 入口盘点（2026-12-26）

## 范围与固定快照

- 仓库：`odango-chan/nas-codec`
- PR #38 分支：`integration/nas-codec-candidate-20261225`
- 基线 HEAD：`d8a460dd18ba28580d982c0eba4e633198c044b9`（本报告生成时的实际分支头；后续提交会改变 HEAD）
- Proto 合同文件：`contracts/nascodec/v1/nas_options.proto`
- 转换实现：`metadata.go`
- Load 入口：`schema.go`
- 规则验证：`rule_validation.go`
- 机器可读字段表：`docs/formal-schema-field-conversion-inventory-20261226.csv`

## 1. 静态盘点数量

| 对象 | 数量 |
|---|---:|
| Proto message | 32 |
| Proto enum | 25 |
| Proto message 字段 | 226 |
| enum value | 130 |
| optional 字段 | 73 |
| repeated 字段 | 30 |
| Proto oneof | 0 |

字段级转换初筛：
- DIRECT_CONVERSION: 200
- INDIRECT_CONVERSION: 2
- UNRESOLVED: 2
- NOT_COPIED_TO_RUNTIME: 14
- NO_RUNTIME_CONVERTER: 8

说明：DIRECT/INDIRECT 只表示在当前 converter 路径中发现了字段读取，不代表字段已被 Load 正确验证、被 Encode/Decode 消费或已纳入独立 Lean 语义。CSV 中逐字段记录消息、字段号、类型、presence/cardinality、源码行、converter、Load 入口、验证链和未读原因。

## 2. 当前能确认的转换路径

- `NasFileMetadata`：`Load → loadFileMetadata → convertFileMeta`，之后执行 schema version 一致性、registry version 一致性和受支持 registry gate。
- `NasRuleDefinition`：`Load → loadRuleRegistry → convertRule → 对应 payload converter`。规则 payload 的 kind 与 payload 一致性由 `validateRulePayloadKind` 检查，且九种 payload 是 optional 字段，不是 Proto oneof。
- `NasMessageMetadata`：`Load → buildMessages → convertMessageMeta`，随后进行 schema version 和 message type 构造检查。
- `NasFieldMetadata`：`Load → scanDescriptors/buildFieldPlan → convertFieldMeta`，随后进入坐标、引用、布局和 placement 检查。
- `NasIeMetadata`、`NasMessageWireMetadata`、`NasEnvelopeMetadata`：在 `scanDescriptors` 中分别通过对应 converter 读取。
- `NasConditionAllOf.operands` 与 `NasConditionAnyOf.operands` 是经 `nestedExpressions` 递归转换，不是由同名字段 getter 直接读取。
- `NasConditionExpression.node` 是当前合同中真实的 Proto oneof；它与 `NasRuleDefinition` 的九个 optional payload 不同。

## 3. 当前发现的非 Runtime 转换字段

下列字段在对应 converter 中没有读取；当前应标为非运行时元数据或待确认项，不得默认为运行时语义：

- `NasSpecConflict` 的 8 个字段：当前没有对应 converter，属于规范冲突审查记录，不进入 Codec Runtime。
- 说明性字段：`notes`、`readiness_note`、`NasConditionBinding.note`、`NasConsistencyRule.note` 等没有进入内部运行时对象。
- `NasFieldMetadata.condition_spec_ref`：未见 converter 读取；不能当作执行条件。
- `NasIeMetadata.definition_source`、`NasIeMetadata.spec_conflicts`：未见 converter 读取；属于来源/裁决记录。
- `NasFileMetadata.descriptor_identity_policy`：未见 converter 读取；不得借此重新引入已移除的运行期 Descriptor SHA-256 绑定。
- 以上字段的完整列表与行号以 CSV 为准；若未来要让其中某项影响运行语义，必须先明确进入独立 Descriptor 语义及 WF 条件，再修改实现和证明。

## 4. Presence 与结构边界

- 73 个 optional 字段需要逐个区分 absent 与显式默认值；不得将 Proto3 普通 scalar 默认值误认为存在性信息。
- 30 个 repeated 字段在 Proto3 中无法区分 absent 与 empty；其语义应按字段用途定义为列表值，不得凭空恢复存在性。
- 只有一个真实 Proto oneof：`NasConditionExpression.node`。
- `NasRuleDefinition` 的九个 optional payload 由应用层 `validateRulePayloadKind` 做 kind/payload 检查；这一约束必须进入独立 `WF(Desc)`，不能只依赖 Load 成功的事实。

## 5. 尚未闭合的链路（本报告不宣称完成）

当前报告已追踪 Proto 字段到转换入口和 Load 主流程，但没有把 202 个已读取字段全部证明到：
1. 对应的内部结构成员；
2. 每个字段的精确 Load validation guard；
3. 实际 Encode/Decode 的所有读取点和分支；
4. 独立 `Desc`/`WF(Desc)`/`SemEncode`/`SemDecode` 中的对应语义。

下一步按 CSV 逐字段推进上述闭包，特别是区分“已转换但未被 Runtime 消费”“只参与 Load 验证”“Encode-only”“Decode-only”“双向消费”“只影响诊断/文档”。对每个字段必须给出实际函数和行号，不以字段名搜索命中代替调用路径证明。

## 6. 不改变的约束

- 不新增公开 Parse/Validate API。
- 不把外部历史状态、会话状态或业务状态引入无状态 Codec。
- 不删减条件规则，不以“条件不影响布局”为由删除。
- 不因转换成功就认定 Runtime 支持；不因样本通过就认定语义正确。
- 本轮是静态源码盘点，不修改生产 Schema/Runtime/Lean proof，不合并、转 Ready、打 Tag 或发布。
