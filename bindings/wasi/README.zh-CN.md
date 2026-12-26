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

### 需求场景场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 一个可移植的 WebAssembly 模块，可在任何 WASI preview 1 运行时中运行，并具有与原生
  二进制相同的 JSON CLI 行为。
- 校验错误会报告允许的字母表和长度范围，便于手工录入时核对。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 运行 `validate -trim`；失败时显示包含允许字母表和长度范围的错误消息，
  方便操作员纠正输入。
- **宿主集成：** 从 Shell 脚本或 WASI 宿主调用模块，解析每次调用输出的单个 JSON 对象；
  对超过 `2^53` 的槽位使用 `slot_text`。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子；错误种子的编码
  不会报错，而是解码为另一个槽位。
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
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
```

### 自定义字母表与长度示例

```bash
wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true}

wasmtime handyid-wasi.wasm validate -seed 42 -code ' 4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}

# 使用自定义字母表和长度解码 / 还原原始槽位
wasmtime handyid-wasi.wasm decode -seed 42 -code 3137 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code DC -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code 4R -min-length 2 -max-length 4
# {"code":"4R","ok":true,"slot":1,"slot_text":"1"}

wasmtime handyid-wasi.wasm version
# {"build_version":"v1.0.7","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

### 错误与退出码

- `0`：成功
- `1`：库/校验失败——`validate` 向 stdout 输出
  `{"valid":false,"error":"invalid_code",...}`；其他错误向 stderr 输出
  `{"ok":false,"error":"...","message":"..."}`
- `2`：用法错误（未知命令、错误的标志、多余的参数），JSON 输出到 stderr

错误码：`invalid_seed`、`invalid_alphabet`、`invalid_length`、`exhausted`、
`invalid_code`、`usage`、`error`。

`decode` 和 `validate` 同时输出 `slot`（JSON 数字）和 `slot_text`（十进制字符串）；
从 JavaScript 消费时，对于大于 2^53 的槽位请使用 `slot_text`。

## 特性

- Go 编译的 WASI preview 1 模块；可在不同运行时和宿主间移植
- 人工错误优先的默认字母表 `3457DFHJPRTaefhjnrty`（20 个字符，区分大小写）
- 自定义可打印 ASCII 字母表和长度范围（`1..32`，int64 安全）
- 确定性、可逆、无冲突的核心，与所有其他语言绑定共享
- JSON CLI 输出：`encode`、`decode`、`validate`、`alphabet`、`normalize`、`version`

错误的种子不会被检测出来：另一个种子的格式合法编码会解码为不同的槽位。请按组件上下文
路由编码，并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。

### 可选功能（默认关闭）

Enhanced 模式：`handyid-wasi.wasm encode -seed SEED -slot 1 -enhanced`。
Cryptographic 模式要求高熵 Structured Seed：先用 `handyid seed generate -cryptographic`，再 `handyid encode -structured-seed <seed> -slot 1`；使用 FF1/AES-256 + Cycle Walking 覆盖完整合法 ID 排名域，容量不变；使用该示例 Master Seed 时槽位 1 编码为 `PTPHtneHR3j3`。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

### 功能示例

```bash
WASM=handyid-wasi.wasm

# Enhanced mode: checksum + no adjacent identical characters across the whole ID
wasmtime "$WASM" encode -seed "$SEED" -slot 1 -enhanced
wasmtime "$WASM" decode -seed "$SEED" -code "$CODE" -enhanced

# Suggestions (explicit, never modifies input)
wasmtime "$WASM" suggest-corrections -code "$CODE" -enhanced

# Structured Seed + optional Ed25519 signature
wasmtime "$WASM" seed generate -seed 0123456789abcdef -enhanced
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
