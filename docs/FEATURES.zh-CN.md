# 可选功能、配置与操作说明

handyID 只有**一个公开编码格式：V1**。所有能力都是**可选 feature**，默认全部关闭，绝不会自动开启。

## 轻松启用 Enhanced：只需要 `enhanced=true`

Enhanced 只有一个明确的开关，在 V1 上即可轻松开启：

- Go：`handyid.NewWithOptions(seed, handyid.Options{Enhanced: true})`（或 `handyid.EnhancedOptions()`）
- JSON 配置：`{"enhanced":true}`
- CLI：`handyid encode -seed SEED -slot 1 -enhanced`
- Python：`FeatureGenerator(seed, enhanced=True)`；JS：`encodeWithFeatures(seed, 1, undefined, {enhanced: true})`；C/C++：settings `{"enhanced":true}`；Java/C#：`ENHANCED_SETTINGS` / `EnhancedSettings`

打开 `enhanced=true` 会自动启用 1 位 checksum 与整个最终 ID 不允许相邻相同字符的约束（默认总长度 4–16），不需要再单独启用其他开关，也不会隐式启用 Ed25519。默认仍是 `enhanced=false`（Basic V1）。

Seed 选择：需要不可预测性时，请使用高熵且保密的 Master Seed；如果没有保密需求，使用常用、好记的历史 Seed 也完全可以。无论哪种情况，编码都是确定性的。

## 可选 Cryptographic 模式（`cryptographic=true`）

Cryptographic 模式保留现有外部形式、alphabet、长度段、checksum、readability、Structured Seed 与签名行为，只替换槽位到合法 ID 的置换：

- 编码：`slot - 1` 作为 0-based 合法 ID 排名，`Rank_C` / `Unrank_C` 覆盖完整合法 ID 集合（含 checksum 与 readability 边界约束），用 NIST SP 800-38G FF1（AES-256，10 轮，radix=2，长度 `n = ceil(log2(N))`）在 `[0, 2^n-1]` 上做密钥化置换，再用 Cycle Walking 限制到 `[0, N-1]`。
- 解码：校验 length/alphabet/checksum/readability → `Rank_C` → FF1 逆置换的 Cycle Walking → 恢复 `slot = rank + 1`。
- 密钥：Structured Seed 的 128-bit Master Seed 经 HKDF-SHA-256 派生 32 字节 AES-256 key；salt=`handyid-cryptographic-prp-v1`，info=`handyid-v1-ff1-cyclewalk-v1` + `0x00` + canonical Structured Seed config 的 SHA-256；固定 tweak=`handyid-v1-cryptographic-prp:ff1-cyclewalk-v1`。不复用编码 seed 或 Ed25519 私钥。
- 要求：必须使用高熵 Structured Seed（`GenerateStructuredSeed` / `StructureSeed` 提供 128-bit Master Seed）；普通 legacy seed、`MigrateLegacySeed` 迁移 seed 显式返回 `cryptographic_seed_required`。
- 最小域：按 NIST SP 800-38G Rev.1 2pd（public draft）要求 `2^n >= 1,000,000`，否则显式返回 `cryptographic_domain`。默认 Basic 4–12 的 `N = 4,311,578,947,360,000`，`n = 52`；Enhanced 4–16 的 `n = 64`；仅 4 字符的 160,000 域会被拒绝。不满足时不静默回退到原置换。
- 容量不变：Cryptographic 只改变置换，不改变 `TotalSlots` / `CapacityForOptions*`；但输出长度不再是短 ID 优先：槽位在整个合法 ID 排名域上置换，因此 ID 可能使用任意允许长度，且以配置的最大长度为主（默认 4–12 时约 95% 的排名位于 12 字符段）；可与 checksum、readability、Enhanced、candidate correction、Ed25519 独立组合。Structured Seed 的 `features.cryptographic` 为 `{"enabled":true,"suite":"ff1-cyclewalk-v1"}`，关闭时字段完全省略以保持旧 seed canonical bytes 不变；未知 suite 返回 `unsupported_cryptographic_suite`。
- API：Go `Options{Cryptographic:true}` / `handyid.CryptographicOptions()`、`Format.Cryptographic*`；JSON settings `{"cryptographic":true}`；CLI `-cryptographic`；Python `cryptographic=True`；JS `{ cryptographic: true }`；C/C++/Java/C# settings JSON / `CRYPTOGRAPHIC_SETTINGS` / `CryptographicSettings`。Profile JSON 增加可选 `"cryptographic": true`（此时 `seed` 必须是 Structured Seed 字符串）。
- 示例：Go 先用 `handyid.GenerateStructuredSeed(handyid.Options{Cryptographic:true})`（或 `StructureSeed`）生成 Structured Seed，再用 `NewWithOptions(structuredString, handyid.Options{})` 或 `structured.Generator()`；CLI `handyid seed generate -cryptographic`，随后 `handyid encode -structured-seed <seed> -slot 42`。
- 安全边界与令牌用途：FF1 是标准密码学 primitive，Cycle Walking/Rank/Unrank 组合与完整 HandyID 构造不是 NIST 认证。使用高熵 Structured Seed 且域足够大时，ID 是密钥化伪随机标识符，可在应用自行实现授权、过期/撤销、重放防护、传输安全与密钥轮换的前提下用作令牌类不透明标识符。PRP 不扩大 ID 域（短 ID 仍弱或可枚举）、不保护已观察映射、不阻止选定槽位查询、是确定性的（没有每令牌随机性），Seed/密钥泄露则全部映射暴露；ID 仍需独立授权，不能替代密码哈希、MAC、签名或凭据存储。既有 golden vectors 不变。

## 用户配置

| 配置 | 启用方式 | 默认总长度 | Checksum | 相邻字符限制 |
|---|---|---|---|---|
| Basic | 零值 `Options{}`（默认） | 4–12 | 关闭 | 关闭 |
| Enhanced | `Options{Enhanced:true}` / `-enhanced` / `{"enhanced":true}` | 4–16 | 开启（1 位） | 整个最终 ID（含 checksum 边界）不允许相邻相同字符 |
| Custom | 显式配置各 feature | 默认 4–12 | 按配置 | 按配置 |

Enhanced 是 V1 上的固定预设，等价于 checksum v1 + Readability（`max_consecutive_same=1, check_checksum_boundary=true`）。矛盾配置（禁用 checksum、允许重复、min<2、max>16）显式返回 `invalid_enhanced_profile` / `invalid_length`。Enhanced 不会隐式启用 Ed25519。Go 的 `EnhancedOptions()` 返回 profile 标记 `Options{Enhanced: true}`，`Checksum`、`Readability`、`CandidateCorrection` 与 `Signature` 等指针子字段均为 nil，`Cryptographic` 为 false；选项解析会将该标记展开为固定 Enhanced 配置。不要原地修改返回值内的子字段；需要自定义 feature 时请显式构造 `Options` 字段（或复制后再设置）。

容量（默认 20 字符 alphabet）：

- 原 V1 4–12 总长：`4,311,578,947,360,000`
- Checksum 4–12 总长（数据 3–11 位）：`215,578,947,368,000`
- Checksum 对齐 `MinLength=5, MaxLength=13`（数据 4–12 位）：`4,311,578,947,360,000`
- Checksum 4–16 总长：`34,492,631,578,947,368,000`
- 仅 Readability（`max_consecutive_same=1`、不开 checksum）4–12 总长：`2,459,238,798,954,780`
- Enhanced 4–12 总长：`122,961,936,936,618`
- Enhanced 4–16 总长（默认，checksum + 禁止相邻相同）：`16,024,522,975,128,986,079`

### 短 ID 示例（`seed = "42"`，slot `1`）

| 配置 | CLI 参数 | 短 ID | 组成 |
| --- | --- | --- | --- |
| Basic（默认） | （无） | `y4PR` | `unid` `y4PR` |
| Checksum，默认长度 4–12 | `-checksum` | `43Ra` | `unid` `43R` + checksum `a` |
| Checksum 与 4 位 unid 对齐 | `-checksum -min-length 5 -max-length 13` | `y4PRf` | `unid` `y4PR` + checksum `f` |
| Enhanced | `-enhanced` | `r4JF` | 3 位数据 + checksum |
| 仅 Readability，禁止相邻相同 | `-readability -max-consecutive-same 1` | `3FfH` | `unid` `3FfH` |

下面的 `handyid` 是 CLI 可执行文件（WASI 版本使用相同参数），输出为 JSON：

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}
handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}
handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}
handyid encode -seed 42 -slot 1 -readability -max-consecutive-same 1
# {"code":"3FfH","ok":true}
handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code r4JF -enhanced
# {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code TTTT -readability -max-consecutive-same 1
# {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}
```

相邻字符规则会拒绝 `TTTT`：虽然每个字符都在 alphabet 内且长度合法，但违反规则。对应的 Go API 输出：

```go
gBasic := handyid.New("42")
code, _ := gBasic.EncodeSlot(1)
fmt.Println(code) // "y4PR" (string)

gChecksum, _ := handyid.NewWithOptions("42", handyid.Options{
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gChecksum.EncodeSlot(1)
fmt.Println(code) // "43Ra" (string)

gAligned, _ := handyid.NewWithOptions("42", handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gAligned.EncodeSlot(1)
fmt.Println(code) // "y4PRf" (string)

gEnhanced, _ := handyid.NewWithOptions("42", handyid.Options{Enhanced: true})
code, _ = gEnhanced.EncodeSlot(1)
fmt.Println(code) // "r4JF" (string)

gReadable, _ := handyid.NewWithOptions("42", handyid.Options{
	Readability: &handyid.ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
})
code, _ = gReadable.EncodeSlot(1)
fmt.Println(code) // "3FfH" (string)
```

### 相邻字符限制对容量 / 槽位消耗的影响

启用相邻相同字符检测（Enhanced 或 readability `max_consecutive_same=1`）后，每个长度的合法 ID 数量都会减少：

| 总长度 | 原 V1 段（`20^length`） | Enhanced 段（1 位 checksum + 禁止相邻相同） |
| --- | --- | --- |
| 4 | `160,000` | `6,840` |
| 5 | `3,200,000` | `130,321` |
| 12 | `4,096,000,000,000,000` | `116,490,256,415,280` |

在 base 20 下，无相邻相同字符的数据串每增加一位约增长 19 倍（不是 20 倍；checksum 过滤前为 `20 * 19^(n-1)`），并且 checksum 还必须与相邻字符不同。启用 checksum 后，配置的总长度中有 1 位保留给 checksum（例如 Enhanced 总长度 4 只有 3 位数据）。因此每个长度段会更快填满（“消耗”）并更早进入更长长度；同一长度范围内的总容量大幅减少。Enhanced 默认 4–16 的总容量 `16,024,522,975,128,986,079` 大于原 V1 4–12 的 `4,311,578,947,360,000`，仅仅是因为 Enhanced 默认最大总长度为 16 而不是 12；如果同样限制在 4–12，Enhanced 只有 `122,961,936,936,618` 个合法 ID。

```go
plain, _ := handyid.CapacityForOptions(handyid.Options{})
fmt.Println(plain) // 4311578947360000 (int64)

checksumCap, _ := handyid.CapacityForOptions(handyid.Options{
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
fmt.Println(checksumCap) // 215578947368000 (int64)

readableCap, _ := handyid.CapacityForOptions(handyid.Options{
	Readability: &handyid.ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
})
fmt.Println(readableCap) // 2459238798954780 (int64)

enhancedCap, _ := handyid.CapacityForOptionsBig(handyid.Options{Enhanced: true})
fmt.Println(enhancedCap) // 16024522975128986079 (*big.Int)

enhanced12Cap, _ := handyid.CapacityForOptionsBig(handyid.Options{
	Enhanced: true, MinLength: 4, MaxLength: 12,
})
fmt.Println(enhanced12Cap) // 122961936936618 (*big.Int)
```

## 超过 int64 的容量表示：两个 int64 拼装

容量 API 的输入与输出：

- **输入**：alphabet（空字符串 / `NULL` 选择 `BaseAlphabet`）、`min_length`/`max_length`（`0` 表示默认 `4`/`12`），以及 feature 配置。Go 使用 `Options{Alphabet, MinLength, MaxLength, Checksum, Readability, Enhanced, Signature, Cryptographic}`；C ABI 使用 `alphabet`、`min_length`、`max_length` 与 `settings_json`（与 encode/decode 相同的 feature 配置 JSON）：`handyid_capacity_for_options(alphabet, min_length, max_length, settings_json, &total)` / `handyid_capacity_for_options_128(alphabet, min_length, max_length, settings_json, &high, &low)`。
- **输出**：状态 + 容量。只返回 int64 的 API 返回单个 `int64`（放不下时返回 `ErrCapacityOverflow` / `capacity_overflow`）。`*_128` API 返回两个**有符号 int64** 半段 `High` 与 `Low`（Go `Int128{High, Low}`；C `long long* high_out, long long* low_out`；C++ `handyid::Int128{high, low}`；Java `long[]{high, low}`；C# `HandyId.Int128(High, Low)`）。

容量不超过 int64 时 `High == 0` 且 `Low >= 0`（`FitsInt64()` 为 true，应使用单个 int64 API）。超过 int64 时 `Low` 虽然是有符号 int64，但必须按无符号 64 位二进制补码解释：

`value = High * 2^64 + uint64(Low)`

高层绑定直接返回还原后的单个值：Python `capacity_for_options(...)` / `FeatureGenerator.total_slots()` 返回 Python `int`；JS `capacityForOptions(...)` 返回 `BigInt`。也可以从 `(high, low)` 手动还原：

- Python：`(high << 64) + (low & ((1 << 64) - 1))`
- JS：`(BigInt(high) << 64n) + BigInt.asUintN(64, BigInt(low))`
- Go：

```go
value := new(big.Int).SetInt64(high)
value.Lsh(value, 64)
value.Add(value, new(big.Int).SetUint64(uint64(low)))
```

真实输出（默认 alphabet，与 seed 无关）：

| 配置 | High | Low | `FitsInt64()` | 还原后的容量 |
| --- | ---: | ---: | --- | ---: |
| Basic 4–12 | `0` | `4311578947360000` | true | `4311578947360000` |
| Checksum 4–12 | `0` | `215578947368000` | true | `215578947368000` |
| Enhanced 4–16 | `0` | `-2422221098580565537` | false | `16024522975128986079` |
| Checksum 4–16 | `1` | `-2400856568471735232` | false | `34492631578947368000` |

`High == 0` 且 `Low` 为负数时，容量仍然超过 int64，因为 `uint64(Low)` 很大。暂时最多接受两个 int64（非负范围 `0..2^127-1`）；超过则返回 `capacity_overflow` / `ErrCapacityOverflow`。API：

- Go：`Int128{High, Low}`、`CapacityForOptions128`、`CapacityForOptionsBig`；`Int128` 辅助方法 `Big() *big.Int`、`String() string`、`FitsInt64() bool`、`Int64() int64`。`CapacityForOptions` 超出 int64 返回 `ErrCapacityOverflow`。
- C：int64 使用 `handyid_capacity_for_options(... long long* total_out)`；两个 int64 使用 `handyid_capacity_for_options_128(... long long* high_out, long long* low_out)`。
- Python：`capacity_for_options(...)` 与 `FeatureGenerator.total_slots()` 返回由两段还原的 Python `int`。
- JS：`capacityForOptions(...)` 返回由两段还原的 `BigInt`。
- C++：`capacityForOptions128(...)` 返回 `handyid::Int128{high, low}`（`capacityForOptions` 仍只返回 int64）。
- Java：`capacityForOptions128(...)` 返回 `long[] {high, low}`（现有 `capacityForOptions` 仍只返回 int64）。
- C#：`CapacityForOptions128(...)` 返回 `HandyId.Int128(High, Low)`，带 `FitsInt64`、`ToBigInteger()`、`ToString()`（现有 `CapacityForOptions` 仍只返回 int64）。

### Format 溢出、宽度段与 Profile 常量（Go）

Profile 常量：`BasicMinLength = 4`、`BasicMaxLength = 12`、`BasicTotalSlots = 4311578947360000`、`EnhancedMinLength = 4`、`EnhancedMaxLength = 16`；`SeedKindInvalid = "invalid"`。`BasicMinLength`、`BasicMaxLength`、`BasicTotalSlots`、`EnhancedMinLength`、`EnhancedMaxLength` 与 `SeedKindInvalid` 均为编译期常量；`BasicTotalSlots` 是等于 `TotalSlots` 的 `int64` 常量（测试保证相等）。

容量超过 `int64` 时 `Format.TotalSlots` 为兼容仍保持 `0`；`Format.TotalSlotsText` 保存精确十进制值。对容量可能溢出的格式，`Generator.TotalSlots()` 同样返回 `0`（例如 Enhanced 4–16 返回 `0`）；请改用 `TotalSlotsBig()`、`MaxInt64Slot()` 与 `SlotFitsInt64()`。同时使用 `Format.TotalSlotsOverflowsInt64() bool` 与 `Format.TotalSlotsBig() (*big.Int, error)`，不要只读 `TotalSlots`。`Generator` 上使用 `TotalSlotsBig() *big.Int`、`TotalSlotsOverflowsInt64() bool`、`MaxInt64Slot() int64`（`min(total, math.MaxInt64)`）与 `SlotFitsInt64(*big.Int) bool`（为正、不超过容量且可用 int64 表示）。Basic 格式容量始终能放入 `int64`，`TotalSlots` 精确。已验证：Basic `FormatV1()` 的 `TotalSlots = 4311578947360000`，`TotalSlotsText` 为空，`TotalSlotsOverflowsInt64() == false`；Enhanced 4–16 的 `TotalSlots = 0`、`TotalSlotsText = "16024522975128986079"`、`TotalSlotsOverflowsInt64() == true`、`TotalSlotsBig() = 16024522975128986079`；Checksum 4–16 的 `TotalSlotsText = "34492631578947368000"`。

宽度段 API：`WidthSegment{Width int; Capacity, FirstSlot, LastSlot *big.Int}`、包级 `WidthSegments(options)`、`CapacityAtWidth(options, width)`、`CapacityAtWidthInt64(options, width)`，以及 `Generator.WidthSegments()`、`CapacityAtWidth(width)`、`FirstSlotForWidth(width)`、`SlotWidth(slot)`、`SlotWidthBig(slot)`、`WidthRange(width)`。宽度超出配置范围返回包装 `ErrInvalidLength` 的错误；`FirstSlotForWidth`/`SlotWidth`/`SlotWidthBig` 在 Cryptographic 模式返回 `ErrSequentialSlotOrderUnavailable`，`SlotWidthBig` 对 nil/非正/越界 slot 返回 `ErrExhausted`（`SlotWidth` 委托给 `SlotWidthBig`）。`Width` 是配置的**总 ID 长度，包含 checksum，不包含任何生产者签名 tag**（tag 附加在核心之后）。`FirstSlot`/`LastSlot` 为闭区间 1-based 累积边界，在 Cryptographic 模式下为 `nil`（`Capacity` 仍精确）。溢出安全的 int64 便捷辅助：`WidthSegment.CapacityInt64()`、`FirstSlotInt64()`、`LastSlotInt64()` 返回 `(int64, bool)` 且 nil 安全（nil receiver 或超出 `int64` 时 ok 为 false）；`Generator.WidthRange(width)` 返回 `(firstSlot, lastSlot int64, ok bool)`，对 nil generator、越界宽度、Cryptographic 模式或任一界限无法放入 `int64` 时 `ok` 为 false（最后一段可能 `FirstSlotInt64` 为 true 而 `LastSlotInt64` 为 false；例如 Enhanced 宽度 16 首槽 `843395946148059520` 可放入，而末槽 `16024522975128986079` 不可）；`CapacityAtWidthInt64` 在宽度容量超出 `int64` 时返回包装 `ErrCapacityOverflow` 的错误。`WidthSegments` 每次调用都会重新计算新的 `big.Int`；在热路径上请缓存结果。已验证 Enhanced 4–16：宽度 4 容量 `6840`（`1..6840`）、宽度 5 `130321`（`6841..137161`）、宽度 6 `2476440`（`137162..2613601`）、宽度 12 `116490256415280`（`6471680521339..122961936936618`）；4–16 总计 `16024522975128986079`，4–12 总计 `122961936936618`。已验证辅助：Enhanced 宽度 4 `CapacityInt64() == (6840, true)`、`FirstSlotInt64() == (1, true)`、`LastSlotInt64() == (6840, true)`；`WidthRange(4) == (1, 6840, true)`；`WidthRange(12) == (6471680521339, 122961936936618, true)`；`WidthRange(3)` `ok == false`；Cryptographic 模式 `WidthRange(4)` `ok == false`；`CapacityAtWidthInt64(EnhancedOptions(), 16)` 包装 `ErrCapacityOverflow`；`CapacityAtWidthInt64(EnhancedOptions(), 3)` 包装 `ErrInvalidLength`。其他已验证宽度 4 容量：Checksum 4–12 `8000`、仅 readability `maxConsecutiveSame=1` `137180`、Basic `160000`（Basic 宽度 5 `3200000`）。可运行示例见 `docs/GO-API.md`。

## Checksum（也是 Enhanced 的一部分）

- 仅支持 20 字符 alphabet，其他基数返回 `unsupported_checksum_base`。
- 版本 1：Damm 风格校验字符，固定 20×20 totally anti-symmetric quasigroup（order 4 × order 5 构造，行列均为排列、对角为 0、`Q[Q[c][x]][y] != Q[Q[c][y]][x]` 全部穷举验证）。
- 初始状态绑定总长度：`totalLength % 20`。
- 符号索引按配置的原始 alphabet 顺序（不是 seed shuffle 顺序），checksum 与 seed 无关；checksum 无法检测错误 seed，拒绝跨 seed 编码请使用按组件隔离的短生产者签名（见下文）或 Ed25519 签名 Structured Seed 验证结构化 seed 来源。
- 数据宽度 = 总长度 − 1；解码先验证 checksum 再逆映射。
- 可检测所有单字符替换与相邻交换（含 data/checksum 边界）；双字符错误不保证检测（4 位穷举实测漏检率 5.2632%）。checksum 不是加密/认证/seed 验证/数据库存在性证明。

JSON 配置：`{"checksum":{"enabled":true,"version":1}}`。

## Readability 优化

配置：`ReadabilityOptions` / JSON `{"readability":{"enabled":true,"max_consecutive_same":2,"max_total_occurrences_per_character":0,"forbidden_patterns":["RRR"],"check_checksum_boundary":false}}`。

所有 readability 检查都作用于**完整的最终生成 ID**（启用 checksum 时为数据字符加末尾校验字符），而不仅是数据段。未启用 checksum 时最终 ID 就是数据段。

- `max_consecutive_same`：整个最终 ID 中连续相同字符的上限；0 表示默认 2（禁止 `RRR`，允许 `RR`）；设为 1 即禁止整个最终 ID 中任意相邻相同字符，包括 data/checksum 边界。
- `max_total_occurrences_per_character`：整个最终 ID 中单字符最大总出现次数，包含校验字符（0 不限）。
- `forbidden_patterns`：整个最终 ID 中禁止出现的子串，包括在末尾或跨 data/checksum 边界由校验字符补全的模式；字符必须在 alphabet 内；规范化时排序去重。
- `check_checksum_boundary`：为兼容保留（未启用 checksum 时显式设为 true 会报错）。只要同时启用 checksum 与 readability，所有 readability 检查都会自动覆盖校验字符，因此省略该字段或设为 false 不会削弱整个最终 ID 的约束。Enhanced 设置 `max_consecutive_same=1`，同样覆盖整个最终 ID。
- 实现：确定性 rank/unrank 受限编码，作用域是**合法最终 ID 空间**（有限状态 DP / Aho-Corasick + 合法 rank 的 affine 置换）。违反任意规则的候选（data/checksum 边界相邻重复、校验字符补全禁用模式、校验字符使单字符次数超限）会在确定性枚举中被跳过，但合法最终 ID 被压缩为连续 rank，映射仍是双射：`decode(encode(slot)) == slot`，不需要数据库，也不需要重试循环；不使用拒绝采样，不做事后字符替换。容量按每个长度段合法字符串数量精确累加；某段容量为 0 返回 `readability_capacity`；超出容量的 slot 返回 `exhausted`。当约束为 `max_occurrences` + 无 pattern + 无 checksum 边界时使用对称压缩 DP；其他组合使用通用状态 DP。Cryptographic 模式在同一个合法 ID 集合上置换 rank；Ed25519 签名只附加在 Structured Seed 上，不改变或追加到 ID，因此启用签名时生成的 ID 依然满足全部 readability 规则。

说明：`ValidateChecksum` 只校验 checksum 格式与校验位（不需要 Seed，不应用 readability 规则）；`ValidateCode` 会校验所有已启用的格式规则（含 readability）。

校验辅助（Go）：`ValidateEnhancedCode(code)` / `ValidEnhancedCode(code)` 无需 seed 即可校验固定 Enhanced 配置（等价于 `ValidateCode(code, EnhancedOptions())`），且**不**去除首尾空白；`ValidateEnhancedCodeNormalized(code)` / `ValidEnhancedCodeNormalized(code)` 先用 `Normalize` 去除首尾空白再校验。`ValidateCodeNormalized(code, options)` / `ValidCodeNormalized(code, options)` 同理先 trim 再调用 `ValidateCode`。`Normalize`/`strings.TrimSpace` 语义会去除 U+0085 但不去除 U+FEFF（JavaScript `trim()` 不同）。校验按固定顺序执行并在首个失败处停止：length → character → checksum → readability。`ValidateChecksum` 只校验 checksum 格式与校验位（不需要 seed、不应用 readability），长度/字符/校验位失败返回 `*CodeError`（checksum 未启用等配置错误仍为普通哨兵错误）。解码/校验路径（`DecodeSlot`、`ValidateCode`、`ValidateChecksum`、`ValidateEnhancedCode` 等）的无效代码错误为 `*CodeError`，带 `Kind`（`CodeErrorKindLength`、`CodeErrorKindCharacter`、`CodeErrorKindChecksum`、`CodeErrorKindReadability`、`CodeErrorKindExhausted`）、`Position`（character/readability 错误的 1-based 字节位置）、`Character`（原始字节）、`CharacterRune`（`Position` 处按 UTF-8 解码的 rune；不可用或非法 UTF-8 时为 0；例如 `"éabc"` 报告 `Position` 1、`Character` `0xC3`、`CharacterRune` `'é'`，旧错误文本显示 `'Ã'`）、`AllowedAlphabet`、`MinLength`、`MaxLength`、`ChecksumVersion`；readability 违规同样填充 `Position`/`Character`/`CharacterRune`（Enhanced `"3337"` 报告 `Kind` readability、`Position` 2、`Character` `'3'`、`CharacterRune` `'3'`）。保留旧错误文本与 `errors.Is` 哨兵匹配（含 `ErrInvalidCode`），CLI 错误分类不变。编码路径的越界错误（`EncodeSlot`、`EncodeSlotBig`、`SignSlot`/`SignSlotBig`、`Encode`、`EncodeWithAlphabet`、`EncodeWithOptions`）同样为 `*CodeError` 且 `Kind` 为 `CodeErrorKindExhausted`，保留旧文本 `handyid: identifier slot space exhausted`，`errors.Is` 匹配 `ErrExhausted`，但**不**匹配 `ErrInvalidCode`（解码路径的 exhausted 错误仍同时匹配两者）。已验证示例：`ValidateEnhancedCode("r4JF")` 合法；`ValidateEnhancedCode("3337")` 返回 `handyid: readability constraint violated: character '3' repeats more than 1 times consecutively`；`ValidEnhancedCode("3337")` 为 false；`ValidEnhancedCodeNormalized(" r4JF ")` 为 true。完整决策表与 `CodeError` 示例见 `docs/GO-API.md`。

### 使用 Structured Seed 解码（功能已内嵌）

Structured Seed 记录了完整配置（`alphabet`、`min_length`、`max_length` 以及启用的 `features`，例如 `readability` 或生产者签名布局）。使用 `-structured-seed` 时**不要**再重复传这些 feature/alphabet/length 参数：`encode`/`decode`/`validate` 会从 seed 中读取。CLI 拒绝将 `-structured-seed` 与 `-seed` 或任何显式配置参数组合——`-seed`、`-alphabet`、`-min-length`、`-max-length`、`-checksum`、`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、`-check-checksum-boundary`、`-candidate-correction`、`-profile-file`、`-key-id`、`-producer-signature-length`、`-producer-signature-placement`——错误为 `usage`：`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`。通过 `-seed` 传入结构化 seed 时与这些参数组合也会被拒绝（`usage`：`a structured -seed cannot be combined with explicit feature/alphabet/length flags`）。在 `encode`/`decode`/`validate` 中，即使 `-checksum-version` 或 `-producer-signature-length/-producer-signature-placement` 缺少前置参数，也会先报告上述冲突；`suggest-corrections` 使用较短消息 `-structured-seed cannot be combined with explicit feature/alphabet/length flags`（且缺少 `-checksum` 时仍先报告 `-checksum-version requires -checksum`）。`-producer-key`、`-signature-public-key`、`-allow-unverified-signature` 仍可与结构化 seed 一起使用；生产者签名 key 在 encode/decode/validate 时提供，布局来自 seed（`validate` 会校验已签名的结构化 seed ID 并返回 `signature_ok`/`tag`）。

```bash
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(handyid seed generate -seed "$MASTER" -readability -max-consecutive-same 1 | jq -r .structured_seed)
handyid encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"hRtf","ok":true}
handyid decode -structured-seed "$STRUCTURED" -code hRtf
# {"code":"hRtf","ok":true,"slot":1,"slot_text":"1"}
handyid decode -structured-seed "$STRUCTURED" -code TTTT
# {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}
handyid decode -structured-seed "$STRUCTURED" -code hRtf -readability -max-consecutive-same 1
# {"ok":false,"error":"usage","message":"-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags"}
```

对于 legacy seed（如 `-seed 42`），解码仍必须传入匹配的参数（`handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13` 或 `handyid decode -seed 42 -code TTTT -readability -max-consecutive-same 1`）；Structured Seed 路径不需要重复传这些参数。

## 候选纠错建议（仅显式调用）

`SuggestCorrections(input, CorrectionOptions)` / CLI `suggest-corrections`。不会在 Encode/Decode 内自动执行，不修改输入，不自动选择歧义候选。

候选来源：单字符替换、相邻交换、可选非相邻交换（单独标记为 heuristic）、仅在 `ExpectedLength` 明确给出相邻合法长度时做单字符插入/删除。所有候选必须满足长度、alphabet 及已启用的 checksum/readability 规则；去重并按确定性规则排序。状态：`VALID`、`UNIQUE_CANDIDATE`、`MULTIPLE_CANDIDATES`、`NO_CANDIDATE`、`INVALID_LENGTH`、`INVALID_CHARACTER`。未启用 checksum 时 `checksum_validated=false`。单个校验字符不等于保证唯一纠错。

## 本地 Seed Profile

JSON 结构（`schema_version` 可省略，当前为 1；未知字段向后兼容忽略）：

```json
{
  "schema_version": 1,
  "active_key_id": "K002",
  "profiles": [
    {"key_id":"K001","format_version":1,"seed":"old-seed","min_length":4,"max_length":12},
    {"key_id":"K002","format_version":1,"seed":"new-seed",
     "checksum":{"enabled":true,"version":1},
     "readability":{"enabled":true,"max_consecutive_same":1,"check_checksum_boundary":true}}
  ]
}
```

- `key_id` 显式选择 Profile；不猜 Seed、不遍历所有 Seed；不需要服务器/KMS/数据库。解码始终要求显式 `key_id`；编码/校验/纠错在省略 `key-id` 时可使用配置的 `active_key_id`。
- `format_version` 目前只能是 1；其他版本返回 `unknown_format_version`。
- 缺失 key ID 返回 `profile_required`；未知返回 `unknown_key_id`；重复/非法/active 不存在返回 `invalid_profile`。
- 错误信息与普通日志不打印 Seed；建议文件权限 `0600`。
- API：Go `LoadSeedProfiles`、`LoadSeedProfilesReader`、`ParseSeedProfiles`、`ProfileStore.GetSeedProfile/EncodeWithKeyID/DecodeWithKeyID/DecodeWithFormatVersion/OptionsForProfile`；CLI `-profile-file profiles.json -key-id K001`；各绑定 `profileActiveKeyID/profileEncode/profileDecode`。
- 历史 ID 解码必须显式传 key ID；checksum/readability 通过不代表 Seed 正确。

## Structured Seed

序列化布局（单行、点号分隔、字段无歧义）：

`<master_seed_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<ed25519_signature_block>]`

1. **Random Part**：恰好 128-bit（16 字节）Master Seed，规范表示为 32 位小写 hex。`GenerateStructuredSeed` 使用操作系统 CSPRNG（16 随机字节）；用户也可提供 16 原始字节或 32 位小写 hex 进行结构化。导出/导入完整保留 16 字节；Master Seed 绝不出现在日志、错误信息或 Inspect 输出中。
2. **Special Identifier**：`HIDSEED1`（结构 + 配置序列化版本 1；未来 `HIDSEEDn` 显式返回 `unsupported_seed_version`）。第二字段不带 `HIDSEED` 标识的 Seed 继续按历史 legacy Seed 处理。
3. **Configuration**：规范单行 JSON 的 base64url（无 padding）编码。字段顺序：`format_version`(1)、`profile`(`basic|enhanced|custom`)、`algorithm`(`handyid-v1`)、`alphabet`、`min_length`、`max_length`、`features`(`checksum`/`readability`/`candidate_correction`，以及关闭时省略的可选 `cryptographic`)、可选 `legacy_seed_material`（仅显式 legacy 迁移时，base64url，对外视图脱敏）。未知 JSON 字段显式拒绝（`unsupported_seed_config_field`）；非规范序列化拒绝；未知算法 `unsupported_encoding_algorithm`。Basic 要求所有可选功能关闭；Enhanced 必须 checksum + 全 ID 禁止相邻相同；Cryptographic 要求 `features.cryptographic={"enabled":true,"suite":"ff1-cyclewalk-v1"}` 且非迁移的 128-bit Master Seed。
4. **SHA-256 Integrity Hash**：完整 64 位小写 hex，覆盖 payload `master_seed_hex32.HIDSEED1.config_b64url` 原始 ASCII 字节，用于检测意外修改。未加钥的 SHA-256 不是认证，无法单独阻止攻击者重新计算。
5. **可选 Ed25519 Signature Block**：未签名时完全不出现（无占位字段）。

密钥派生：新建 Structured Seed 使用 HKDF-SHA-256（IKM=16 字节 Master Seed，salt=`handyid-structured-seed-v1`，info=`handyid-v1-encoding-seed`，输出 32 字节的 hex）作为有效编码 seed。显式 legacy 迁移把原 legacy seed 字节保存在配置中，从而逐字节复现原有输出。

操作：
- Go：`StructureSeed`、`StructureSeedFromMasterSeed`、`GenerateStructuredSeed`、`MigrateLegacySeed`、`ParseStructuredSeed`、`ParseSeed`、`IsStructuredSeed`、`StructuredSeed.Generator/Verify/InspectJSON/Options/Configuration/MasterSeed/SeedValue/...`。
- 解析拒绝截断、额外字段、非法 hex/base64、非规范配置、hash 不匹配、未知版本/算法/配置字段。
- `ParseSeed` 按显式第二字段 `HIDSEED` 标识区分 legacy 与 structured；legacy 字符串原样返回 `SeedKindLegacy`。把 Structured Seed 字符串传给 `NewWithOptions/NewChecked/ValidateSeed` 时也仅凭标识走结构化路线；显式非零 Options 必须与内嵌配置一致，否则返回 `structured_seed_options_conflict`。

把序列化后的 Structured Seed 当作**不透明、带版本的格式**：持久化/传输 `String()` 返回值，并通过 `ParseStructuredSeed`/`ParseSeed`/`ParseVerifiedStructuredSeed` 以及方法（`HasSignature`、`SignatureKeyID`、`Configuration`、`Options`、`Hash`、`Version`、`SpecialIdentifier`、`LegacySeedMaterialPresent`）进行检查，不要解析或断言字面量 `HIDSEED1` 或 `ed25519:v1:` 字符串片段；未来版本使用 `HIDSEEDn`，在支持前返回 `unsupported_seed_version`。`IsStructuredSeed` 只是形状判断，不是校验。

方法职责：`Options()` 从内嵌配置重建规范 `Options`（可用于 `NewWithOptions`/`CapacityForOptions`/`ValidateCode` 等）；`Configuration()` 返回诊断性/脱敏的 `StructuredSeedConfig` 副本（legacy seed 材料已脱敏；`LegacySeedMaterialPresent()` 报告其存在）；`Generator()` 直接从已解析 seed 构建 `Generator`（会对存储的 payload 重新执行 `Verify()`；在 `ParseVerifiedStructuredSeed`/`VerifySignature` 之后可直接调用 `Generator()` 以避免重复验证）；`GeneratorForOptions(options)` 先校验规范化相等（`ValidateOptions` 不匹配时返回 `*OptionsConflictError`，带 `SeedProfile`、`OptionsProfile` 与字段级 `Differences`，包装 `ErrStructuredSeedOptionsConflict`；`DiffOptions(options)` 返回相同且确定的差异字符串）再调用 `Generator()`。`NewWithOptions(structuredString, Options{})` 因零值 Options 自动接受内嵌配置；`NewWithOptions(parsed.String(), EnhancedOptions())` 传入非零 Options 并断言规范化匹配。注意 `BasicOptions()` 同样是零值 `Options`，所以 `NewWithOptions(parsed.String(), BasicOptions())` 会自动接受 Enhanced seed，而 `parsed.MatchesOptions(BasicOptions())` 为 false；优先使用 `MatchesOptions`/`GeneratorForOptions` + `Generator()`。
- CLI：`seed generate [-seed MASTER] [feature flags]`、`seed migrate -seed LEGACY`、`seed inspect -seed VALUE [-public-key KEY]`，以及 encode/decode/validate 的 `-structured-seed` 或结构化 `-seed`。`seed inspect` 使用 `InspectSeed`，输出单个 JSON 对象，组合分类与诊断字段（`valid`、`plain_ready`、`needs_trim`、`profile`、`alphabet`、`min_length`、`max_length`、`total_slots`、`total_slots_text`、`total_slots_overflows_int64`、`checksum`、`readability`、`enhanced`、`producer_signature`、`cryptographic`）。已验证普通 seed 输出（`seed inspect -seed 42`）：`{"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}`。`seed inspect -seed " 42 "` 字段相同，仅 `needs_trim:true`、`plain_ready:false`（`valid` 仍为 `true`）。结构化 Enhanced seed 还会增加 Structured Seed 键（`structured`、`version`、`identifier`、`configuration`、`hash`、`hash_valid`、`algorithm`、`signature_present`、`signature_status` 等），并报告 `kind:"structured"`、`legacy:false`、`profile:"enhanced"`、`checksum:true`、`readability:true`、`enhanced:true`、`min_length:4`、`max_length:16`、`total_slots:0`、`total_slots_text:"16024522975128986079"`、`total_slots_overflows_int64:true`、`plain_ready:false`、`needs_trim:false`、`valid:true`。非法非空 seed 仍返回错误（退出码 1）；空 `-seed` 属于用法错误（退出码 2）。`valid`/`signature_present` 仅为结构性结果：`InspectSeed` 不验证 Ed25519 签名（被篡改的签名仍报告 `valid:true` 与 `signature_present:true`）；CLI 的 `signature_status`/`signature_verified` 仅在传入 `-public-key` 时才反映 `VerifySignature` 结果。来源验证请使用 `ParseVerifiedStructuredSeed` 或 `VerifySignature(...).RequireValid()`。
- CLI 普通 seed：`handyid seed generate-plain`（无参数）从 16 随机字节生成 32 位小写 hex，输出 `{"ok":true,"plain_seed":"379800191d33484c2414945a7ef032a5"}`（已验证示例；每次运行都是新的随机值）。普通 seed 只用于 Basic 命名空间/字符置换随机化，不是密钥；Cryptographic 模式仍必须使用 Structured Seed。

### 普通 seed 与 seed 辅助 API

Basic 与 Enhanced 模式下 seed 是命名空间/置换参数，**不是密钥**。普通 seed 按原样使用（不 trim、不折叠大小写）：首尾空白会改变生成的每个 code。`NormalizeSeed` 只去除首尾 Unicode 空白（`strings.TrimSpace` 语义：去除 U+0085，不去除 U+FEFF）；`ValidatePlainSeed` 严格校验，并返回包装哨兵且带可操作提示的错误：结构化形状 → `ErrPlainSeedRequired`（`handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed`）、空白 → `ErrInvalidSeed`、非空白但有首尾空白 → `ErrSeedWhitespace`（`handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended`）；允许内部空格；`HIDSEED1ABC` 缺少点分隔的 `HIDSEED` 字段，属于普通 seed。请用 `errors.Is` 判断这些错误。`NewPlainChecked` 构造 Basic 默认 generator（默认 alphabet、4..12、无任何可选 feature），原样传递 `ValidatePlainSeed` 的提示，绝不自动走结构化路线（`NewPlainChecked("42")` slot 1 → `y4PR`）。迁移：`NewChecked`/`New` 原样接受带首尾空白的普通 seed（生成不同命名空间），而 `NewPlainChecked(" 42 ")` 会以 `ErrSeedWhitespace` 失败；如果确实希望 trim，请先调用 `NewPlainChecked(NormalizeSeed(input))`（不折叠大小写）。`GeneratePlainSeed`（Go）/ `generatePlainSeed()`（JS）/ `generate_plain_seed()`（Python）生成 32 位小写 hex 的随机普通 seed（不是密钥）。`InspectSeed` 返回诊断用 `SeedInfo`（`Kind`、`Valid`、`PlainReady`、`Profile`、`Alphabet`、`MinLength`、`MaxLength`、`Structured`、`HasEd25519Signature`、`SignatureKeyID`、`Cryptographic`、`ProducerSignature`、`NeedsTrim`、`Checksum`、`Readability`、`Enhanced`、`TotalSlots`、`TotalSlotsText`、`TotalSlotsOverflowsInt64`）：`Valid` 表示可分类的合法 legacy/structured 条目（带首尾空白的普通 seed 仍为 `Valid=true` 且 `NeedsTrim=true`）；`PlainReady` 仅在 `Kind == "legacy"`、`Valid` 且 `!NeedsTrim` 时为 true（等价于 `Valid && !NeedsTrim && !Structured`），即无需 trim 即可安全传给 `NewPlainChecked`。合法普通 seed：`Profile="basic"`、长度 4..12、`TotalSlots=4311578947360000`、`TotalSlotsText="4311578947360000"`、`TotalSlotsOverflowsInt64=false`；结构化 Enhanced seed：`Checksum`/`Readability`/`Enhanced` 均为 true、`TotalSlots=0`、`TotalSlotsText="16024522975128986079"`、`TotalSlotsOverflowsInt64=true`；畸形 Structured Seed 与非法 seed 的派生 feature/容量字段为零值。seed 分类：`IsStructuredSeed` 只是形状判断；`ParseSeed` 分类并解析（legacy 原样返回，畸形结构化报错）；`ParseStructuredSeed` 对非结构化输入（字段数错误或缺少标识）返回同时匹配 `ErrNotStructuredSeed` 与 `ErrInvalidStructuredSeed` 的错误（`handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got N`）；`ValidateSeed` 校验有效性（含结构化解析）；`ValidatePlainSeed` 与 `NewPlainChecked` 是仅普通 seed 的严格辅助；`InspectSeed` 只报告元数据、不返回 seed 材料。`InspectSeed` 仅为结构性检查，**不**验证 Ed25519：`Valid=true` + `HasEd25519Signature=true` 只表示序列化/SHA-256 摘要自洽且存在签名块；被篡改的签名 seed 仍报告 `Valid=true`/`HasEd25519Signature=true`；来源验证请使用 `ParseVerifiedStructuredSeed` 或 `VerifySignature(...).RequireValid()`。已验证：`InspectSeed(" 42 ")` → `Kind="legacy", Valid=true, PlainReady=false, Profile="basic", MinLength=4, MaxLength=12, NeedsTrim=true, TotalSlots=4311578947360000, TotalSlotsText="4311578947360000"`；`InspectSeed("42")` → `PlainReady=true, NeedsTrim=false`；空白输入 → `Kind="invalid", NeedsTrim=true` + `ErrInvalidSeed`；Enhanced Structured Seed → `Valid=true, Checksum=true, Readability=true, Enhanced=true, TotalSlots=0, TotalSlotsText="16024522975128986079", TotalSlotsOverflowsInt64=true`。

### Structured seed 辅助流程（Go）

推荐流程：`parsed, verification, err := ParseAndVerifyStructuredSeed(value, trustedPublicKey)`；要求 `err == nil` 并检查 `verification.OK()` / `verification.RequireValid()`（未签名包装 `ErrSignatureNotPresent`；已签名但未验证/无效包装 `ErrSignatureVerificationFailed`），可选检查 `verification.KeyID`；检查 `parsed.MatchesOptions(options)` 或调用 `parsed.GeneratorForOptions(options)`（不匹配时返回 `*OptionsConflictError`，带 `SeedProfile`、`OptionsProfile` 与字段级 `Differences`，包装 `ErrStructuredSeedOptionsConflict`；`DiffOptions(options)` 返回相同且确定的差异字符串；`BasicOptions()` 只匹配 Basic profile seed）；随后使用 `parsed.Generator()` / `generator.Validator()`（`Generator()` 会对存储 payload 重新执行 `Verify()`；在 `ParseVerifiedStructuredSeed`/`VerifySignature` 之后直接调用 `Generator()` 可避免重复验证）。单独的 `ParseAndVerifyStructuredSeed` 对未签名 seed 仍返回 `err == nil`，因此请用严格版 `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)`：多个 `expectedKeyID` 采用 any-of 匹配（支持密钥轮换），不传则跳过 Key ID 检查，显式传入 `""` 仅匹配空 Key ID；未签名包装 `ErrSignatureNotPresent`，已签名 seed 公钥为 nil 返回 `ErrTrustedPublicKeyRequired`，公钥格式非法返回 `ErrInvalidPublicKey`，公钥错误或签名无效返回带状态/原因的 `ErrSignatureVerificationFailed`，Key ID 不匹配返回 `ErrSignatureKeyIDMismatch`（消息列出实际值与所有期望值），非结构化输入同时匹配 `ErrNotStructuredSeed` 与 `ErrInvalidStructuredSeed`。`SignEd25519WithKeyPair(privateKey)` 返回已签名 seed 并自动派生 Key ID（`Ed25519KeyFingerprint` 格式 `ed25519:<base64url(sha256(pub))>`）；`SignEd25519(privateKey, keyID)` 为兼容仍接受空 `keyID`，但推荐非空 Key ID 或使用该辅助。`GenerateSignedStructuredSeed(options)` 生成 seed、新密钥对并用指纹 Key ID 签名（调用方应清除返回的私钥）；`GenerateSignedStructuredSeedString(options)` 返回 `(structured, encodedPublicKey, keyID, err)` 并在返回前清除临时私钥；`GenerateSignedStructuredSeedWithKey(options, privateKey, keyID)` 用既有密钥给新 seed 签名，空 `keyID` 返回包装 `ErrEmptySignatureKeyID` 的错误。访问器 `StructuredSeedFeatures.CryptographicEnabled()` / `ProducerSignatureEnabled()` 与 `StructuredSeedConfig.CryptographicEnabled()` / `ProducerSignatureEnabled()` 均 nil 安全；`HasSignature`/`SignatureKeyID`/`VerifySignature` 描述 Ed25519 seed 来源签名，`Features.Signature` / `ProducerSignatureEnabled()` 描述短生产者 ID tag feature。**信任模型：** 若公钥与 seed 存在同一数据库且攻击者可同时替换两者，本地验签无法发现替换；需要防替换时请通过带外渠道（配置/代码/独立存储）提供可信公钥。`expectedKeyID` 只是已签名 metadata，并不以密码学方式绑定公钥指纹；信任来自使用可信公钥完成 Ed25519 验证。各验证方法职责不同：`StructuredSeed.Verify()` 只检查序列化/SHA-256 一致性；`VerifySignature(publicKey)` 检查 Ed25519（未签名 → `unsigned` + nil 错误；已签名 seed 公钥为 nil → `ErrTrustedPublicKeyRequired`；错误公钥 → `invalid` + `ErrSignatureVerificationFailed`）；`ParseAndVerifyStructuredSeed` 对未签名 seed 返回 nil 错误（需检查 `OK()`/`RequireValid()`）；`ParseVerifiedStructuredSeed` 为严格版本（未签名 `ErrSignatureNotPresent`，Key ID 不匹配 `ErrSignatureKeyIDMismatch`）。**迁移：** 诊断消息会附带提示/差异信息，Key ID 不匹配文案使用大写 `key ID`；请用 `errors.Is`/`errors.As`（`ErrNotStructuredSeed`、`ErrInvalidStructuredSeed`、`ErrSignatureKeyIDMismatch`、`ErrStructuredSeedOptionsConflict`）判断结果，不要比较消息文本。对比表与可运行示例见 `docs/GO-API.md`，存储建议见 `SECURITY.md`。

Sign-once → 丢弃/清除私钥 → 带外保存公钥 → 稍后验证 cookbook：

1. **签名侧（只运行一次）。** 若无需让私钥离开调用，使用 `structuredSeed, publicKeyText, keyID, err := handyid.GenerateSignedStructuredSeedString(handyid.EnhancedOptions())`；该辅助会生成 seed 与新密钥对、用指纹 Key ID 签名、编码公钥，并在返回前清除临时私钥。也可使用 `signed, privateKey, publicKey, keyID, err := handyid.GenerateSignedStructuredSeed(handyid.EnhancedOptions())`，或 `seed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions()); signed, keyID, _ := seed.SignEd25519WithKeyPair(privateKey)`。用 `publicKeyText, _ := handyid.EncodeEd25519PublicKey(publicKey)` 导出公钥，并把 `signed.String()`（或一次性返回的 `structuredSeed` 字符串）与数据一起持久化。
2. **丢弃/清除私钥并带外保存公钥。** 将 `publicKeyText` 与 `keyID` 存入配置/代码或独立信任存储（不要放在攻击者可写的同一行/同一数据库中）。若无需重新签名/换钥，覆盖并丢弃私钥切片（`for i := range privateKey { privateKey[i] = 0 }; privateKey = nil`，或 Go 1.21+ 的 `clear(privateKey)`；Go 无法保证编译器/运行时所有副本都被清零，建议在专用签名环境中操作）。
3. **稍后验证（另一进程/服务）。** 加载 `trustedPublicKey, _ := handyid.ParseEd25519PublicKey(publicKeyText)`，然后 `parsed, err := handyid.ParseVerifiedStructuredSeed(signed.String(), trustedPublicKey, keyID)`；或者 `parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(signed.String(), trustedPublicKey)` 并要求 `err == nil && verification.RequireValid() == nil`，需要 Key ID 策略时再检查 `verification.KeyID == keyID`。随后使用 `parsed.GeneratorForOptions(options)` / `parsed.Generator()` 和 `generator.Validator()`。
4. **同库公钥替换警告。** 若公钥与 seed 存在同一数据库且攻击者可同时替换两者，本地验签无法发现替换；需要防替换时请保持信任锚独立。

## 可选 Ed25519 签名

独立可选 feature，默认关闭，不属于 Enhanced，不进入 ID，不改变 ID、长度或容量。使用标准库 `crypto/ed25519`（RFC 8032），签名固定 64 字节。

第五字段格式：`ed25519:v1:<key_id_b64url>:<signature_b64url>`。

规范签名输入（所有变长字段使用 u32 大端长度前缀）：
`"HandyID-StructuredSeed-Ed25519-v1" || u32len(alg)||alg || u32len(version)||version || u32len(keyID)||keyID || u32len(core)||core`，其中 `core` 为前四个字段的精确字符串 `master.HIDSEED1.config.hash`（包含 SHA-256，不含签名）。修改 metadata 或 core 后即使重算 SHA-256 也会验签失败。

密钥管理：
- 私钥永不进入 Structured Seed、导出文本、日志或错误信息。
- OS CSPRNG 生成密钥对（`GenerateEd25519KeyPair` / `seed keygen`）；公钥（32 字节）与私钥（64 字节）使用规范 base64url 显式导入导出。
- Key ID 只是被签名的可选 metadata/查找辅助；`Ed25519KeyFingerprint` 返回 `ed25519:<base64url(SHA-256(publicKey))>` 作为确定性查找辅助。`SignEd25519WithKeyPair(privateKey)` 自动派生该 Key ID；`SignEd25519(privateKey, keyID)` 保留显式（或兼容空）Key ID。`GenerateSignedStructuredSeed` 与 `GenerateSignedStructuredSeedString` 用新密钥对生成已签名 seed（`GenerateSignedStructuredSeedString` 在返回前清除临时私钥；`GenerateSignedStructuredSeed` 的调用方应清除返回的私钥）；`GenerateSignedStructuredSeedWithKey` 用既有密钥签名，空 `keyID` 返回包装 `ErrEmptySignatureKeyID` 的错误。Key ID 不是身份或信任证明。
- 验签方必须通过独立可信渠道获得公钥；不可自动信任 seed 内的 Key ID 或未验证公钥。若公钥与 seed 存在同一数据库且攻击者可同时替换两者，本地验签无法发现替换；需要防替换时请使用独立信任锚（见 `SECURITY.md`）。
- 严格辅助：`SignatureVerification.OK()` 仅在签名有效且已验证时为 true；`RequireValid()` 拒绝未签名（`ErrSignatureNotPresent`）和已签名但无效/未验证（`ErrSignatureVerificationFailed`）。`ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)` 要求有效签名；多个 `expectedKeyID` 采用 any-of 匹配（支持密钥轮换），不传则跳过 Key ID 检查，显式传入 `""` 仅匹配空 Key ID；未签名返回 `ErrSignatureNotPresent`，已签名 seed 的公钥为 nil 返回 `ErrTrustedPublicKeyRequired`，公钥格式非法返回 `ErrInvalidPublicKey`，公钥错误或签名无效返回带状态/原因的 `ErrSignatureVerificationFailed`，Key ID 不匹配返回 `ErrSignatureKeyIDMismatch`（列出实际值与所有期望值），非结构化输入同时匹配 `ErrNotStructuredSeed` 与 `ErrInvalidStructuredSeed`。`ParseAndVerifyStructuredSeed` 对未签名 seed 仍返回 `err == nil`（状态 `unsigned`）；请检查 `OK()`/`RequireValid()` 或使用 `ParseVerifiedStructuredSeed`。`MatchesOptions`/`ValidateOptions`/`DiffOptions`/`GeneratorForOptions` 规范化比较内嵌配置与选项（`ValidateOptions` 返回 `*OptionsConflictError`，带 `SeedProfile`、`OptionsProfile` 与 `Differences`；`DiffOptions` 返回确定性的差异字符串）。

验证状态（`VerifySignature` / `seed verify` / `SeedVerifyJson`）：`unsigned`（未签名，不算错误）、`signed_not_verified`（已签名但未提供可信公钥，错误 `trusted_public_key_required`）、`valid`、`invalid`（错误公钥或内容被修改，错误 `signature_verification_failed`），解析错误 `unsupported_signature_algorithm` / `unsupported_signature_version` / `malformed_signature_block`。绝不把无效/不支持签名静默降级为未签名。CLI encode/decode 使用已签名 seed 需要 `-signature-public-key`，除非显式 `-allow-unverified-signature`；无效签名始终失败。`seed remove-signature` 是显式操作并提示移除来源证明。签名/换钥/重签/移除签名都不改变 ID。

安全边界：Ed25519 不加密 Seed；获得 Seed 的人仍可读取使用；有效签名只证明持有对应私钥，不自动证明现实身份；SHA-256 与 checksum 都不是认证。HKDF-SHA-256 内部使用 HMAC-SHA-256 做密钥派生，但没有单独的 HMAC Authentication Tag，也没有防伪认证字符或为此增加的 ID 长度。

## 短生产者签名（ID tag；显式开启，在线验证）

短生产者签名是可配置、**默认关闭**的功能（`Options.Signature` / JSON `{"signature":{"enabled":true,"length":4,"placement":"after_checksum"}}`），在生成的 ID 末尾或校验位前后加入固定长度的 **tag**。当其为 nil 或 `enabled=false` 时，现有 Basic/Enhanced 输出、容量、`Generator.Format` 的零值元数据、Structured Seed 规范化配置字节/摘要以及旧 seed 均保持不变。它是基于共享密钥的 HMAC-SHA-256 hash-ring 分桶值，不是完整的非对称签名，适用于服务端/在线验证并配合严格的尝试限制（例如连续 10 次失败后拒绝/封禁）。

### 布局与配置

`unid` 表示编码数据部分，支持的最终布局：

| 配置 | 最终生成 ID |
| --- | --- |
| 都关闭 | `unid` |
| 仅 checksum | `unid + checksum` |
| 仅 signature | `unid + sign` |
| 两者，`placement = "after_checksum"`（默认） | `unid + checksum + sign` |
| 两者，`placement = "before_checksum"` | `unid + sign + checksum` |

- **checksum 和 signature 都只依赖 `unid`**：checksum 是现有 Damm 校验字符，只由 unid 计算；signature 的 HMAC 输入也只包含 `unid`（不包含 checksum，也不包含 placement）。两者的取值相互独立且不受排列顺序影响。
- `SignatureOptions`：`Enabled bool`、`Length int`（`0` 表示默认 `4`；有效范围 `1..32`）、`Placement string`（`""` 表示 `after_checksum`；可选 `after_checksum` / `before_checksum`；`before_checksum` 必须启用 checksum）。
- **Structured Seed 持久化与向前兼容**：布局记录为 `features.signature = {"enabled":true,"length":N,"placement":"..."}`，否则恢复时无法知道切分位置。关闭签名功能时该字段整体省略；旧 Structured Seed 没有该字段也能照常解析，且原有规范化配置字节/摘要保持不变。旧版本遇到新字段会明确拒绝而不是误解。签名密钥永远不会写入 Options 或 Structured Seed。
- `Generator.Format()` 暴露 `SignatureEnabled`、`SignatureAlgorithm`、`SignatureLength`、`SignaturePlacement`。
- `Options.MinLength`/`MaxLength` 仍然约束未签名的核心长度（`unid`，启用 checksum 时含 checksum）；签名 tag 会在最终总长度上增加 `SignatureLength` 个字符。

### 具体布局示例

以下所有行都使用 seed `"42"`、slot `1`，以及共享演示生产者密钥：字节为 `0x00..0x0f`（`000102030405060708090a0b0c0d0e0f`，base64url `AAECAwQFBgcICQoLDA0ODw`）。CLI 推荐传 base64url 形式（`KEY=AAECAwQFBgcICQoLDA0ODw`，再传 `-producer-key "$KEY"`）；Go 中把字节解码到 key 变量。CLI 会先尝试 base64url，再尝试 base64，最后才尝试 hex，因此看起来像 hex 的 key 可能被当作 base64url 解析（例如 `000102030405060708090a0b0c0d0e0f` 会得到 `y4PReTRH` 而不是 `y4PRT3TD`）。

| 配置（`Options.Signature` / 参数） | 最终 ID | 组成 |
| --- | --- | --- |
| 仅签名，默认长度 4–12，长度 4 | `y4PRT3TD` | `unid` `y4PR` + tag `T3TD` |
| Checksum + 签名，`after_checksum`（默认），`MinLength=5, MaxLength=13`，长度 4 | `y4PRfT3TD` | `unid` `y4PR` + checksum `f` + tag `T3TD` |
| 签名 + checksum，`before_checksum`，`MinLength=5, MaxLength=13`，长度 4 | `y4PRT3TDf` | `unid` `y4PR` + tag `T3TD` + checksum `f` |
| Checksum 默认长度 4–12 + 签名 `after_checksum`，长度 4 | `43RaTRhr` | `unid` `43R` + checksum `a` + tag `TRhr` |
| Checksum 默认长度 4–12 + 签名 `before_checksum`，长度 4 | `43RTRhra` | `unid` `43R` + tag `TRhr` + checksum `a` |
| Enhanced + 签名 `after_checksum`，默认 Enhanced 长度 4–16，长度 4 | `r4JFHnh3` | `unid` `r4J` + checksum `F` + tag `Hnh3` |

CLI：

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
handyid encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}
handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true}
handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true}
handyid encode -seed 42 -slot 1 -enhanced -producer-key "$KEY"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}
```

Go API（`SignSlot` / `VerifySignedID` / `DecodeSignedSlot`）：

```go
const keyHex = "000102030405060708090a0b0c0d0e0f"
key, _ := hex.DecodeString(keyHex)

sigOnly := handyid.Options{
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
}
gSig, _ := handyid.NewWithOptions("42", sigOnly)
code, _ := gSig.SignSlot(1, key)
fmt.Println(code) // "y4PRT3TD" (string)
verified, _ := gSig.VerifySignedID(code, key)
fmt.Println(verified.Unid)     // "y4PR" (string)
fmt.Println(verified.Checksum) // "" (string)
fmt.Println(verified.Tag)      // "T3TD" (string)
fmt.Println(verified.Slot)     // 1 (*big.Int)

sigAfter := handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "after_checksum"},
}
gAfter, _ := handyid.NewWithOptions("42", sigAfter)
code, _ = gAfter.SignSlot(1, key)
fmt.Println(code) // "y4PRfT3TD" (string)
slot, _ := gAfter.DecodeSignedSlot(code, key)
fmt.Println(slot) // 1 (int64)

sigBefore := handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "before_checksum"},
}
gBefore, _ := handyid.NewWithOptions("42", sigBefore)
code, _ = gBefore.SignSlot(1, key)
fmt.Println(code) // "y4PRT3TDf" (string)
verified, _ = gBefore.VerifySignedID(code, key)
fmt.Println(verified.Unid)     // "y4PR" (string)
fmt.Println(verified.Checksum) // "f" (string)
fmt.Println(verified.Tag)      // "T3TD" (string)
```

默认 checksum 布局（`43RaTRhr` / `43RTRhra`）与 Enhanced + 签名（`r4JFHnh3`）使用同一 API：`ChecksumOptions{Enabled: true}`（默认长度）或 `Options{Enhanced: true}` 再加 `SignatureOptions{Enabled: true, Length: 4}`。

### 全串 readability 与算法化 tag 选择（无暴力枚举）

所有 readability 规则（`max_consecutive_same`、`max_total_occurrences_per_character`、`forbidden_patterns`）作用于配置顺序下的完整最终生成字符串，包括：

- `unid` 开头/内部/结尾；
- `unid` ↔ `checksum` 边界（after_checksum）；
- `checksum` ↔ `sign` 边界（after_checksum）；
- `unid` ↔ `sign` 与 `sign` ↔ `checksum` 边界（before_checksum）；
- tag 内部所有位置直到最后一位。

tag 选择使用精确 DP rank/unrank，不是暴力扫描：

1. 计算 hash-ring 桶：`start = HMAC-SHA-256(key, domain || algorithm || version || length || unid) mod base^length`。
2. 计算 `C`：在配置布局、前缀状态以及（before_checksum 时）固定尾部 checksum 下，长度为 `Length` 的合法 tag 字符串的精确数量。`C` 统计从前缀继续的全部合法后缀，覆盖边界相邻、连续重复、出现次数、跨入 tag/checksum 的禁用模式以及 tag/checksum 内部规则；使用记忆化有限状态 DP（适用时用对称压缩 DP）。
3. 通过 `index = start mod C` 映射到合法后缀空间，再按配置 alphabet 顺序做 `tag = Unrank_C(index)`。不合法的位置（如相邻重复或边界碰撞）在排名中被整体跳过——等价于直接跳到下一个合法位置，不需要线性探测。
4. 若 `C == 0`（规则下该长度不存在合法 tag 后缀），返回 `ErrIDSignatureExhausted`（`id_signature_exhausted`），不会输出非法 ID。

验签按配置布局切出固定长度后缀，校验核心/checksum 与完整最终 ID 的 readability，再用同一 key 和 `unid` 重算完全相同的 bucket → rank/unrank 计算，并常量时间比较 tag；不需要数据库、不保存 offset/nonce，跨进程稳定可复现。

### API 与 CLI

- Go API：`Generator.SignSlot(slot, key)`、`Generator.SignSlotBig(slotBig, key)`、`Generator.VerifySignedID(code, key)`、`Generator.DecodeSignedSlot(code, key)`、`Generator.DecodeSignedSlotBig(code, key)`。签名长度和 placement 来自 `Options.Signature`。启用签名功能后，无密钥的 `EncodeSlot`/`DecodeSlot` 返回 `ErrIDSignatureKeyRequired`，应使用签名方法。
- `VerifiedSignedID` 包含 `Code`、`Unid`、`Checksum`、`Core`（`unid+checksum`）、`Tag`、`Slot`。
- 密钥：至少 16 字节（推荐 32 随机字节）的生产者共享 key，与 Seed、Ed25519 密钥分开管理；密钥保管与失败尝试限制/封禁由应用负责。
- CLI：`handyid encode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement after_checksum|before_checksum]` 生成带签名 ID；`handyid decode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement ...]` 验签并恢复 slot；`handyid validate ... -producer-key KEY` 校验已签名 ID（包括带生产者签名布局的结构化 seed）并返回 `signature_ok`/`tag`。`KEY` 推荐传 base64url：CLI 先尝试 base64url，再尝试 base64，最后才尝试 hex，所以看起来像 hex 的 key 可能被解码为 base64url 而得到不同的 key。`-producer-signature-length/-placement` 必须配合 `-producer-key`。`encode`/`decode`/`validate` 中 `-profile-file` 不能与 `-producer-key` 组合（`-producer-key is not supported with -profile-file`）；`suggest-corrections` 接受 profile 文件并忽略 `-producer-key`。`-producer-key` 仍可与 `-structured-seed` / 结构化 `-seed` 一起使用（签名布局来自 seed）；`-producer-signature-length/-placement` 与结构化 seed 组合会被拒绝。

### 跨 Seed 行为与密钥隔离

Seed 映射是命名空间绑定，不是经过认证的绑定：使用另一个 Seed 生成的格式合法编码在当前 Seed 下会确定性地解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。短生产者签名只有在每个 Seed/组件使用**独立生产者密钥**时才能拒绝此类编码：错误密钥或被篡改的 tag 会以 `id_signature_verification_failed` 失败。签名认证的是生产者密钥下的 `unid`，而不是 Seed；多个 Seed 共用一个密钥时，错误 Seed 的编码仍会验签成功并解码为另一个槽位，因此需要拒绝错误 Seed 编码时请为每个 Seed/组件使用独立的生产者密钥。Checksum 与 Seed 无关。Structured Seed 来源请使用由可信公钥验证的 Ed25519 签名。

使用 `KEYA=AAECAwQFBgcICQoLDA0ODw`（seed `42`）与 `KEYB=EBESExQVFhcYGRobHB0eHw`（seed `43`）的已验证 CLI 示例：

```sh
KEYA=AAECAwQFBgcICQoLDA0ODw
KEYB=EBESExQVFhcYGRobHB0eHw

handyid encode -seed 42 -slot 1 -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 43 -slot 1 -producer-key "$KEYB"
# {"code":"JhfD7DDn","ok":true}

handyid decode -seed 42 -code JhfD7DDn -producer-key "$KEYA"
# stderr: {"ok":false,"error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed"}（退出码 1）

# 多个 Seed 共用同一密钥时，错误 Seed 的编码仍会验签成功并解码为另一个槽位
# （开启生产者签名并使用按 Seed 独立的密钥可拒绝）：
handyid decode -seed 43 -code y4PRT3TD -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true,"slot":48746,"slot_text":"48746"}
```

默认 4 位 tag（base 20 下约 17.3 bit）只是需配合严格尝试限制的轻量级在线来源检查；离线验证需要至少 128 bit tag 熵（base 20 下 `length >= 30`）或 Ed25519 签名 Structured Seed。生产者签名不替代授权。

### 安全强度与离线验证（重要）

tag 熵不超过 `min(256, log2(C)) <= min(256, length * log2(base))` bit（`base` 为 alphabet 字符数）；readability 约束会使 `C` 小于 `base^length`。

- 默认 **4 位**在默认 base 20 下最多 `20^4 = 160,000` 个桶，约 **17.3 bit**（3 位为 8,000 个，约 13.0 bit）。它只作为在线验证时的轻量级**来源/生产者检查**，依赖严格的失败次数限制/封禁，**不足以安全离线验证**，也不能单独当作攻击防护。
- 若要**安全离线验证并达到足够暴力破解复杂度**，建议至少 **128 bit** tag 熵：`length >= ceil(128 / log2(base))`。默认 base 20 需要 **30 位**（`20^30 ≈ 2^129.7`；29 位约 125.3 bit，低于 128）；base 32 需要 26 位（`2^130`）；base 64 需要 22 位（`2^132`）。readability 约束可能进一步降低 `C` 和有效 bit 数，需要严格 128 bit 余量时请增加长度。HMAC-SHA-256 tag 最多 256 bit 熵，最大长度 32，因此 alphabet 至少 16 个字符才能在支持范围内达到 128 bit。
- 防范在线攻击（重复猜测、撞库、重放、限流、失败 N 次后封禁等）与 tag 长度是**另一个话题**；无论长度多少，都应使用高熵共享密钥、TLS、过期/防重放控制，并实施严格限流与封禁。

## CLI 摘要

- 原命令不变：`encode`、`decode`、`validate`、`alphabet`、`normalize`、`version`。
- Feature 参数：`-alphabet`、`-min-length`、`-max-length`、`-checksum`、`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`（可重复/逗号分隔）、`-check-checksum-boundary`、`-candidate-correction`、`-structured-seed`、`-profile-file`、`-key-id`、`-signature-public-key`、`-allow-unverified-signature`、`-producer-key`、`-producer-signature-length`、`-producer-signature-placement`。
- Structured Seed / 结构化 `-seed` 拒绝上述所有显式 feature/alphabet/length 参数，仅 `-producer-key`、`-signature-public-key`、`-allow-unverified-signature` 例外；`-producer-signature-length/-placement` 的布局保存在 seed 中，不可重复传（见“使用 Structured Seed 解码”）。
- `suggest-corrections -code CODE [...] [-expected-length N] [-include-non-adjacent]`。
- `seed generate|generate-plain|migrate|inspect|keygen|sign|verify|remove-signature`。
- `-producer-key` 推荐传 base64url；CLI 先尝试 base64url，再尝试 base64 和 hex。
- 启用 checksum 时 `-min-length`/`-max-length` 是包含校验位在内的**最终总长度**。

## 各语言绑定

Go、C ABI、C++、Python、JavaScript/WASM、Java、C#、CLI/WASI 均提供可选 feature 封装；具体接口与示例见 `bindings/*/README*.md`。

### JavaScript 轻量校验器（`handyid/validate`）与普通 seed

`import { ALPHABET, CHECKSUM_VERSION, MIN_LENGTH, MAX_LENGTH, ENHANCED_MIN_LENGTH, ENHANCED_MAX_LENGTH, BASIC_MIN_LENGTH, BASIC_MAX_LENGTH, validateCode, validCode, validateCodeNormalized, validCodeNormalized, validateEnhancedCode, validEnhancedCode, validateEnhancedCodeNormalized, validEnhancedCodeNormalized, normalizeCode, ValidationError } from "handyid/validate"` 提供纯同步 ESM 校验器，不依赖 WASM 或其他依赖，仅支持默认 base 20 alphabet 与以下选项子集：Basic format v1（长度 4..12，仅 alphabet 成员）；checksum v1（`checksum: true`，默认总长度 4..12）；readability 连续重复规则（`readability: true` 加 `maxConsecutiveSame`，默认 2，`0` → 2，`1` 禁止相邻相同字符；readability 关闭时其专属子选项会被忽略，与主绑定一致）；Enhanced（`enhanced: true`：checksum + 禁止相邻相同，默认总长度 4..16）；自定义 `minLength`/`maxLength`。导出的长度常量：`MIN_LENGTH = 4`、`MAX_LENGTH = 12`、`ENHANCED_MIN_LENGTH = 4`、`ENHANCED_MAX_LENGTH = 16`、`BASIC_MIN_LENGTH = 4`、`BASIC_MAX_LENGTH = 12`（以及 `ALPHABET`、`CHECKSUM_VERSION`）。不支持的选项抛出 `ValidationError`，`code === "unsupported_lite_option"`：自定义 alphabet、cryptographic 模式、签名，以及在启用 readability 时的 `maxTotalOccurrencesPerCharacter > 0`、非空 `forbiddenPatterns`、`checkChecksumBoundary`。`validateCode` 返回与主绑定相同的结果结构（`{valid:true, code, data, checksum, checksumOk, readabilityOk, length, dataLength, checksumVersion}`），失败时抛出 `ValidationError`（`invalid_length`、`invalid_character`、`checksum_mismatch`、`readability_violation` 等）。`validateCode`/`validateEnhancedCode` 从不隐式 trim；`validateCode`、`validateEnhancedCode`、`normalizeCode`、`validateCodeNormalized` 与 `validateEnhancedCodeNormalized` 对非字符串输入抛出 `TypeError`。`validateCodeNormalized`/`validateEnhancedCodeNormalized` 先用 `normalizeCode` trim（Go `strings.TrimSpace` 语义：去除 U+0085 但不去除 U+FEFF，与 JavaScript `trim()` 不同）再校验。`validCode`、`validEnhancedCode`、`validCodeNormalized`、`validEnhancedCodeNormalized` 接受任意值，非字符串输入（null/undefined/number/object 等）返回 `false` 而非抛出；字符串输入的配置与不支持选项错误仍会抛出。`ValidationError` 新增 `characterRune`（违规字节位置解码后的 Unicode rune；非法 UTF-8 时回退为原始字节字符；例如 `"éabc"` 为 position 1、`character` `"Ã"`、`characterRune` `"é"`，`"3337"` 为 position 2、`character` `"3"`、`characterRune` `"3"`）、`minLength`、`maxLength`（所有代码校验错误）与 `checksumVersion`（checksum 错误）；`character` 保留原始字节字符串，所有字段同样存在于冻结的 `.details` 对象上。

```js
import {
  ALPHABET,
  normalizeCode,
  validCode,
  validCodeNormalized,
  validEnhancedCode,
  validEnhancedCodeNormalized,
  validateCode,
} from "handyid/validate";

console.log(ALPHABET.length); // 20 (number)
console.log(validCode("y4PR")); // true (boolean)
console.log(validEnhancedCode("r4JF")); // true (boolean)
console.log(validEnhancedCode("3337")); // false (boolean)
console.log(validEnhancedCodeNormalized(" r4JF ")); // true (boolean)
console.log(validCodeNormalized(" y4PR ")); // true (boolean)
console.log(normalizeCode(" y4PR ")); // "y4PR" (string)
console.log(validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }).valid); // true (boolean)

// 任意前端值（null/undefined/number 等）请使用包装函数：
const isValidUNID = (value) =>
  validEnhancedCode(typeof value === "string" ? value : String(value ?? ""));
console.log(isValidUNID("r4JF"), isValidUNID(null), isValidUNID(123)); // true false false (boolean, boolean, boolean)
```

各绑定中的普通 seed：JS 主绑定 `handyid.generatePlainSeed()` 同步返回由 `globalThis.crypto.getRandomValues(16)` 生成的 32 位小写 hex；缺少 Web Crypto 时抛出 `HandyIDError`，code 为 `runtime_error`。Python `handyid.generate_plain_seed()` 返回 `secrets.token_hex(16)`（32 位小写 hex）。两者都只用于 Basic 命名空间/字符置换随机化，**不是密钥**；Cryptographic 模式仍必须使用 Structured Seed。

## 稳定性与一致性向量

Format v1 已冻结：默认 alphabet、Basic 映射、checksum v1 符号表、Enhanced profile 语义与既有 golden vectors 不会改变。所有可选能力均为显式开启，关闭时保持既有输出、容量与规范 Structured Seed 字节不变。一致性数据：`testdata/format_v1_vectors.json`（Go、各绑定与 CLI 共享的 Basic v1 golden vectors）；`testdata/format_v1_feature_vectors.json`（seed `42`、`handyid-example-a`、`ai18n` 的 Enhanced 固定向量，覆盖 `6840`/`6841`、`137161`/`137162` 等分段边界与 4–16 最后槽位 `16024522975128986079`，Enhanced 各宽度容量，以及带 error kind 的 Basic/checksum/Enhanced 校验用例）；`testdata/cryptographic_v1_vectors.json`（Cryptographic 模式向量）。在本仓库内，只有 Go 测试（`tests/feature_vectors_test.go`）直接读取 `format_v1_feature_vectors.json`，并由 JS 轻量校验器以逐字复制冻结 checksum v1 表的方式测试相同的默认 alphabet/checksum/Enhanced 用例；其他绑定可以消费发布的文件或测试等价用例。Go 测试 `tests/vectors_test.go`、`tests/feature_vectors_test.go`、`tests/cryptographic_test.go` 校验 Go 契约。若未来引入新 checksum 版本，需同步更新 JS 轻量校验器表、核心与测试。
