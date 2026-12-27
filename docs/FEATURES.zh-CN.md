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

Enhanced 是 V1 上的固定预设，等价于 checksum v1 + Readability（`max_consecutive_same=1, check_checksum_boundary=true`）。矛盾配置（禁用 checksum、允许重复、min<2、max>16）显式报错。Enhanced 不会隐式启用 Ed25519。

容量（默认 20 字符 alphabet）：

- 原 V1 4–12 总长：`4,311,578,947,360,000`
- Checksum 4–12 总长（数据 3–11 位）：`215,578,947,368,000`
- Checksum 4–16 总长：`34,492,631,578,947,368,000`
- Enhanced 4–16（checksum + 禁止相邻相同）：`16,024,522,975,128,986,079`

## 超过 int64 的容量表示：两个 int64 拼装

容量不超过 int64 时使用单个 int64（`High == 0` 且 `Low >= 0`）；超过 int64 时用**两个 int64**拼装：

`value = High * 2^64 + uint64(Low)`（`Low` 为低 64 位二进制补码）。

暂时最多接受两个 int64（非负范围 `0..2^127-1`）；超过则返回 `capacity_overflow` / `ErrCapacityOverflow`。API：Go `Int128{High,Low}` + `CapacityForOptions128`（`CapacityForOptions` 超出 int64 返回 `ErrCapacityOverflow`）；C `handyid_capacity_for_options`（int64）与 `handyid_capacity_for_options_128`（两个 int64 high/low）；Python `capacity_for_options` / `FeatureGenerator.total_slots()`（由两段还原为 Python int）；JS `capacityForOptions`（由两段还原为 BigInt）；C++ `capacityForOptions128` 返回 `handyid::Int128{high,low}`；Java `capacityForOptions128` 返回 `long[]{high,low}`；C# `CapacityForOptions128` 返回 `HandyId.Int128`。

## Checksum（也是 Enhanced 的一部分）

- 仅支持 20 字符 alphabet，其他基数返回 `unsupported_checksum_base`。
- 版本 1：Damm 风格校验字符，固定 20×20 totally anti-symmetric quasigroup（order 4 × order 5 构造，行列均为排列、对角为 0、`Q[Q[c][x]][y] != Q[Q[c][y]][x]` 全部穷举验证）。
- 初始状态绑定总长度：`totalLength % 20`。
- 符号索引按配置的原始 alphabet 顺序（不是 seed shuffle 顺序），checksum 与 seed 无关；错误 seed 仍可能通过 checksum。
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
- 实现：确定性 rank/unrank 受限编码，作用域是**合法最终 ID 空间**（有限状态 DP / Aho-Corasick + 合法 rank 的 affine 置换）。违反任意规则的候选（data/checksum 边界相邻重复、校验字符补全禁用模式、校验字符使单字符次数超限）会在确定性枚举中被跳过，但合法最终 ID 被压缩为连续 rank，映射仍是双射：`decode(encode(slot)) == slot`，不需要数据库，也不需要重试循环；不使用拒绝采样，不做事后字符替换。容量按每个长度段合法字符串数量精确累加；某段容量为 0 返回 `readability_capacity`；超出容量的 slot 返回 `exhausted`。Cryptographic 模式在同一个合法 ID 集合上置换 rank；Ed25519 签名只附加在 Structured Seed 上，不改变或追加到 ID，因此启用签名时生成的 ID 依然满足全部 readability 规则。

说明：`ValidateChecksum` 只校验 checksum 格式与校验位（不需要 Seed，不应用 readability 规则）；`ValidateCode` 会校验所有已启用的格式规则（含 readability）。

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
- API：Go `LoadSeedProfiles`、`ParseSeedProfiles`、`ProfileStore.GetSeedProfile/EncodeWithKeyID/DecodeWithKeyID/DecodeWithFormatVersion/OptionsForProfile`；CLI `-profile-file profiles.json -key-id K001`；各绑定 `profileActiveKeyID/profileEncode/profileDecode`。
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
- Go：`StructureSeed`、`StructureSeedFromMasterSeed`、`GenerateStructuredSeed`、`MigrateLegacySeed`、`ParseStructuredSeed`、`ParseSeed`、`IsStructuredSeed`、`StructuredSeed.Generator/Verify/InspectJSON/Configuration/MasterSeed/SeedValue`。
- 解析拒绝截断、额外字段、非法 hex/base64、非规范配置、hash 不匹配、未知版本/算法/配置字段。
- `ParseSeed`：无标识按 legacy 原样返回；带 `HIDSEED` 标识走结构化解析。把 Structured Seed 字符串传给 `NewWithOptions/NewChecked/ValidateSeed` 时也仅凭标识走结构化路线；显式非零 Options 必须与内嵌配置一致，否则返回 `structured_seed_options_conflict`。
- CLI：`seed generate [-seed MASTER] [feature flags]`、`seed migrate -seed LEGACY`、`seed inspect -seed VALUE [-public-key KEY]`，以及 encode/decode/validate 的 `-structured-seed` 或结构化 `-seed`。

## 可选 Ed25519 签名

独立可选 feature，默认关闭，不属于 Enhanced，不进入 ID，不改变 ID、长度或容量。使用标准库 `crypto/ed25519`（RFC 8032），签名固定 64 字节。

第五字段格式：`ed25519:v1:<key_id_b64url>:<signature_b64url>`。

规范签名输入（所有变长字段使用 u32 大端长度前缀）：
`"HandyID-StructuredSeed-Ed25519-v1" || u32len(alg)||alg || u32len(version)||version || u32len(keyID)||keyID || u32len(core)||core`，其中 `core` 为前四个字段的精确字符串 `master.HIDSEED1.config.hash`（包含 SHA-256，不含签名）。修改 metadata 或 core 后即使重算 SHA-256 也会验签失败。

密钥管理：
- 私钥永不进入 Structured Seed、导出文本、日志或错误信息。
- OS CSPRNG 生成密钥对（`GenerateEd25519KeyPair` / `seed keygen`）；公钥（32 字节）与私钥（64 字节）使用规范 base64url 显式导入导出。
- Key ID 只是被签名的可选 metadata/查找辅助（可用 `Ed25519KeyFingerprint`），不是身份或信任证明。
- Key ID 只是被签名的可选查找辅助；`Ed25519KeyFingerprint` 返回 `ed25519:<base64url(SHA-256(publicKey))>`，但它不是身份或信任证明。
- 验签方必须通过独立可信渠道获得公钥；不可自动信任 seed 内的 Key ID 或未验证公钥。

验证状态：`unsigned`（未签名，不算错误）、`signed_not_verified`（已签名但未提供可信公钥，错误 `trusted_public_key_required`）、`valid`、`invalid`（错误公钥或内容被修改，错误 `signature_verification_failed`），解析错误 `unsupported_signature_algorithm` / `unsupported_signature_version` / `malformed_signature_block`。绝不把无效/不支持签名静默降级为未签名。CLI encode/decode 使用已签名 seed 需要 `-signature-public-key`，除非显式 `-allow-unverified-signature`；无效签名始终失败。`seed remove-signature` 是显式操作并提示移除来源证明。签名/换钥/重签/移除签名都不改变 ID。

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
- CLI：`handyid encode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement after_checksum|before_checksum]` 生成带签名 ID；`handyid decode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement ...]` 验签并恢复 slot。`KEY` 支持 base64url、base64 或 hex。`-producer-signature-length/-placement` 必须配合 `-producer-key`；profile 文件暂不与 `-producer-key` 组合。

### 安全强度与离线验证（重要）

tag 熵不超过 `min(256, log2(C)) <= min(256, length * log2(base))` bit（`base` 为 alphabet 字符数）；readability 约束会使 `C` 小于 `base^length`。

- 默认 **4 位**在默认 base 20 下最多 `20^4 = 160,000` 个桶，约 **17.3 bit**（3 位为 8,000 个，约 13.0 bit）。它只作为在线验证时的轻量级**来源/生产者检查**，依赖严格的失败次数限制/封禁，**不足以安全离线验证**，也不能单独当作攻击防护。
- 若要**安全离线验证并达到足够暴力破解复杂度**，建议至少 **128 bit** tag 熵：`length >= ceil(128 / log2(base))`。默认 base 20 需要 **30 位**（`20^30 ≈ 2^129.7`；29 位约 125.3 bit，低于 128）；base 32 需要 26 位（`2^130`）；base 64 需要 22 位（`2^132`）。readability 约束可能进一步降低 `C` 和有效 bit 数，需要严格 128 bit 余量时请增加长度。HMAC-SHA-256 tag 最多 256 bit 熵，最大长度 32，因此 alphabet 至少 16 个字符才能在支持范围内达到 128 bit。
- 防范在线攻击（重复猜测、撞库、重放、限流、失败 N 次后封禁等）与 tag 长度是**另一个话题**；无论长度多少，都应使用高熵共享密钥、TLS、过期/防重放控制，并实施严格限流与封禁。

## CLI 摘要

- 原命令不变：`encode`、`decode`、`validate`、`alphabet`、`normalize`、`version`。
- Feature 参数：`-checksum`、`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、`-check-checksum-boundary`、`-structured-seed`、`-profile-file`、`-key-id`、`-signature-public-key`、`-allow-unverified-signature`。
- `suggest-corrections -code CODE [...] [-expected-length N] [-include-non-adjacent]`。
- `seed generate|migrate|inspect|keygen|sign|verify|remove-signature`。
- 启用 checksum 时 `-min-length`/`-max-length` 是包含校验位在内的**最终总长度**。

## 各语言绑定

Go、C ABI、C++、Python、JavaScript/WASM、Java、C#、CLI/WASI 均提供可选 feature 封装；具体接口与示例见 `bindings/*/README*.md`。
