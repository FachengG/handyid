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

- `max_consecutive_same`：数据部分连续相同字符上限；0 表示默认 2（禁止 `RRR`，允许 `RR`）；设为 1 即禁止任意相邻相同字符。
- `max_total_occurrences_per_character`：单字符最大总出现次数（0 不限）。
- `forbidden_patterns`：禁止出现的子串（字符必须在 alphabet 内；规范化时排序去重）。
- `check_checksum_boundary`：需同时启用 checksum，将连续重复限制扩展到 data 与 checksum 连接处；Enhanced 强制为 true 且 `max_consecutive_same=1`，即限制覆盖整个最终 ID。
- 实现：确定性 rank/unrank 受限编码（有限状态 DP / Aho-Corasick + 合法 rank 的 affine 置换）；不使用拒绝采样，不做事后字符替换，无碰撞；容量按每个长度段合法字符串数量精确累加；某段容量为 0 返回 `readability_capacity`。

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

## CLI 摘要

- 原命令不变：`encode`、`decode`、`validate`、`alphabet`、`normalize`、`version`。
- Feature 参数：`-checksum`、`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、`-check-checksum-boundary`、`-structured-seed`、`-profile-file`、`-key-id`、`-signature-public-key`、`-allow-unverified-signature`。
- `suggest-corrections -code CODE [...] [-expected-length N] [-include-non-adjacent]`。
- `seed generate|migrate|inspect|keygen|sign|verify|remove-signature`。
- 启用 checksum 时 `-min-length`/`-max-length` 是包含校验位在内的**最终总长度**。

## 各语言绑定

Go、C ABI、C++、Python、JavaScript/WASM、Java、C#、CLI/WASI 均提供可选 feature 封装；具体接口与示例见 `bindings/*/README*.md`。
