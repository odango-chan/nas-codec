> **Historical report, superseded by the Owner decision of 2026-12-23.** This report records the earlier Phase 2-F.1 experiment that introduced public `Parse` / `Validate`. The current API direction is defined by the Phase 2 design v0.5, §8–§9: only `Load`, `Decode` and `Encode` are public operations; independent `Parse`, `Validate` and `Validator` APIs are removed. Keep this report only as decision history, not as the current API contract. See [R1 implementation PR #26](https://github.com/odango-chan/nas-codec/pull/26).

# NAS Codec Phase 2-F.1｜Parse / Validate 拆分验收报告

2026-12-23 · 基线 `850655f74e7f0edb3954b1d563154743d258d57c`（PR #13 Head）
固定 ca-schemas Descriptor：`707d8132b5e28478589402410ceaae26f230e263`，SHA-256
`0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`。
本报告不包含原始语料；逐行证据保存在本地。

## 1. 实现边界

- `Schema.Parse` 复用 `decode.go` 的结构解析路径，在原有后置校验回调之前停止。
- `Schema.Validate` 复用 `condition.go` 的 `validateMessageConditions` 步行，重建方向与根作用域。
- `Schema.Decode` 保持 Parse + Validate 的原有顺序、签名和首错优先级。
- `Schema.Encode` 未修改，缺少上下文或校验失败时仍不返回编码字节。
- `Parsed` 保存私有消息、输入字节副本、上下文快照、Schema 与消息类型；读取消息、Wire 和 Context 均返回独立副本。
- 未修改 ca-schemas、Descriptor、Registry 版本、固定哈希、optional presence、条件规则语义、delegated packet filter 或 placement。
- Phase 2-E 的 `phase2ediag` 入口保持 build tag 隔离。

## 2. 新增公共 API

- `(*Schema).Parse(nas []byte, opts DecodeOptions) (*Parsed, error)`
- `(*Schema).Validate(p *Parsed, opts DecodeOptions) error`
- `Parsed.Message()`, `Parsed.Wire()`, `Parsed.Context()`, `Parsed.Schema()`,
  `Parsed.MessageType()`, `Parsed.DescriptorSHA256()`, `Parsed.SchemaVersion()`,
  `Parsed.RulesRegistryVersion()`
- 新错误码：`INVALID_PARSED`、`CONTEXT_CONFLICT`。
- 使用说明与可运行示例已更新到 `README.md`、`doc.go`、`example_test.go`；
  `go doc` 注释说明了 Parse 成功不代表协议语义验证通过。

## 3. 自动化验证

| 检查 | 结果 |
| --- | --- |
| `go test -count=1 ./...` | 通过 |
| `go test -count=1 -race ./...` | 通过 |
| `go test -tags phase2ediag ./...` | 通过 |
| `go vet ./...` | 通过 |
| `gofmt -l .` | 无输出 |

新增测试覆盖：Parse 成功但 Validate 缺上下文、补充正确/错误上下文、false 与缺键、
Parse/Validate 上下文冲突、跨 Schema 与非法快照、nil/截断/非法长度/未知 IEI、
嵌套消息/祖先作用域/repeated 实例隔离、Parsed 快照副本隔离、条件块结构上下文缺失、
Parse+Validate 与 Decode 等价、并发调用（race）。

## 4. 408 / 299 空上下文回归

同一 Descriptor、同一输入、同一 Context，基线 `850655f` 与新版逐行比较。

| 指标 | 408 原始 | 299 去重 |
| --- | ---: | ---: |
| 基线严格 Decode 成功 | 104 | 69 |
| 新版严格 Decode 成功 | 104 | 69 |
| 基线 MATCH | 48 | 22 |
| 新版 MATCH | 48 | 22 |
| 基线 DECODE ERROR | 304 | 230 |
| 新版 DECODE ERROR | 304 | 230 |
| 基线 ENCODE ERROR | 56 | 47 |
| 新版 ENCODE ERROR | 56 | 47 |
| 基线 DIFF | 0 | 0 |
| 新版 DIFF | 0 | 0 |
| 新版 Parse 成功 | 369 | 263 |
| 新版 Parse 失败 | 39 | 36 |

新版 Parse 失败分布（原始/去重）：

- `INCOMPLETE_RULE` 16/14
- `TRUNCATED` 12/11
- `UNKNOWN_MESSAGE_TYPE` 4/4
- `UNSUPPORTED_RULE` 2/2
- `FIXED_BITS` 2/2
- `INVALID_LENGTH` 1/1
- `UNKNOWN_IEI` 1/1
- `UNKNOWN_EPD` 1/1

Parse 成功后执行 Validate 的结果（原始/去重）：

| Validate 结果 | 408 原始 | 299 去重 | 含义 |
| --- | ---: | ---: | --- |
| 成功 | 104 | 69 | 完整后置校验通过 |
| `MISSING_CONTEXT` | 206 | 146 | 校验未完成 |
| `MISSING_MANDATORY` | 56 | 45 | 语义校验失败 |
| `CONDITION_VIOLATION` | 3 | 3 | 语义校验失败 |

即 Parse 成功的 369/263 条中，只有 104/69 条完成严格校验；其余为校验未完成或语义校验失败。
Parse 成功未被统计为协议验证通过。

## 5. 848 行历史上下文回放

- 全部 848 行：严格 Decode/Encode 的状态、首错码、错误字段、规则 ID、Context key、
  MessageType、错误文本和编码字节逐项与基线一致，差异 0。
- Parse + Validate 与严格 Decode 的等价性检查：0 条不一致；两者成功时动态消息与 Wire 相同。
- 全部 848 行 Parse 成功 803 条，其中 Validate 成功 143 条；
  440 条历史候选上下文行中 Parse 成功 434 条，失败 6 条，均为 `INCOMPLETE_RULE`。
- 无严格行为偏差。新 API 的预期差异是：206/146 条空上下文样本在 Parse 成功后由
  Validate 报告 `MISSING_CONTEXT`（校验未完成），而不再混同为 wire 解析失败；
  56/45 条 `MISSING_MANDATORY` 与 3/3 条 `CONDITION_VIOLATION` 是后置语义失败；
  39/36 条仍为结构解析失败。

复现工具：`tools/phase2f1/replay.py`，固定基线与新版逐行输出写入外部目录。

## 6. 后续 Schema 问题清单（本轮未修改）

1. `FiveGsMobileIdentity` 的 `odd_even_indication`、`supi_format`、`eui64_spare_bits`
   使用隐式 presence，条件标量/位域无法区分合法零值与字段缺失；Phase 2-E 报告为
   27/408、21/299 条 `MISSING_MANDATORY`。需要显式 presence 迁移并重新生成 Schema。
2. 条件规则尚未区分“仅作为包含条件（may be included only when）”与“条件成立必须存在”。
   Phase 2-E 报告有 4 条规则摘要明确为前者却执行双向约束，影响 29/408、24/299 条；
   固定 Descriptor 全量文本筛选共得到 36 个候选规则 ID。4 条为报告归因口径，待逐项核对 ID 与原条款，不与 36 相加。本轮未改变条件规则的必要性/充分性语义。
3. `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` 仍为 `INCOMPLETE`，
   Phase 2-E 报告影响 16/408、14/299 条；属于 delegated packet filter 范围。
4. `R-PDU-ADDRESS-SMF-LINK-LOCAL-PLACEMENT` 的 placement 能力当前引擎未实现，
   据 Phase 2-E 报告影响 2/408、2/299 条；属于 placement 范围。
5. Phase 2-E 观测到的 81 个 context key 来源仍为未知，需要独立来源核实；
   本轮没有根据字段存在性反推业务上下文。
6. 上述 Schema/引擎问题应在后续阶段单独开基线；不得以 Parse 成功或本轮回放 MATCH 作为协议正确性证明。
