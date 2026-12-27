[English](README.md) | 简体中文

# handyID CLI

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错——
从任何语言通过 JSON 命令行工具调用。**

`handyid` 命令行工具是从同一份 Go 核心编译的静态链接二进制。无需运行时，也无需共享库：
下载对应平台的 zip 包，运行二进制，并解析每次调用输出的一个 JSON 对象。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写 ID 容易看错。** 物联网标签、外卖小票、农场设备、服装标签以及配送或巡检单上
  的 ID 需要人工转抄；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k` 等
  大小写字母对很容易混淆。
- **静默的不匹配。** 打错一个字符后可能仍得到一个看起来合理的编码，却解码为另一个
  槽位；往往要等到设备、订单或记录对不上时才发现。
- **现场没有数据库。** 现场脚本、自助终端和离线终端无法总是联网查询 ID 的含义。
- **多语言运维环境。** Shell 脚本、遗留工具和不同语言的服务需要统一的格式，又不希望
  到处引入语言绑定。

### 需求场景场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 静态单文件 CLI，输出 JSON，无运行时或共享库依赖，任何语言都可以通过子进程调用。
- 校验时去除首尾空白、保留大小写，并报告允许的字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 运行 `validate -trim`；返回 `invalid_code` 时，将消息（包含允许的
  字符和长度范围）展示给操作员。
- **脚本集成：** 解析每次调用输出的单个 JSON 对象；对于超过 `2^53` 的槽位，使用
  `slot_text`（十进制字符串）而不是 JSON 数字。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子；错误种子的编码
  不会报错，而是解码为另一个槽位。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、Java、
  C#、C/C++ 和 WASI 中工作，并由共享的黄金测试向量验证。

```bash
# 创建：种子 42、槽位 42 -> {"code":"JaD3","ok":true}
handyid encode -seed 42 -slot 42

# 之后手工录入：去除首尾空白并校验。
handyid validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}

# 非法输入以状态码 1 退出，并输出列出允许字符的消息。
handyid validate -seed 42 -code JaD3x
```

## 支持的平台

- 广泛的 OS 平台原生静态 CLI 二进制矩阵，CPU 仅支持 amd64 / arm64：
  - macOS / darwin：amd64（Intel）、arm64（Apple Silicon）
  - Linux：amd64、arm64
  - Windows：amd64、arm64
  - FreeBSD：amd64、arm64
  - OpenBSD：amd64、arm64
  - NetBSD：amd64、arm64
  - Solaris amd64、illumos amd64、DragonFly BSD amd64
- 每个发布 zip 包含对应平台二进制和文档；release 打包步骤会校验
  `BUILD-INFO.txt` 中记录的所有 CLI 目标均已产出；更旧的平台可从源码构建：
  https://github.com/FachengG/handyid

## 发布 zip 包布局

```text
handyid-cli-<version>-<os>-<arch>/
  handyid-<os>-<arch>[.exe]
  README.txt
  README.md
  README.zh-CN.md
```

## 命令与可发现性

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid suggest-corrections -code CODE [...]
handyid seed generate|migrate|inspect|keygen|sign|verify|remove-signature [...]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help [COMMAND]             # 或 handyid <command> -h / --help
```

每个成功子命令向 stdout 输出一个 JSON 对象；用法/库错误输出 JSON 错误对象到 stderr
并分别使用退出码 `2`/`1`。`decode` 和 `validate` 同时包含 `slot`（数字）与
`slot_text`（十进制字符串），方便 JavaScript 调用方在超过 2^53 时避免精度损失。
`handyid help`、`handyid <command> -h` 与 `handyid seed <subcommand> -h` 以人类可读
格式向 stdout 输出标志与示例（退出码 0），方便脚本和 AI Agent 查看能力；CLI 不使用
交互式提示。

示例：

```bash
handyid --help
handyid help encode
handyid help seed sign
handyid seed sign -h
```

## 示例

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}

handyid version
# {"build_version":"v1.0.8","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

自定义字母表和长度范围的用法与 Go API 相同：

```bash
handyid alphabet -seed 42 -alphabet 0123456789ABCDEF
# {"alphabet":"46213DCBA87590EF","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

handyid encode -seed 42 -slot 401 -min-length 2 -max-length 4
# {"code":"43R","ok":true}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true}

handyid validate -seed 42 -code '  4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}
```

非法输入示例：

```bash
handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit: 1

handyid encode -seed 42 -slot 1 -min-length 5 -max-length 3
# stderr: {"error":"invalid_length","message":"handyid: invalid length bounds: lengths must satisfy 1 <= min <= max <= 32 (got 5..3)","ok":false}
# exit: 1
```

退出码：`0` 成功（包括对合法编码执行 `validate`）；`1` 库/校验失败；`2` 用法错误
（未知命令、错误的标志、多余的参数）。

错误码：`invalid_seed`、`invalid_alphabet`、`invalid_length`、`exhausted`、
`invalid_code`、`usage`、`error`。

## 特性

- Go 编译的确定性、可逆、无冲突 ID 核心
- 人工错误优先的默认字母表 `3457DFHJPRTaefhjnrty`（20 个字符，区分大小写）
- 自定义可打印 ASCII 字母表和长度范围（`1..32`，int64 安全）
- JSON 输出可供任何语言使用；无运行时依赖
- 支持对用户输入的编码使用 `-trim`；从不折叠大小写

错误的种子不会被检测出来：另一个种子的格式合法编码会解码为不同的槽位。请按组件上下文
路由编码，并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。

### 可选功能（默认关闭）

Enhanced 模式：`handyid encode -seed SEED -slot 1 -enhanced`。
Cryptographic 模式要求高熵 Structured Seed：先用 `handyid seed generate -cryptographic`，再 `handyid encode -structured-seed <seed> -slot 1`；使用 FF1/AES-256 + Cycle Walking 覆盖完整合法 ID 排名域，容量不变；使用该示例 Master Seed 时槽位 1 编码为 `PTPHtneHR3j3`。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

### 功能示例

```bash
# Enhanced mode: checksum + no adjacent identical characters across the whole ID
handyid encode -seed "$SEED" -slot 1 -enhanced
handyid decode -seed "$SEED" -code "$CODE" -enhanced

# Suggestions (explicit, never modifies input)
handyid suggest-corrections -code "$CODE" -enhanced

# Structured Seed + optional Ed25519 signature
handyid seed generate -seed 0123456789abcdef -enhanced
handyid seed keygen
handyid seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
handyid seed verify -seed "$SIGNED" -public-key "$PUBLIC"
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md

以下可选功能默认关闭：`-checksum`、`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、`-check-checksum-boundary`、`-structured-seed`、`-profile-file`、`-key-id`、`-signature-public-key`、`-allow-unverified-signature`、`-producer-key`、`-producer-signature-length`、`-producer-signature-placement`。

其他命令：`suggest-corrections`、`seed generate|migrate|inspect|keygen|sign|verify|remove-signature`。启用 checksum 时长度参数表示包含校验位的最终总长度。详见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。


## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- 格式规范：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
