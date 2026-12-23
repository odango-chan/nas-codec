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

## 3. 收敛裁决

1. **保留消息树内部上下文。** `evalContext.scopes` 是当前解码/编码消息实例链，用于当前消息、祖先和直接子消息实例的显式引用；不得删除、扁平化为全局查找或按字段名近似匹配。
2. **移除基础 Codec 对外部业务 Context 的强制依赖。** 对静态审计确认仅用于顶层条件 presence 的 Context，不再作为基础 Decode / Encode 的阻断输入。Codec 不从字段存在性推断业务状态，也不声称已完成这些业务条件的语义验证。
3. **保留真正的结构性 fail-closed。** 若后续 Schema 中出现 Context 参与 conditional block、oneof、length/count、布局或其他 wire 消歧，不能默认跳过；必须提供最小报文例子、对应规则及无法唯一解析的证据，单独裁决。
4. **Decode 是完整单入口。** 将结构解析与当前可由报文本身确定的必要检查收敛在 `Schema.Decode`；不再公开 Parse / Validate / Parsed，也不增加新 Validator / Serialize。
5. **Encode 对称处理。** 按调用者提供的 Protobuf 消息及 Schema 编码，不要求调用者重放历史业务状态；仍拒绝非法字段值、布局、长度、位宽、必需结构和不支持的编码规则。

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

- R1-A：把上述静态 Context 分类固化为可重复审计测试/报告；补充对结构阶段 Context 依赖的守门检查。
- R1-B：移除公开 Parse / Validate / Parsed；保留现有 `beginParse` 作为 Decode 内部实现，不复制解码器。
- R1-C：移除基础 API 的 DecodeOptions / EncodeOptions 外部 Context 输入；顶层外部条件缺失不再阻断基础 Codec，结构性条件仍 fail-closed。
- R1-D：迁移所有调用者、README、doc.go、examples、普通测试和 phase2e 诊断工具。
- R1-E：在同一正式 Descriptor 与 168 条去重语料上重放；分别报告 Decode、Encode、逐字节往返、错误分类；执行完整 Go test、race、vet 与 CI。

## 6. 验收门槛

- 默认构建公开的核心操作只有 Load / Decode / Encode（必要查询 API 另行列明）。
- 完整且结构自描述的 plain NAS 样本不因历史业务 Context 缺失而无法构造 Protobuf。
- Decode 不把未执行的业务语义条件伪装为“已验证”；文档明确 Codec 只负责 wire/结构层。
- Encode 不因缺少历史业务状态阻断对已给定 Protobuf 消息的结构编码。
- 截断、非法长度、未知 IEI、歧义布局、无法确定的结构仍返回明确错误。
- 对所有被跳过的外部条件保留规则 ID、字段和原因的可追踪审计，不修改 ca-schemas 协议语义。
- 不引入兼容旧 API 的包装层；不合并、不打 Tag、不发布。

## 7. 当前未解决项

- 168 条语料中除 Context 外的 31 条 Decode 失败（12 INCOMPLETE_RULE、10 TRUNCATED、3 CONDITION_VIOLATION、3 UNSUPPORTED_RULE、2 UNKNOWN_MESSAGE_TYPE、1 INVALID_LENGTH）不属于“忽略 Context”范围，必须继续保留并单独统计。
- Context Key 的业务来源 unknown；本轮不推断其值，不以字段存在性反推。
- 结构性 Context 静态计数为 0 的结论受 Descriptor SHA 限定；Schema 变更后必须重新扫描。
