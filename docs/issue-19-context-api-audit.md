# Issue #19：公共 API 与外部 Context 收敛审计

- 日期：2026-12-23
- 基线分支：`main`
- 基线 commit：`f3f78f84a6e9205838cb39f8a75822d3c792bd8e`
- 跟踪任务：[#19 简化 NAS Codec 公共 API 与外部 Context 依赖](https://github.com/odango-chan/nas-codec/issues/19)
- 设计依据：Google Docs《结绳｜NAS Codec Engine Phase 2 能力升级设计》§8、§9
- 本提交性质：审计基线；不代表 API 已迁移或实现整改完成。

## 1. 当前实现边界

当前公共调用方式仍为：

```go
decoded, err := schema.Decode(packet, DecodeOptions{Context: context})
encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: context})
```

代码路径：
- `decode.go`：`Schema.Decode` 调用 `beginParse`，随后执行完整 `validateMessageConditions`。
- `encode.go`：`Schema.Encode` 在写出字节前执行同一消息树条件校验。
- `parsed.go`：额外公开 `Schema.Parse`、`Schema.Validate` 与 `Parsed`，形成独立的两阶段 API。
- `condition.go`：`evalContext.scopes` 和 `evalContext.context` 当前同时参与条件求值，但二者职责不同。

## 2. Context 依赖证据

### 2.1 Schema 静态审计

Phase 2-E.1 / 2-E.2 报告基于正式 Descriptor：
- 来源：`odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`
- Descriptor SHA-256：`0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- 静态扫描：256 个 Context Key。
- Top-level 条件 presence 语义：256。
- Wire 结构解析、Length/Count、Oneof/Discriminator、Conditional Block、值结构/嵌套解析依赖：均为 0。

该结论说明在该 Descriptor 基线中，外部 Context 未参与 wire 边界、布局、长度或结构分支消歧。它不证明 256 个业务条件可以由 NAS 报文本身推断，也不证明这些条件在协议语义上无效。

### 2.2 语料重放交叉证据

PR #23（语料恢复 Draft，未合并）报告在 168 条去重 plain NAS 样本、空 Context 下：
- Decode 成功 88 条，失败 80 条。
- 失败项中 49 条为 `MISSING_CONTEXT`。
- 成功 Decode 的 88 条中，Encode 成功 51 条、失败 37 条；Encode 失败均报告为 `MISSING_CONTEXT`。
- 51 条成功往返均逐字节一致。

这是覆盖率诊断，不是正确性验收；其中其他失败仍须保留并单独归因。该数据说明 Context 已实质阻断正常调用，但不能单凭失败计数决定应忽略哪些规则。

### 2.3 外部状态来源

Phase 2-E 报告明确将 Context Key 的独立来源与调用者责任标记为 unknown；不得通过被条件控制字段的存在性反推 Context。特别是 EAP 相关条件，不能由 NAS 报文单独确定。

## 3. 收敛裁决（以 2026-12-23 Owner 决策为准）

1. **保留消息树内部作用域。** `evalContext.scopes` 跟踪当前消息、祖先、子消息和重复消息实例；它是字段引用与嵌套规则求值的必要机制，不等同于调用方 Context，必须保留。
2. **逐条区分可由当前消息推导的条件与外部状态。** 对每个 `CONTEXT_FLAG` 条件，先检查完整当前 Protobuf 消息及其嵌套字段是否已包含足以判定该条件的信息。若能确定，应优先由现有字段值、字段存在性或明确的消息内部引用求值；若不能确定，再依据规范条款和 Schema 证据确认它是否确属历史流程、UE 能力、网络状态等外部信息。
3. **不得按本次静态计数一刀切忽略 Context。** Phase 2-E 证明当前 Descriptor 的 Context Key 没有参与 wire 结构、Length/Count、Oneof/Discriminator 或 Conditional Block 决策；但它没有证明所有 256 个 key 都是外部状态，也没有证明它们都可以安全忽略。必须形成逐 key 的来源、当前消息可推导性、是否影响 wire、处理方式和证据清单。
4. **外部业务状态不属于基础 Codec 的阻断条件。** 对经逐项确认确实依赖历史消息、会话状态或外部业务状态、且不影响当前报文边界与结构解析的条件，基础 Decode / Encode 不应要求调用方传入状态，也不应伪装成完成了业务流程验证。保留字段本身的结构、类型、长度、位宽及边界检查。
5. **结构性依赖继续 fail-closed。** 若某条件确实参与 wire 布局、conditional block、oneof、长度 / 数量或边界判定，只有在当前报文和协议描述能无歧义确定时才可解析；否则明确报错，不默认值、不猜测。
6. **公共入口只保留 Load / Decode / Encode。** Decode 一次完成完整报文结构解析及 Codec 职责内可确定的必要检查；不公开 Parse / Validate / Parsed，也不另建 Validator。
7. **Encode 对称处理。** 按调用方提供的 Protobuf 消息与协议描述生成字节，校验 Codec 能确定的结构约束；不要求调用方重放历史业务状态。

当前 Owner 冻结的依据是 Google Docs《结绳｜NAS Codec Engine Phase 2 能力升级设计》v0.5（2026-12-23 补充决策），第 8.1、8.2、8.5、8.7、9.2 节。Phase 2-E 报告只作为执行阶段和静态依赖的证据，不能替代逐 key 的业务来源审计。

## 4. 预期公共 API

目标为：

```go
schema, err := codec.Load(descriptorSet, loadOptions)
if err != nil {
    return err
}

message, err := schema.Decode(packet)
if err != nil {
    return err
}

packet, err = schema.Encode(message)
```

`LoadOptions` 仍属于 Schema 加载配置；本任务不顺带处理 SHA-256 运行时选项（由 #20 跟踪）。

## 5. 实施与验收拆分

- R1-A：建立逐 Context Key 审计表。每条记录至少包含 key、rule ID、字段 / message、规范条款、当前消息是否可推导、推导字段路径、是否影响 wire、最终归类（消息内可判定 / 外部状态 / 未决）和证据。未决项不得静默忽略。
- R1-B：根据 R1-A 审计结果，先调整能够由当前消息字段确定的条件表达或求值路径；不得按字段名猜测，也不得从被条件控制字段的存在性反推条件。
- R1-C：移除公开 Parse / Validate / Parsed，保留 `beginParse` 等内部实现；Decode 作为单一公开入口。
- R1-D：将 Decode / Encode 公共签名收敛为无需调用方业务 Context 的入口。只对已确认属于外部业务状态、且不参与结构解析的条件解除阻断；结构性条件保持 fail-closed。
- R1-E：迁移全部调用者、README、doc.go、examples、普通测试及 Phase 2-E 诊断工具。
- R1-F：使用同一正式 Descriptor 与 168 条去重语料重放；分别报告 Decode、Encode、逐字节往返、错误分类与未决 Context；执行完整 Go test、race、vet 与 CI。

## 6. 验收门槛

- 默认构建公开的核心操作只有 Load / Decode / Encode（必要查询 API 另行列明）。
- 完整且结构自描述的 plain NAS 样本不因已确认属于历史业务状态的 Context 缺失而无法构造 Protobuf；逐 key 审计中的未决项必须单独报告。
- Decode 不把未执行的外部业务条件伪装为“已验证”；文档明确 Codec 只负责当前报文可确定的结构约束。
- Encode 不因缺少历史业务状态阻断对已给定 Protobuf 消息的结构编码。
- 截断、非法长度、未知 IEI、歧义布局、无法确定的结构仍返回明确错误。
- 对所有被跳过的外部条件保留规则 ID、字段和原因的可追踪审计，不修改 ca-schemas 协议语义。
- 不引入兼容旧 API 的包装层；不合并、不打 Tag、不发布。

## 7. 当前未解决项

- 168 条语料中除 Context 外的 31 条 Decode 失败（12 INCOMPLETE_RULE、10 TRUNCATED、3 CONDITION_VIOLATION、3 UNSUPPORTED_RULE、2 UNKNOWN_MESSAGE_TYPE、1 INVALID_LENGTH）不属于“忽略 Context”范围，必须继续保留并单独统计。
- Context Key 的业务来源 unknown；本轮不推断其值，不以字段存在性反推。
- 结构性 Context 静态计数为 0 的结论受 Descriptor SHA 限定；Schema 变更后必须重新扫描。
