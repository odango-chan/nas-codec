# Phase 2-F.3 条件字段存在性

基线 65a75d21088a5dae3318d84806f5fe8dc0c81a9a。新契约来自
[ca-schemas #47](https://github.com/odango-chan/ca-schemas/pull/47)
的 ad73f803570c698a65934d2c25d7121a9e5bf903，Schema 2.4.0。
引擎仅接受 Registry 7。6 已供 NewNAS 示例使用。不得将本次结果
视为对全部规则原始条款的独立确认。

绑定值 1 表示字段存在才检查条件，2 表示字段缺失才检查条件，3 双向检查，4 为建议性约束，不要求上下文，不影响独立检查。
489 个绑定分别为 76、206、206、1 个。结构条件仍求值。Encode 与 Decode
方向独立选择绑定。已根据 24.501 8.3.8.4 的规则摘录修正旧向量中
误将可选 re-attempt indicator 判为必选的断言，要求严格字节回编。

## 对照结果

A 使用旧引擎和旧描述符，B 使用新引擎和新描述符。C、D 交叉加载均被拒绝。
E 在隔离副本中将新描述符全部绑定恢复为双向，848 行驱动结果与 A 一致。

|范围|Parse|Validate|MATCH|Decode 失败|Encode 失败|Validate 缺上下文|
|---|---:|---:|---:|---:|---:|---:|
|408|369|112→185|52→93|296→223|60→92|224→180|
|299|263|75→135|25→57|224→164|50→78|160→124|
|848|803|151→276|63→141|697→572|88→135|508→486|

未发现 MATCH 丢失、Parse 成败变化或 DIFF。原 29 条 Validate 缺必选字段
分别来自 DL NAS Transport back-off timer 22、UL NAS Transport path switching
4、PDU Session Modification Reject re-attempt 2、PDU Session Establishment Reject
back-off timer 1。新结果为 3 MATCH、25 Encode 失败、1 Decode 失败。
去重 24 条分别为 2、21、1。408 条中 45 条摆脱 Validate 首错缺上下文，
另新增 1 条。Encode 仍有 90 条缺上下文和 2 条缺必选字段。

## 复现

在两版 checkout 分别执行 go build -o /path/to/driver ./tools/phase2f2/driver，
指定不同输出路径。用 protoc 37.0 和 Python protobuf 7.37.1 在新仓库执行以下命令。
语料及输出仅保存在仓库外部。OLD_PB 和 NEW_PB 为两个固定版本的正式描述符。

```sh
protoc -I contracts --python_out="$TMPDIR" nascodec/v1/nas_options.proto
PYTHONPATH="$TMPDIR" python tools/phase2f3/replay.py "$CORPUS" "$OLD_DRIVER" "$NEW_DRIVER" "$OLD_PB" "$NEW_PB" "$OUT"
```
