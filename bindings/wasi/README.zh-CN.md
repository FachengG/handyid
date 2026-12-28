[English](README.md) | 简体中文

# handyID for WASI（`wasip1/wasm`）

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错——
以可移植的 WebAssembly 模块形式提供。**

该产物是用 Go 为 **WASI preview 1**（`GOOS=wasip1 GOARCH=wasm`）编译的 `handyid` CLI。
它可在任何 WASI preview 1 运行时（wasmtime、wazero、WasmEdge、Node `node:wasi`）中
运行，无需平台原生二进制。

核心运算（SHA-256 推导的字母表洗牌和默认四轮 Feistel 置换，或 `cryptographic=true` 时的 FF1/AES-256 + Cycle Walking）被编译为 WebAssembly，提供
确定性、无冲突、可逆的 ID，且无运行时随机数。不捆绑 WASI 运行时：请提供你自己偏好的
运行时。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写的现场 ID 容易出错。** 物联网标签、农场记录、外卖小票、服装标签、配送单和
  巡检记录需要人工抄写；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k` 等
  大小写字母对容易混淆。
- **错误不易察觉。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或
  记录对不上时才发现不匹配。
- **可移植性与离线使用。** 现场终端、插件沙箱和边缘设备无法总是运行原生二进制，也无法
  联网查询数据库来解析 ID。
- **跨平台偏差。** 为每种宿主分别实现 ID 逻辑会产生互不兼容的编码。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 一个可移植的 WebAssembly 模块，可在任何 WASI preview 1 运行时中运行，并具有与原生
  二进制相同的 JSON CLI 行为。
- 校验错误会报告允许的字母表和长度范围，便于手工录入时核对。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 运行 `validate -trim`；失败时显示包含允许字母表和长度范围的错误消息，
  方便操作员纠正输入。
- **宿主集成：** 从 Shell 脚本或 WASI 宿主调用模块，解析每次调用输出的单个 JSON 对象；
  对超过 `2^53` 的槽位使用 `slot_text`。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子。Seed 映射是
  命名空间绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝
  跨 Seed 编码，请启用可选短生产者签名，并按 Seed/组件使用独立密钥（`-producer-key`；
  参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、Java、
  C#、C/C++ 和 CLI 中工作，并由共享的黄金测试向量验证。

```bash
# 创建：种子 42、槽位 42 -> {"code":"JaD3","ok":true}
wasmtime handyid-wasi.wasm encode -seed 42 -slot 42

# 之后手工录入：去除首尾空白并校验。
wasmtime handyid-wasi.wasm validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}
```

## 要求

- WASI preview 1 运行时，例如 `wasmtime`、`wasmer`、`wazero`、`WasmEdge`，或带
  `node:wasi` 的 Node.js
- 每个版本支持当前的 WASI preview 1 运行时；更旧的运行时可从源码构建该模块：
  https://github.com/FachengG/handyid

## 发布 zip 包布局

```text
handyid-wasi-<version>/
  handyid-wasi.wasm
  README.txt
  README.md
  README.zh-CN.md
```

## 用法

WASI 模块与原生二进制是同一个 CLI，输出 JSON。将模块传给 WASI 运行时：

```bash
wasmtime handyid-wasi.wasm encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

wasmtime handyid-wasi.wasm decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime handyid-wasi.wasm validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

wasmtime handyid-wasi.wasm alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

wasmtime handyid-wasi.wasm normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

### 命令

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid suggest-corrections -code CODE [...]
handyid seed generate -seed MASTER [feature flags]
handyid seed generate-plain
handyid seed migrate -seed LEGACY [feature flags]
handyid seed inspect -seed SEED_OR_STRUCTURED [-public-key KEY]
handyid seed keygen
handyid seed sign -seed STRUCTURED -private-key KEY [-key-id ID]
handyid seed verify -seed STRUCTURED [-public-key KEY]
handyid seed remove-signature -seed STRUCTURED
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help [COMMAND]
```

### 自定义字母表与长度示例

```bash
ALPHABET=0123456789ABCDEF

wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet "$ALPHABET"
# {"code":"3137","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet "$ALPHABET" -min-length 2 -max-length 4
# {"code":"DC","ok":true}

wasmtime handyid-wasi.wasm validate -seed 42 -code ' 4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}

# 使用自定义字母表和长度解码 / 还原原始槽位
wasmtime handyid-wasi.wasm decode -seed 42 -code 3137 -alphabet "$ALPHABET"
# {"code":"3137","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code DC -alphabet "$ALPHABET" -min-length 2 -max-length 4
# {"code":"DC","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code 4R -min-length 2 -max-length 4
# {"code":"4R","ok":true,"slot":1,"slot_text":"1"}

wasmtime handyid-wasi.wasm version
# {"build_version":"v1.0.9","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

### 错误与退出码

- `0`：成功
- `1`：库/校验失败——`validate` 遇到非法编码时向 stdout 输出
  `{"code":"579d","error":"invalid_code","message":"...","valid":false}`（退出码 1）；
  其他错误向 stderr 输出 `{"ok":false,"error":"...","message":"..."}`
- `2`：用法错误（未知命令、错误的标志、多余的参数），向 stderr 输出 JSON，例如
  `{"ok":false,"error":"usage","message":"..."}`

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit: 1
```

错误码包括核心与功能错误值：`invalid_seed`、`invalid_alphabet`、`invalid_length`、
`exhausted`、`invalid_code`、`invalid_character`、`checksum_mismatch`、
`checksum_not_enabled`、`unsupported_checksum_base`、`unsupported_checksum_version`、
`readability_violation`、`invalid_readability`、`readability_capacity`、
`invalid_structured_seed`、`structured_seed_options_conflict`、
`cryptographic_seed_required`、`signature_not_enabled`、`id_signature_key_required`、
`id_signature_verification_failed`、`invalid_id_signature_key`、
`invalid_id_signature_length`、`invalid_id_signature_placement`、`capacity_overflow`、
`usage` 以及通用兜底 `error`。Structured Seed、profile 与 Ed25519 辅助命令还会报告
`invalid_master_seed`、`trusted_public_key_required`、`signature_verification_failed`、
`invalid_private_key`、`invalid_public_key`、`profile_required`、`unknown_key_id`、
`invalid_profile` 等错误值；完整映射见 CLI 错误分类与[可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。

`decode` 和 `validate` 同时输出 `slot`（JSON 数字）和 `slot_text`（十进制字符串）；
从 JavaScript 消费时，对于大于 2^53 的槽位请使用 `slot_text`。

## 特性

- Go 编译的 WASI preview 1 模块；可在不同运行时和宿主间移植
- 人工错误优先的默认字母表 `3457DFHJPRTaefhjnrty`（20 个字符，区分大小写）
- 自定义可打印 ASCII 字母表和长度范围（`1..32`，int64 安全）
- 确定性、可逆、无冲突的核心，与所有其他语言绑定共享
- JSON CLI 输出：`encode`、`decode`、`validate`、`suggest-corrections`、`seed` 子命令、`alphabet`、`normalize`、`version`

Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的格式合法编码在当前 Seed
下会解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。若必须拒绝来自其他组件/Seed 的
编码，请启用可选短生产者签名，并为每个 Seed/组件使用独立的生产者密钥（`-producer-key`；
错误密钥或被篡改的 tag 会以 `id_signature_verification_failed` 失败）。注意 checksum
与 Seed 无关，多个 Seed 共用同一生产者密钥时错误 Seed 的编码仍会验签成功并解码为另一个
槽位，请按组件隔离或派生密钥。Structured Seed 来源请使用由可信公钥验证的 Ed25519 签名。
4 位 tag（base 20 下约 17.3 bit）是轻量级在线检查；离线验证需要至少 128 bit tag 熵
（base 20 下为 30 位）或 Ed25519。参见[错误 Seed 的编码与如何拒绝](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

### 可选功能（默认关闭）

Enhanced 模式：`handyid-wasi.wasm encode -seed SEED -slot 1 -enhanced`。
Cryptographic 模式要求高熵 Structured Seed：先用 `handyid seed generate -cryptographic`，再 `handyid encode -structured-seed <seed> -slot 1`；使用 FF1/AES-256 + Cycle Walking 覆盖完整合法 ID 排名域，容量不变。使用固定 Master Seed `000102030405060708090a0b0c0d0e0f`（`seed generate -seed "$MASTER" -cryptographic`）时，槽位 1 编码为 `PTPHtneHR3j3`；不带 `-seed` 运行 `seed generate -cryptographic` 会使用新的随机 CSPRNG 材料，因此产生不同的 Structured Seed 和不同（随机）的编码。使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

```bash
WASM=handyid-wasi.wasm
MASTER=000102030405060708090a0b0c0d0e0f
CRYPTO_STRUCTURED=$(wasmtime "$WASM" seed generate -seed "$MASTER" -cryptographic | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')
wasmtime "$WASM" encode -structured-seed "$CRYPTO_STRUCTURED" -slot 1
# {"code":"PTPHtneHR3j3","ok":true}
```

### 功能示例

WASI 模块与原生 CLI 使用同一份 CLI 源码、相同的参数和 JSON 输出。
以下示例都使用种子 `42`、槽位 `1`，以及共享演示 producer 密钥
`AAECAwQFBgcICQoLDA0ODw`（字节 `0x00..0x0f`，base64url 形式）。使用 `-producer-key`
时请始终传入 base64url 形式：CLI 会优先尝试 base64url，再尝试 base64/hex，因此像
`000102030405060708090a0b0c0d0e0f` 这样看起来像 hex 的字符串会先被按 base64url 解码。

```bash
WASM=handyid-wasi.wasm
KEY=AAECAwQFBgcICQoLDA0ODw

# 基础格式（默认）：槽位 1 -> "y4PR"
wasmtime "$WASM" encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

# 对齐范围（最小 5、最大 13 总长度；4 个数据字符 + 1 个校验位）的校验和：-> "y4PRf"
wasmtime "$WASM" encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

# 默认范围（4..12 总长度；3 个数据字符 + 1 个校验位）的校验和：-> "43Ra"
wasmtime "$WASM" encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

# Enhanced（校验和 + 不允许相邻相同字符，总长度 4..16）：-> "r4JF"
wasmtime "$WASM" encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

# 短 producer 签名标签（4 字符，默认范围）：-> "y4PRT3TD"
wasmtime "$WASM" encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}

# 校验和 + producer 签名（默认布局 after_checksum）：-> "y4PRfT3TD"
wasmtime "$WASM" encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}

# 相同布局，签名放在校验和之前：-> "y4PRT3TDf"
wasmtime "$WASM" encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

# 解码验证：仅签名、after_checksum、before_checksum 都应还原为槽位 1
wasmtime "$WASM" decode -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime "$WASM" decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime "$WASM" decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

# 建议修正（显式操作，不修改输入）
wasmtime "$WASM" suggest-corrections -code y4PF -enhanced
# {"input":"y4PF","status":"MULTIPLE_CANDIDATES","candidates":[{"code":"j4PF","operation":"substitution","position":1,"character":"j"},{"code":"y7PF","operation":"substitution","position":2,"character":"7"},{"code":"y4HF","operation":"substitution","position":3,"character":"H"},{"code":"y4PR","operation":"substitution","position":4,"character":"R"}],"count":4,"unique":false,"checksum_validated":true}
```

### 校验 producer 签名 ID

`validate` 也支持校验 producer 签名 ID：传入 `-producer-key`（建议使用 base64url）。有效
签名响应包含 `valid: true`、`code`、`slot`、`slot_text`、`format_version`、`checksum_ok`、
`readability_ok`、`checksum`、`length`、`data_length`、`checksum_version`、
`signature_ok: true` 和 `tag`（若配置来自 Structured Seed，还包含
`structured_seed: true`）。`length` 与 `data_length` 是不含 producer 签名标签的核心 ID
长度。

```bash
WASM=handyid-wasi.wasm
KEY=AAECAwQFBgcICQoLDA0ODw

wasmtime "$WASM" validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

wasmtime "$WASM" validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

# 错误密钥（或篡改/期望签名的无签名输入）向 stdout 输出 valid:false JSON，退出码 1。
wasmtime "$WASM" validate -seed 42 -code y4PRT3TD -producer-key AQECAwQFBgcICQoLDA0ODw
# stdout: {"code":"y4PRT3TD","error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed","valid":false}
# exit: 1
```

在通过标志配置的命令中，`-producer-key` 既启用签名校验也提供密钥；不传时签名功能关闭，
编码会按普通（未签名）ID 解码。对于内嵌配置已启用 producer 签名的 Structured Seed，
签名布局默认已生效：省略 `-producer-key` 会向 stderr 输出 `id_signature_key_required`
（退出码 1）；格式错误/无签名/签名不匹配的输入会向 stdout 输出 `valid:false` JSON
（退出码 1），错误值为 `id_signature_verification_failed`（核心载荷非法时也可能是
`invalid_length`、`invalid_character`、`checksum_mismatch` 或 `readability_violation`
等编码错误）。

```bash
WASM=handyid-wasi.wasm
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(wasmtime "$WASM" seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

wasmtime "$WASM" encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# {"code":"4fy4nff3","ok":true}

wasmtime "$WASM" validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}

wasmtime "$WASM" validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3
# stderr: {"ok":false,"error":"id_signature_key_required","message":"handyid: signature key required; use SignSlot/VerifySignedID"}
# exit: 1
```

`-producer-key` 不能在 `encode`、`decode` 或 `validate` 中与 `-profile-file` 组合：CLI 会
报告用法错误 `-producer-key is not supported with -profile-file`（退出码 2）。
`suggest-corrections` 不拒绝该组合，也不校验 producer 签名。

**无种子校验：** 提供 `-checksum` 或 `-enhanced` 等功能标志但不提供 `-seed`/profile 时，
`validate` 执行无种子的格式/功能校验，响应中省略 `slot`/`slot_text`；不带任何功能标志的
Basic 校验仍需要 `-seed`。无种子 API 也可在 Go（`handyid.ValidateCode` /
`handyid.ValidateEnhancedCode`，以及先裁剪再校验的 `*Normalized` 辅助函数）和 JS
轻量校验器（`handyid/validate`）中使用。校验按固定顺序执行并在首个失败处停止：长度、
字符、checksum（启用时）、readability（启用时）。

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" validate -code 43Ra -checksum
# {"checksum":"a","checksum_ok":true,"checksum_version":1,"code":"43Ra","data_length":3,"format_version":1,"length":4,"readability_ok":true,"valid":true}
```

### 种子命令

`seed inspect -seed VALUE [-public-key KEY]` 解析 legacy 或 Structured Seed，并输出一个
包含分类及派生功能/容量元数据的 JSON 对象：

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" seed inspect -seed 42
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}
```

首尾空白只做报告、不会被裁剪，因此带首尾空白的 plain seed 仍为 `valid`，但不是
`plain_ready`：

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" seed inspect -seed ' 42 '
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":true,"ok":true,"plain_ready":false,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}
```

对于 Structured Seed，`inspect` 保留 Structured Seed 元数据（`kind: "structured"`、
`structured: true`、version/identifier、`profile`、`algorithm`、`hash`/`hash_valid`、
`configuration`、`signature_present` 与 `signature_status`），并添加相同的派生字段：

```bash
WASM=handyid-wasi.wasm
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(wasmtime "$WASM" seed generate -seed "$MASTER" -enhanced | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')
wasmtime "$WASM" seed inspect -seed "$STRUCTURED"
# {"algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","checksum":true,"configuration":{"format_version":1,"profile":"enhanced","algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","min_length":4,"max_length":16,"features":{"checksum":{"enabled":true,"version":1},"readability":{"enabled":true,"max_consecutive_same":1,"max_total_occurrences_per_character":0,"forbidden_patterns":[],"check_checksum_boundary":true},"candidate_correction":{"enabled":false}}},"cryptographic":false,"encoding":"v1","enhanced":true,"hash":"b0a49ceccf15f74040a74c5d4067f93a226b96cfa8bfe9d57c78a1f2aa84a515","hash_valid":true,"identifier":"HIDSEED1","kind":"structured","legacy":false,"max_length":16,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":false,"producer_signature":false,"profile":"enhanced","readability":true,"signature_present":false,"signature_status":"unsigned","structured":true,"total_slots":0,"total_slots_overflows_int64":true,"total_slots_text":"16024522975128986079","valid":true,"version":1}
```

新增字段含义：

- `valid` —— 可分类的合法 legacy/structured 条目；带首尾空白的 plain seed 仍为
  `valid`，同时 `needs_trim: true`。
- `needs_trim` —— 原始字符串含有首尾空白（或为空白）。
- `plain_ready` —— 当且仅当 `kind` 为 `legacy`、`valid` 为 true 且 `needs_trim` 为
  false 时为 true（无需裁剪即可用于严格 plain seed 场景）。
- `profile`（`basic`、`enhanced` 或 `custom`）、`alphabet` 与 `min_length`/`max_length`
  （总 ID 长度范围；启用 checksum 时包含校验位）。
- `checksum`、`readability`、`enhanced` —— 生效的可选功能；Enhanced 同时意味着启用
  checksum 与 readability。
- 容量超出 `int64` 时 `total_slots` 为 `0`；`total_slots_text` 是精确十进制容量
  （plain Basic 为 `4311578947360000`，Enhanced 4–16 为 `16024522975128986079`），
  `total_slots_overflows_int64` 表示 `total_slots` 是否溢出。

已签名种子还会包含 `signature_algorithm`、`signature_version` 与 `signature_key_id`；
传入 `-public-key` 时会验证签名并添加 `signature_verified`（同时更新
`signature_status`）。

**签名注意事项：** `valid: true` 加上 `signature_present: true` 并不表示 Ed25519
签名已经验证。不传 `-public-key` 时，被篡改的签名块仍可能报告 `valid: true`、
`signature_present: true` 与 `signature_status: "signed_not_verified"`；传入
`-public-key` 时，被篡改的签名会报告 `signature_verified: false` 与
`signature_status: "invalid"`（种子内容本身仍为 `valid: true`）。请使用
`seed verify -public-key`、`ParseVerifiedStructuredSeed` 或
`VerifySignature(...).RequireValid()` 确认来源。

格式错误或仅含空白的种子以退出码 1 失败，并向 stderr 输出 JSON 错误（错误值为
`invalid_structured_seed` 或 `invalid_seed`；缺少或为空的 `-seed` 属于用法错误，退出码
2，消息为 `-seed is required`）。

`seed generate-plain` 不接受任何标志，每次生成一个新的 plain seed：来自 16 个随机字节的
32 个小写十六进制字符。代表性输出如下（每次调用值都随机）：

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" seed generate-plain
# {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
```

Plain seed 用于 Basic 命名空间/置换随机化，**不是**密钥，也不能用于 Cryptographic 模式
（该模式要求 Structured Seed）。Basic 与 Enhanced 映射在种子和选项固定时是确定性的，
因此请将种子与已存储 ID 一起持久化。`seed generate -seed MASTER` 在 Master 材料和标志
相同时每次产生相同的 Structured Seed；不带 `-seed` 的 `seed generate` 和
`seed generate-plain` 每次使用新的 CSPRNG 材料。`seed generate-plain` 拒绝任何标志。

### Structured Seed：功能配置内嵌在种子中

使用 `-structured-seed`（或 structured 形状的 `-seed`）时，字母表、长度范围、功能配置以及
producer 签名布局都已内嵌在 Structured Seed 中。CLI 会把与 Structured Seed 组合的**所有**
显式功能/字母表/长度标志都视为用法错误（退出码 2）并拒绝：`-seed`、`-alphabet`、
`-min-length`、`-max-length`、`-checksum`、`-checksum-version`、`-enhanced`、
`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、
`-forbidden-pattern`、`-check-checksum-boundary`、`-candidate-correction`、
`-profile-file`、`-key-id`、`-producer-signature-length` 以及
`-producer-signature-placement`。确切的错误消息为
`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`
（对于 structured 形状的 `-seed`，则为
`a structured -seed cannot be combined with explicit feature/alphabet/length flags`）。
`-producer-key` 与签名验证策略标志（`-signature-public-key`、
`-allow-unverified-signature`）仍然允许。

`encode`、`decode` 与 `validate` 的预检会在标志依赖检查之前判断此 Structured Seed 冲突，
因此单独带 `-checksum-version`、`-producer-signature-length` 或
`-producer-signature-placement` 搭配 Structured Seed 时，也会报告同一冲突消息。
`suggest-corrections` 没有 `-seed` 标志，使用较短的错误消息
`-structured-seed cannot be combined with explicit feature/alphabet/length flags`；在该
命令中，没有 `-checksum` 的 `-checksum-version` 会先报告 `-checksum-version requires -checksum`。

```bash
WASM=handyid-wasi.wasm
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(wasmtime "$WASM" seed generate -seed "$MASTER" -readability -max-consecutive-same 1 | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

# 编码/解码只需要 Structured Seed；readability max_consecutive_same=1 已内嵌其中。
wasmtime "$WASM" encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"hRtf","ok":true}

wasmtime "$WASM" decode -structured-seed "$STRUCTURED" -code hRtf
# {"code":"hRtf","ok":true,"slot":1,"slot_text":"1"}

# 内嵌的 readability 规则会自动生效（退出码 1，JSON 输出到 stderr）。
wasmtime "$WASM" decode -structured-seed "$STRUCTURED" -code TTTT
# stderr: {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}

# 同时传入显式功能开关会被拒绝（退出码 2，JSON 输出到 stderr）。
wasmtime "$WASM" encode -structured-seed "$STRUCTURED" -slot 1 -readability
# stderr: {"ok":false,"error":"usage","message":"-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags"}
```

Structured Seed 的可选 Ed25519 签名：

```bash
WASM=handyid-wasi.wasm
wasmtime "$WASM" seed keygen
wasmtime "$WASM" seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
wasmtime "$WASM" seed verify -seed "$SIGNED" -public-key "$PUBLIC"
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md

WASI CLI 由同一份 `cmd/handyid` 源码构建，提供与 CLI 指南及 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md) 中相同的 feature 参数和 `seed` / `suggest-corrections` 子命令。所有可选功能默认关闭；未开启时行为不变。


## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- 原生 CLI 指南：https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md
- 格式规范：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
