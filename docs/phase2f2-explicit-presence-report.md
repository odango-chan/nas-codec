# NAS Codec Phase 2-F.2｜显式 Presence 迁移验收报告

2026-12-23 · 基线 `main` `d1a75289d78eda3afbeecae744debc7454189ba1`

- 旧 Descriptor：`ca-schemas@707d8132b5e28478589402410ceaae26f230e263`，
  SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- 新 Descriptor：`ca-schemas@8b181d751ab0fc2b75648af4cc202e8abe574849`，
  SHA-256 `520273add0f33b7f72fa9397eb0d24687445ec4a3711878462935c1e8d29a5f6`
  （schema `2.3.0`，registry `5`，833 rules）
- 外部语料：`samples.csv`（408 行）、`contexts.csv`（848 行）；均未提交。
- 回放工具：`tools/phase2f2/`，规则与迁移前基线 `d1a7528` 逐行对照。

## 1. Codec 修改范围

没有修改 Go 运行时代码。核对并实测的路径包括：

- `fieldIsPresent` 对 `HasPresence()` 字段使用 `msg.Has(fd)`；迁移前已在
  synthetic oneof / proto3 optional 场景使用该分支。
- `implicitScalarValueAvailable` 对显式 presence 字段返回 false，不把隐式
  标量默认值当作存在；本轮没有全局放宽该函数。
- 条件求值、字段读取、`dynamicpb` 构造、嵌套 IE、重复实例与祖先作用域、
  位域和 Encode Layout 均按同一 Descriptor 元数据工作。
- `decode.go` / `encode.go` / `condition.go` 对真实业务 oneof 与 synthetic
  oneof 都通过 `IsSynthetic()` 区分；本轮测试再次验证。
- 未加入 FiveGsMobileIdentity、SUCI 或任何具体 Message ID 的硬编码分支。

必要的固定信息与测试更新：

- `.github/workflows/go.yml` 的 ca-schemas 固定提交和 Descriptor SHA-256。
- `framing_test.go` 的完整 Descriptor 身份与 schema 版本。
- `testdata/vectors/phase2c.json`、`phase2d1.json` 与对应 README 的
  Descriptor 身份。
- 新增 `phase2f2_explicit_presence_test.go`，并纳入 CI 的 formal descriptor
  必跑测试列表。
- 新增 `tools/phase2f2/` 回放工具，两个版本可分别指定 Descriptor 与
  SHA-256，加载时仍通过 `LoadOptions.ExpectedSHA256` 校验。

ca-schemas 侧除此之外还为空的 `NoIdentity` 变体补充了
`(nascodec.v1.nas_wire) { value_octets: 0 }`。这是 Schema 元数据修正：此前
该空消息在无长度元数据时被 Codec 推导为 1 个 octet，导致 no-identity 类型
（`no_identity_spare_bits` 的合法值就是 0）在 presence 修复后继续以
`TRAILING_OCTETS` 失败。Codec 没有为此增加特例。

## 2. A/B/C 实验

| 组 | Code | Descriptor | 结果 |
| --- | --- | --- | --- |
| A | `d1a7528` | 旧 `0dc3c79c...` | 基线 |
| B | `d1a7528` | 新 `520273ad...` | 验证 Descriptor 效果 |
| C | 本轮 head | 新 `520273ad...` | 验证新 Codec |
| D（附加） | 本轮 head | 旧 `0dc3c79c...` | 已执行，与 A 完全一致 |

B 与 C 的全部状态、错误码、规则、字段、消息类型和统计逐项一致；A 与 D 也逐项
一致。因此本轮 Codec 运行时代码没有行为变化。固定 head `5421ee3` 的 C 组
回放结果与下表相同。

### 408 原始空上下文

| 指标 | A | B/C |
| --- | ---: | ---: |
| MATCH | 48 | 52 |
| DECODE ERROR | 304 | 296 |
| ENCODE ERROR | 56 | 60 |
| DIFF | 0 | 0 |
| Parse 成功 | 369 | 369 |
| Validate 成功 | 104 | 112 |
| MISSING_CONTEXT | 206 | 224 |
| MISSING_MANDATORY | 56 | 29 |
| CONDITION_VIOLATION | 3 | 3 |
| UNSUPPORTED_RULE | 0 | 1 |

### 299 去重空上下文

| 指标 | A | B/C |
| --- | ---: | ---: |
| MATCH | 22 | 25 |
| DECODE ERROR | 230 | 224 |
| ENCODE ERROR | 47 | 50 |
| DIFF | 0 | 0 |
| Parse 成功 | 263 | 263 |
| Validate 成功 | 69 | 75 |
| MISSING_CONTEXT | 146 | 160 |
| MISSING_MANDATORY | 45 | 24 |
| CONDITION_VIOLATION | 3 | 3 |
| UNSUPPORTED_RULE | 0 | 1 |

### 848 行历史上下文

| 指标 | A | B/C |
| --- | ---: | ---: |
| MATCH | 59 | 63 |
| DECODE ERROR | 705 | 697 |
| ENCODE ERROR | 84 | 88 |
| DIFF | 0 | 0 |
| Parse 成功 | 803 | 803 |
| Validate 成功 | 143 | 151 |
| MISSING_CONTEXT | 508 | 526 |
| MISSING_MANDATORY | 56 | 29 |
| CONDITION_VIOLATION | 96 | 96 |
| UNSUPPORTED_RULE | 0 | 1 |

## 3. 逐样本变化

A→B（以及 A→C）在 408 原始、299 去重、848 历史三组口径下：

- 目标字段的 `MISSING_MANDATORY` 实例：27/408、21/299 全部被消除；
- 消除后完全转 MATCH：4/408、3/299、4/848；
- 目标缺陷已修复但整报文仍失败：23/408、18/299；
  - 后续首个错误为 `MISSING_CONTEXT`：22/408、17/299；
  - 后续首个错误为 `UNSUPPORTED_RULE`：1/408、1/299；
- 成功转失败：0；
- Decode 成功但 Encode 失败：A→B 由 56 变为 60（408 原始），47 变为 50
  （299 去重）；
- DIFF：0（全部组）；
- 首个错误码变化：`MISSING_MANDATORY → MISSING_CONTEXT` 22 条（原始）、
  `MISSING_MANDATORY → UNSUPPORTED_RULE` 1 条；
- 首个错误规则变化：23 条原始样本、18 条去重样本的旧目标规则
  `R-5GMM-MOBILE-IDENTITY-OCTET1-BITS` 被清除。

受影响消息与字段（原始/去重）：

| 消息类型 | 修复样本数 | 字段（旧 `MISSING_MANDATORY`） |
| --- | ---: | --- |
| RegistrationRequest | 17 / 13 | `supi_format`、`odd_even_indication`、`eui64_spare_bits` |
| SecurityModeComplete | 4 / 3 | 同上 |
| DeregistrationRequestUeOriginating | 2 / 2 | 同上 |
| IdentityResponse | 4 / 3 | 同上 |

按字段统计（原始/去重）：`supi_format` 12/11、`odd_even_indication`
4/3、`eui64_spare_bits` 11/7。真实样本中未触发其余已迁移字段的旧
`MISSING_MANDATORY`，但它们仍通过单元测试和规范依据处理。

本轮没有把 `MISSING_CONTEXT` 或其他规则失败当作已解决，也没有通过放宽
校验提高通过率。Parse 成功数不变；新增成功来自严格语义校验而非结构解析。

## 4. 自动化验证

执行结果（完整 Descriptor 由环境变量提供）：

- `go test -count=1 ./...`：通过
- `go test -count=1 -race ./...`：通过
- `go test -tags phase2ediag ./...`：通过
- `go vet ./...`：通过
- `gofmt -l .`：无输出

CI 与两仓 PR 的提交状态以最终提交为准。新增测试覆盖：optional bool 的
false/true/absent、optional uint32 的 0/非零/absent、optional enum 的
0/非零/absent、条件成立与不成立下的存在/缺失、合法零值的 Parse / Validate /
Decode / Encode、ProtoBuf Marshal/Unmarshal presence 保持、synthetic oneof
与业务 `identity` oneof 的区别、嵌套 SUCI 与祖先 `supi_format` 作用域、
必需字段真正缺失仍拒绝、既有条件规则/位宽/长度校验回归，以及非目标消息
（IdentityResponse 头部和重复/嵌套结构）行为。

## 5. 未解决问题与建议

1. 22 条 `MISSING_CONTEXT` 和 1 条 `UNSUPPORTED_RULE` 是目标缺陷修复后暴露的
   后续阻塞，不属于本轮范围；其所需 context 来源仍需独立核实。
2. 条件规则的“May be included only when”与条件必选语义区分、delegated
   packet filter、placement 均未修改，仍按 Phase 2-F.1 报告列为后续工作。
3. 旧 Descriptor 仅作为外部基线保留，不引入长期双版本兼容路径。
4. 旧版报文的 zero/false 信息在 ProtoBuf 中已经丢失，无法凭空恢复。
