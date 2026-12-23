# Phase 2-F｜NAS 结构解析与条件校验

2026-12-23 · 设计草案与代码复核，尚未变更公共 API。基线 [nas-codec #13](https://github.com/odango-chan/nas-codec/pull/13) @ `0f24976e73122c02e3f1d74657bdf4ed44ed5195`。固定 [ca-schemas Descriptor](https://github.com/odango-chan/ca-schemas/blob/707d8132b5e28478589402410ceaae26f230e263/packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb)，SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`。

## 1. 最小拆分方案

第一步只拆分既有处理阶段，保留 Schema、规则解释和校验顺序。现有 Decode 与 Encode 签名不变。Parse 和 Validate 先以内部分层和测试验证，再决定公开接口。

| 入口提案 | 成功含义 | 失败行为 |
| --- | --- | --- |
| `s.Parse(nas []byte, opts DecodeOptions) (*Parsed, error)` | 按当前描述符完整消费一条明文 NAS，产生动态 ProtoBuf。尚未执行后置条件校验 | 返回 nil 和原始解析错误。若上下文影响结构且缺失，禁止猜测布局 |
| `s.Validate(p *Parsed, opts DecodeOptions) error` | 对本次解析结果执行 Decode 方向的后置条件和重复字段检查 | 首个缺键返回原 ErrMissingContext，表示未完成。其他错误保留原错误码、字段及规则 |
| `s.Decode` | 结构和严格后置校验均通过 | 任一阶段失败返回 nil 和原错误 |
| `s.Encode` | Encode 方向校验和布局写出均成功 | 任何失败均不向调用方交付字节 |

Parsed 与 Decoded 使用不同类型。Parsed 保存私有消息、所属 Schema、消息类型、输入字节副本和解析时所用上下文快照。对外读取消息提供独立副本，避免修改后仍沿用原报文校验结论。Validate 检查 nil 和 Schema 实例，重建方向与根作用域。允许补充上下文，原有键取值冲突时要求重新解析。校验结果只对该快照有效。此入口不承诺对任意手工构造的 ProtoBuf 做完整协议认证。

例如收到字段齐全但缺少过程上下文的报文，Parse 可以成功。Validate 报缺键后，调用方可补入独立来源的上下文，再校验同一快照。缺失上下文、明确违反规则、校验成功分别记录。禁止用字段存在性反推控制该字段的条件。

## 2. 代码复核与修改位置

- [decode.go](../decode.go#L143) 已在完整读取后调用校验回调。在这里提取内部解析步骤，保留原有 header、边界、IEI、布局、值域及可执行性检查。未到回调的失败不应全部归因为结构损坏。Parse 只保证通过该阶段已有检查。
- [condition.go](../condition.go#L684) 假定根消息已经入栈。独立 Validate 需要重新 push 一次并成对 pop。严格 Decode 可以复用原作用域，禁止重复入栈。子消息及 repeated 项继续逐实例检查。
- [encode.go](../encode.go#L54) 写入前按 Encode 方向校验。不可用 Decode 方向的 Validate 替代。后续 [布局检查](../encode.go#L896) 也会要求条件成立时字段存在，修改 presence 策略时必须同步核对。
- [phase2e_diag.go](../phase2e_diag.go) 的宽松遍历复制了严格条件逻辑。保持 build tag 隔离，不将研究入口提升为 Parse。先用等价测试约束两条路径，后续调整规则时避免分叉。
- [decode.go](../decode.go#L1331) 的条件块在消费字节时求值。当前样本未观察到结构缺键，通用引擎仍需保留此失败路径。

## 3. Schema 单独演进

### 3.1 零值与缺失

已核对 FiveGsMobileIdentity 的 odd_even_indication（4，bool）、supi_format（5，enum）、eui64_spare_bits（11，uint32）。三个字段均未设置 proto3_optional，也不属于 oneof。建议在 Schema 侧保留编号和类型，改为显式 presence。验证新生成代码、合成 oneof 过滤、Descriptor 兼容检查及显式零值序列化。旧消息中已经丢失的 presence 无法还原。禁止全局将标量默认值判为存在。

### 3.2 条件绑定

[condition.go](../condition.go#L750) 对适用条件执行双向约束。建议绑定明确记录以下三种关系，P 表示字段存在，C 表示条件成立。仅在绑定适用于当前方向且条件可判定时使用此表。

| C | P | 仅允许 P ⇒ C | 条件要求 C ⇒ P | 双向 P ⇔ C |
| --- | --- | --- | --- | --- |
| 假 | 否 | 通过 | 通过 | 通过 |
| 假 | 是 | 违反条件 | 通过 | 违反条件 |
| 真 | 否 | 通过 | 缺失 | 缺失 |
| 真 | 是 | 通过 | 通过 | 通过 |

单独的 shall when 不自动蕴含反向禁止。需核对完整条款和其他约束。现有绑定保持原语义，未知新策略应拒绝加载。不得在运行时解析英文摘要。新增策略需要 Schema 与读取端协同更新，单独评估 registry 版本与固定哈希。独立的 REPEATED_REQUIRED 约束和结构条件块不随一般允许条件放宽。

## 4. 验收与分工

1. Codec 先用固定 Descriptor 验证拆分等价性。逐行对比旧版与新版严格 Decode、Encode 的成功状态、首错码、字段、规则、输出字节。验证 Parse 成功后补键、同名不同 Schema、上下文冲突、错误输入、重复成员作用域和假值与缺键的区别。运行普通、race 及 phase2ediag 测试。
2. DSH 在已有 Go 环境按 [回放说明](../tools/phase2e/README.md) 使用 manifest 固定的 #11、#12 提交以及 #13 修正后的分析器。验证两份 JSONL 各 848 行，按 row、id、样本 SHA、mode、context 对齐。原始 408、去重 299，单变量比较 440 对。核对空上下文 MATCH 分别为 46/48 和 20/22。仅在真实回放完成后更新边际收益，保留两版逐行输出供复核，不提交原始样本。
3. 研究报告的 369/408、263/299 是到达后置校验的参考计数。194/408、136/299 表示仅因缺上下文可恢复的研究子集。二者均不能计为严格通过。对照实现逐条解释偏差。
4. Schema 变更后另开基线，分别验证三类条件的四种组合、未知上下文、零值显式存在与缺失、双方向布局。统计受影响样本用 ID 和 SHA 去重，禁止直接相加。委托包过滤器及 placement 保持独立范围。

## 附录｜需要核对原条款的规则

从固定 Descriptor 的文件选项中逐个读取规则记录，匹配字节串 `May be included only when`，得到 36 个不同规则 ID。下表为文本筛选候选，不能直接据此改写规则。Phase 2-E 报告所列 4 条及 29/24 条失败仍待双版本逐行记录关联验证。

- `R-PDUSESSESTACC-IP-HEADER-COMPRESSION-CONFIGURATION`
- `R-PDUSESSESTACC-ETHERNET-HEADER-COMPRESSION-CONFIGURATION`
- `R-PDUSESSESTREJ-BACK-OFF-TIMER-VALUE`
- `R-PDUSESSESTREJ-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR`
- `R-PDUSESSESTREJ-RE-ATTEMPT-INDICATOR`
- `R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE`
- `R-PDUSESSMODREJ-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR`
- `R-PDUSESSMODREJ-RE-ATTEMPT-INDICATOR`
- `R-PDUSESSRELCMD-FIVE-GSM-CONGESTION-RE-ATTEMPT-INDICATOR`
- `R-REGACC-CONFIGURED-NSSAI`
- `R-REGACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE`
- `R-REGACC-NON-3GPP-DE-REGISTRATION-TIMER-VALUE`
- `R-REGACC-T3447-VALUE`
- `R-REGACC-T3448-VALUE`
- `R-REGACC-UE-RADIO-CAPABILITY-ID`
- `R-REGACC-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION`
- `R-REGACC-NSAG-INFORMATION`
- `R-REGACC-REGISTRATION-ACCEPT-TYPE-6-IE-CONTAINER`
- `R-REGREJ-LOWER-BOUND-TIMER-VALUE`
- `R-REGREJ-N3IWF-IDENTIFIER`
- `R-REGREJ-TNAN-INFORMATION`
- `R-ULNASTRANSPORT-NON-3GPP-ACCESS-PATH-SWITCHING-INDICATION`
- `R-ULNASTRANSPORT-PAYLOAD-CONTAINER-INFORMATION`
- `R-DLNASTRANSPORT-BACK-OFF-TIMER-VALUE`
- `R-DLNASTRANSPORT-LOWER-BOUND-TIMER-VALUE`
- `R-DEREGREQUEORIG-UNAVAILABILITY-INFORMATION`
- `R-DEREGREQUETERM-LOWER-BOUND-TIMER-VALUE`
- `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE`
- `R-SERVICEACC-T3448-VALUE`
- `R-SERVICEREJ-T3448-VALUE`
- `R-SERVICEREJ-LOWER-BOUND-TIMER-VALUE`
- `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID`
- `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION`
- `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION`
- `R-CFGUPDCMD-NSAG-INFORMATION`
- `R-CPSERVICEREQ-ADDITIONAL-INFORMATION`
