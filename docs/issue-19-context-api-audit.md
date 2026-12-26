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

Schema 原始说明已经明确标记 Context Key 的来源为调用方提供的外部状态；不得通过被条件控制字段的存在性反推 Context。特别是 UE 能力、历史协商和 EAP 相关条件，不能由 NAS 报文单独确定。

## 3. 收敛裁决（依据 Schema 原始说明逐项核对）

1. **256 个 Context Key 均为外部语义前置条件。** 当前 ca-schemas main 的 nas_rules.proto 中，每个唯一 key 的 context_description 都明确标注为 caller-supplied external state / external precondition，且说明 not derived from the message。详见逐项清单。
2. **不是让 Codec 从当前字段猜测这些状态。** 例如 UE 能力、之前是否提供过能力、S1/N1 迁移、会话类型、UE 请求意图等，不能从某个受条件控制 IE 是否出现来反推。
3. **这些条件保留在协议资料中，但退出基础 Codec 执行阻断路径。** 保留 Rule ID、TS 24.501 条款和原始说明用于追溯；不要求 Decode / Encode 调用者传入这些业务状态，也不把未执行语义检查伪装成“协议验证通过”。
4. **Codec 只执行 wire / 当前消息结构职责。** 消息分派、IE 格式、字段位置、长度、位宽、重复结构、边界，以及能由当前报文自身确定的内部一致性仍须执行。
5. **保留消息树内部作用域。** `evalContext.scopes` 跟踪当前消息、祖先、子消息和重复消息实例；它不是外部 Context，必须保留。
6. **结构性歧义仍 fail-closed。** 对真正影响 wire 边界或布局、且不能从当前报文和协议描述无歧义确定的情况，明确返回错误，不默认、不猜测。
7. **公共入口收敛为 Load / Decode / Encode。** 不公开 Parse / Validate / Parsed，不另建 Validator。SHA-256 运行时清理仍由 #20 负责，不混入本轮。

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

- R1-A：已完成 Schema 源文件逐项盘点，产出 256-key inventory；当前 Schema 明确将全部这些 Key 定义为外部状态，不再将其误判为“可能可从当前消息推导”。
- R1-B：在 nas-codec 中将 wire 规则执行与外部语义条件分开。保留原始规则来源和说明，不再让外部条件阻断基础 Decode / Encode；不改写 3GPP 语义，也不从字段存在性反推外部状态。
- R1-C：移除公开 Parse / Validate / Parsed；保留内部解析实现。
- R1-D：移除 DecodeOptions / EncodeOptions 中外部 Context 的公共输入；保留 evalContext.scopes 内部消息树作用域。
- R1-E：迁移调用者、README、doc.go、examples、普通测试和 Phase 2-E 诊断工具。
- R1-F：使用同一正式 Descriptor 与 168 条去重语料重放，分别报告 Decode、Encode、逐字节往返、结构错误和未执行语义条件；执行完整 Go test、race、vet 与 CI。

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
