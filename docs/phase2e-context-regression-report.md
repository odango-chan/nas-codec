# NAS Codec Phase 2-E.1 / 2-E.2 专项工程验证报告

- 日期：2026-12-23
- 被测仓库：`odango-chan/nas-codec`
- PR #11：`034b5deb6a8263b6fd5fcf183771c6faf89a39e2`
- PR #12：`802e674c72619917aac2c6e7f10312c1ccbd1c4d`
- 正式 Descriptor：`odango-chan/ca-schemas@707d8132b5e28478589402410ceaae26f230e263`，路径 `packages/ca/protocol/nas/v1/evidence/nas_schema.descriptor.pb`，SHA-256 `0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6`
- 外部样本：`samples.csv`（408 行，SHA-256 `4463ecfe...b8cb`）与 `contexts.csv`（848 行，SHA-256 `0a4aad9e...6f95`）
- 复现工具与哈希清单：`tools/phase2e/`、`tools/phase2e/manifest.json`

本轮所有数字均由当前代码对上述提交实际执行得到，未引用上一轮报告数字。

## 1. 双版本真实回归结果

同一 Descriptor、同一输入、同一 `Context`，分别运行 PR #11 与 PR #12。

### 408 条原始记录（空上下文）

| 版本 | MATCH | DECODE ERROR | ENCODE ERROR | DIFF |
| --- | ---: | ---: | ---: | ---: |
| PR #11 | 46 | 314 | 48 | 0 |
| PR #12 | 48 | 304 | 56 | 0 |

### 299 条去重记录（空上下文，按 `plain_sha256` 首次出现）

| 版本 | MATCH | DECODE ERROR | ENCODE ERROR | DIFF |
| --- | ---: | ---: | ---: | ---: |
| PR #11 | 20 | 239 | 40 | 0 |
| PR #12 | 22 | 230 | 47 | 0 |

### 逐条转移

- 新增成功（2 条，408/299 均为 2）：
  - `221 ServiceLevelAuthenticationCommand`：`UNSUPPORTED_RULE` → `MATCH`
  - `222 ServiceLevelAuthenticationComplete`：`UNSUPPORTED_RULE` → `MATCH`
- 成功转失败：0 条。
- 错误类型变化（8 条，去重后 7 条）：全部为 `DECODE ERROR` → `ENCODE ERROR`。
  - 120、126、145、146、405、406 `ServiceRequest`：`VALUE_RANGE` → `MISSING_CONTEXT`
  - 184、185 `RelayKeyAccept`：`UNSUPPORTED_FORMAT` → `MISSING_CONTEXT`
- 同类错误内部的错误码变化（408 / 299）：66 / 53 条，不是状态类别变化。
  - `VALUE_RANGE → MISSING_CONTEXT`：27
  - `VALUE_RANGE → MISSING_MANDATORY`：27
  - `UNSUPPORTED_RULE → MISSING_CONTEXT`：7
  - `ONEOF_SELECTION → MISSING_CONTEXT`：2
  - `VALUE_RANGE → FIXED_BITS`：2
  - `VALUE_RANGE → TRUNCATED`：1

结论：PR #12 相对 PR #11 在本语料上未出现 `MATCH → 非 MATCH` 回归；新增 2 条 MATCH。但 66 条错误码变化主要反映校验顺序/校验路径变化，不能直接当作能力提升。

将本轮重放与修正前同输入的 replay 结果逐项比对，408/299 的状态计数、状态转移与错误码变化均未发生变化；本轮的配对口径修正只影响 context key 的边际统计。

## 2. 408 条逐样本差异

完整逐样本文件由 `tools/phase2e/analyze.py` 生成：

- `per-sample-408.csv`：408 条空上下文记录，含两版本状态、错误码、错误文本、规则、字段、context key 与 `transition`
- `transitions-408.csv`：76 条发生状态或错误码变化的记录
- `comparison-848.csv`：全部 848 条历史行（含 440 条候选上下文）的完整对照

本轮“新增成功、成功转失败、错误类型变化”的 10 条完整 ID 已列于第 1 节。其余差异均为错误码或错误文本变化，不改变 MATCH/DECODE/ENCODE/DIFF 类别。

## 3. 299 条去重统计

见第 1 节表格。去重后的状态转移为：

- 新增成功 2 条（221、222）
- 成功转失败 0 条
- 错误类型变化 7 条（120、126 折叠为 120 后重复；其余 145、146、184、185、405、406）
- 同类错误码变化 53 条
- 完全不变 237 条

## 4. Context Key 影响排名

跨 408 空上下文、440 历史候选上下文与诊断事件，共观测到 81 个 context key。空上下文中作为首个缺失键出现的有 28 个。同一 id 下仅允许新增一个键、且所有共有键的值与类型完全相同的有效单变量配对共 440 对（涉及 36 个 key、133 个样本 id；原 618 对中剔除 178 对）。408/299 空上下文基础统计与第 1 节一致，不受配对口径影响。以下按 PR #12 空上下文阻塞记录数排序，展示前 20：

| Context Key | 408 阻塞 | 299 去重阻塞 | 有效配对数 | 边际变化 | 转 MATCH | 操作 | 实际阶段 |
| --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| `procedure_is_5g_aka_authentication` | 55 | 46 | 100 | 53 | 1 | DECODE | POST_PARSE_PRESENCE |
| `eap_success_sent_as_part_of_eap_based_primary_authentication` | 35 | 13 | 4 | 4 | 0 | DECODE | POST_PARSE_PRESENCE |
| `network_provides_new_configured_nssai_for_current_plmn_or_snpn` | 26 | 19 | 4 | 2 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_transmits_protocol_data` | 17 | 16 | 0 | 0 | 0 | ENCODE | ENCODE_PRECHECK |
| `general_nas_level_mm_congestion_control_active` | 14 | 10 | 18 | 9 | 0 | DECODE | POST_PARSE_PRESENCE |
| `network_assigns_new_allowed_nssai` | 12 | 12 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `message_conveys_eap_failure` | 8 | 5 | 28 | 15 | 4 | DECODE | POST_PARSE_PRESENCE |
| `network_transmits_protocol_data` | 7 | 6 | 0 | 0 | 0 | ENCODE | ENCODE_PRECHECK |
| `ue_event_makes_ue_unavailable_for_period` | 7 | 5 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_indicates_error_with_mandatory_ie_in_release_command` | 7 | 6 | 0 | 0 | 0 | ENCODE | ENCODE_PRECHECK |
| `ue_needs_to_indicate_active_pdu_sessions_for_3gpp_access_over_non_3gpp_access` | 6 | 3 | 6 | 6 | 3 | ENCODE | ENCODE_PRECHECK |
| `ue_needs_to_send_uplink_small_data_sms_or_location_services_not_more_than_254_bytes` | 6 | 4 | 4 | 4 | 0 | DECODE | POST_PARSE_PRESENCE |
| `service_accept_sent_to_ue_registered_for_emergency_services` | 6 | 2 | 4 | 1 | 0 | DECODE | POST_PARSE_PRESENCE |
| `sender_is_wagf_acting_on_behalf_of_fn_rg` | 6 | 6 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_has_uplink_user_data_pending_to_be_sent` | 6 | 5 | 0 | 0 | 0 | ENCODE | ENCODE_PRECHECK |
| `external_dn_reauthentication_completed_unsuccessfully` | 5 | 5 | 4 | 2 | 0 | DECODE | POST_PARSE_PRESENCE |
| `network_performs_psa_relocation_for_ssc_mode_3` | 5 | 3 | 6 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_needs_to_indicate_requested_nssai` | 5 | 3 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_not_registered_for_onboarding_services_in_snpn` | 5 | 5 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |
| `ue_wishes_to_renegotiate_ip_header_compression` | 5 | 4 | 0 | 0 | 0 | DECODE | POST_PARSE_PRESENCE |

按 PR #12 边际变化与转 MATCH 排序（15 个发生边际变化的 key；表按转 MATCH 降序、边际变化降序）：

| Context Key | 有效配对数 | 边际变化 | 转 MATCH |
| --- | ---: | ---: | ---: |
| `message_conveys_eap_failure` | 28 | 15 | 4 |
| `ue_needs_to_indicate_active_pdu_sessions_for_3gpp_access_over_non_3gpp_access` | 6 | 6 | 3 |
| `eap_request_received_in_related_authentication_request` | 4 | 4 | 2 |
| `procedure_is_5g_aka_authentication` | 100 | 53 | 1 |
| `amf_received_eap_success_message_from_ausf` | 2 | 2 | 1 |
| `general_nas_level_mm_congestion_control_active` | 18 | 9 | 0 |
| `congestion_control_for_control_plane_user_data_active` | 14 | 4 | 0 |
| `eap_success_sent_as_part_of_eap_based_primary_authentication` | 4 | 4 | 0 |
| `ue_needs_to_send_uplink_small_data_sms_or_location_services_not_more_than_254_bytes` | 4 | 4 | 0 |
| `ue_supports_control_plane_ciot_5gs_optimizations` | 14 | 4 | 0 |
| `eap_message_contains_eap_success` | 12 | 3 | 0 |
| `external_dn_reauthentication_completed_unsuccessfully` | 4 | 2 | 0 |
| `network_provides_new_configured_nssai_for_current_plmn_or_snpn` | 4 | 2 | 0 |
| `ue_not_registering_or_registered_for_onboarding_sn` | 4 | 2 | 0 |
| `service_accept_sent_to_ue_registered_for_emergency_services` | 4 | 1 | 0 |

表中“边际变化”为同一有效配对中 PR #12 状态或错误码发生变化的对数，“转 MATCH”为较大的上下文变为 MATCH 的对数；二者只用于诊断，不作为协议正确性的证明，也不根据 MATCH 反向选择 context。PR #11 同口径下为 11 个 key 发生边际变化、共 104 对，转 MATCH 10 对；PR #12 为 15 个 key、115 对、11 对。空上下文统计独立于配对。

每个 key 的消息类型、规则 ID、字段、调用位置、Decode/Encode、wire 结构标志、语义标志与调用者依赖见 `context-keys.csv`；每一次 MISSING_CONTEXT 的完整栈和阶段见 `stage-events.csv`。

## 5. 结构性依赖与语义性依赖数量

### 运行时观测（848 条历史行）

| 路径 | 事件数 | 实际阶段 |
| --- | ---: | --- |
| 默认 Decode 失败 | 508 | 全部 `POST_PARSE_PRESENCE` |
| 默认 Encode 失败 | 77 | 全部 `ENCODE_PRECHECK` |
| 受控 tolerant validation 发现的缺失键 | 2010 | 全部 `POST_PARSE_PRESENCE` |

408 条空上下文的对应数量为：Decode 缺失上下文 206 条，Encode 缺失上下文 56 条；两者全部是后置 presence 语义校验或 Encode 前置校验。

### 静态观测（整个 Descriptor）

对 256 个 schema 中出现过的 context key 做静态分类：

- Top-level 条件 presence 语义：256
- Wire 结构解析依赖：0
- Length/Count 依赖：0
- Oneof/Discriminator 依赖：0
- Conditional Block 依赖：0
- 值结构/嵌套解析依赖：0

因此当前 Descriptor 中 256 个 context key 全部是 top-level 字段的条件 presence 规则；在本轮语料实际触发的 81 个 key 中，没有任何一个在解析阶段决定 wire 结构、长度、类型选择或 oneof 选择。所有缺失上下文都发生在消息解析完成后的协议语义校验，或 Encode 写出前的校验。

### 可判定性与调用方责任

81 个键的缺失事件只证明执行时需要查询上下文。独立来源样本为 0，逐键来源、报文可判定性和调用方责任均标记为 unknown。建议在来源确认前由调用方显式提供所需值。

不能根据“字段已经出现在报文里”来反推同一条件 key：字段是否出现在报文里正是该校验要判断的对象；EAP 相关 key 还需要 EAP 层语义，不能由 NAS 报文单独确定。

## 6. 受控实验结果

实验入口 `DecodePhase2EResearch` 只在 `-tags phase2ediag` 下存在：

1. 用正式解析器完成 wire 解析；
2. 再做一次 tolerant 的后置语义校验：缺上下文记录为“未完成”，不当作通过；
3. 结构条件、长度/Count、oneof、必需检查、Consistency（互斥/序列配对）等其他校验仍保持失败语义；
4. 返回结果显式携带 `wire_complete`、`validation_complete`、`recoverable`、`other_error`；产生可返回 ProtoBuf 时，`validation_complete=false`。

| 指标 | 408 原始 | 299 去重 |
| --- | ---: | ---: |
| 实验前正式 Decode 成功 | 104 | 69 |
| Wire 结构已解析完成（可构造 ProtoBuf） | 369 | 263 |
| 仅因后置缺上下文而失败，可带诊断返回完整 ProtoBuf | 194 | 136 |
| 返回完整 ProtoBuf 的总数（104+194 / 69+136） | 298 | 205 |
| 其中验证通过 | 104 | 69 |
| 其中验证未完成 | 194 | 136 |
| 仍无法确定 wire 结构 | 39 | 36 |
| 其他语义校验失败（非缺上下文） | 71 | 58 |

所有 194 / 136 条可返回消息都保留了明确的未完成校验诊断；没有任何一条被标记为验证通过。实验没有改变正式 `Decode` / `Encode` 的默认行为。

## 7. Codec 职责边界建议

1. **解析与协议语义校验分离**：Codec 应能交付“wire 已解析的完整 ProtoBuf + 未完成校验状态”，而不是把后置 presence 校验的缺上下文等同于 wire 解码失败。建议在后续版本提供显式的 validation 结果对象或独立校验入口；本轮不改变正式 API/默认行为。
2. **Encode 继续 fail-closed**：缺上下文时不得写出任何字节，也不能用默认值猜测。Encode 的缺上下文仍是阻断错误。
3. **调用方拥有外部状态**：context key 是过程、UE、网络、安全或 EAP 层决策，应由调用方提供；Codec 不得从字段存在性反推。
4. **条件规则需要区分 presence 语义**：Schema 当前把 “may be included only when” 的一向包含条件和 “shall be present when” 的双向 presence 条件都当作同一条件规则执行，导致真实样本被报 `MISSING_MANDATORY`。
5. **诊断必须带阶段**：未来若扩展公共诊断 API，至少应返回 context key、rule id、message type、field、operation 与实际阶段（wire/block/oneof/length/post-parse/encode-precheck），并区分结构性缺失与语义性缺失。
6. **Schema 不得用字段值反推自身 presence**：否则校验变成循环论证。该限制应在 context contract 中明确。

## 8. 必须修改 Schema 的最小问题清单

以下问题均由本轮实际执行或静态依赖追踪得到；本轮按要求未修改 ca-schemas。

| # | 问题 | 证据 | 最小修改 | 影响 |
| --- | --- | --- | --- | --- |
| 1 | 条件标量/位域使用隐式 presence，合法零值无法与“字段不存在”区分 | `FiveGsMobileIdentity` 的 `supi_format`、`eui64_spare_bits`、`odd_even_indication` 在 proto 中 `hasPresence=false`；真实样本 `type_of_identity=SUCI` 且 `supi_format=0` 时被报缺失 | 将这些条件标量/位域改为显式 presence（proto3 `optional`），或在 Codec 中单独保存 wire presence | 27 / 408，21 / 299 条 `MISSING_MANDATORY` |
| 2 | 条件规则未区分“仅可作为包含条件”和“条件成立必须存在” | 4 条规则摘要明确写 “May be included only when”，但引擎执行 `satisfied && !present → MISSING_MANDATORY`；共 29 / 24 条失败 | 在 binding/规则层增加 presence 语义（如 `NECESSARY_ONLY` 与 `BICONDITIONAL`），或拆分规则类型 | 29 / 408，24 / 299 |
| 3 | `R-DELEGATED-UNKNOWN-PACKET-FILTER-COMPONENT` 仍为 INCOMPLETE | `RequestedQosRules.authorized_qos_rules` / `requested_qos_rules` 的 delegated 结构未完成 | 补齐 delegated packet filter component 结构，或显式声明受影响消息不支持 | 16 / 408，14 / 299 |

不作为 Schema 缺陷、但属于 Codec 能力缺口的项：

- `R-PDU-ADDRESS-SMF-LINK-LOCAL-PLACEMENT`（placement rule kind）在当前引擎未实现，影响 2 / 408（2 / 299）条；这是引擎能力缺口，不是 Schema 必须修改项。
- 81 个键的来源需逐项核实，暂不依据缺失事件调整 Schema。

## 9. PR 地址、Commit 及 CI 结果

- 独立分支：`feat/phase2e-context-regression-20261223`，从 PR #12 head commit `802e674c72619917aac2c6e7f10312c1ccbd1c4d` 建立。
- Draft PR：<https://github.com/odango-chan/nas-codec/pull/13>，base 为 PR #12 分支 `feat/phase2d3-generic-codec-overnight-20261222`。
- 工具/诊断提交：`ab697a2cd50608ed50d253771b6aeacc65ad1cb7`。
- 该提交 CI：`test` 通过（1m39s），run <https://github.com/odango-chan/nas-codec/actions/runs/51220618356>。
- 成对统计口径修正提交：`0f24976e73122c02e3f1d74657bdf4ed44ed5195`。
- 该提交 CI：`test` 通过（1m27s），run <https://github.com/odango-chan/nas-codec/actions/runs/51222668196>。
- 本报告提交为文档提交；最终 head commit 与 CI 状态以 PR #13 当前 checks 为准。

### 复现命令

```bash
python tools/phase2e/replay.py \
  --repo /path/to/nas-codec \
  --samples-dir /path/to/external-corpus \
  --descriptor /path/to/nas_schema.descriptor.pb \
  --out phase2e-results

python tools/phase2e/analyze.py --results phase2e-results

go run -tags phase2ediag ./tools/phase2e/diag \
  -descriptor /path/to/nas_schema.descriptor.pb \
  -samples /path/to/external-corpus/samples.csv \
  -contexts /path/to/external-corpus/contexts.csv \
  -mode all > phase2e-results/diag_all.jsonl

python tools/phase2e/analyze.py --results phase2e-results --diag phase2e-results/diag_all.jsonl
```

样本和描述符仍为外部输入；加载器按 `tools/phase2e/manifest.json` 校验 SHA-256。样本未提交仓库，原因是 hzane 来源的正式分发许可尚未确定。

[![](https://img.shields.io/badge/powered_by-dsh-4D6BFE?style=flat-square&logo=deepseek&logoColor=white)](https://github.com/deepseek-ai/deepseek-harness)
