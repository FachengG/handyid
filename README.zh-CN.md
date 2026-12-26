[English](README.md) | 简体中文

<h1 align="center">handyID</h1>
<p align="center"><strong>简短、无歧义、适合人工读写与抄录的短 ID。</strong></p>

很多 ID 最终仍要经过人：**现场贴标的 IoT 设备**、农田地块与农机、外卖与配送小票、服装吊牌，以及户外巡检与维修记录。总有人要把它念出来、手写下来，或在手持终端上重新输入。**handyID 就是为减少这些场景里的人工抄录错误而设计的。**

## 为什么用 handyID

- **为人工识别设计的字符表** — 默认 20 字符（`3457DFHJPRTaefhjnrty`），避开形近字符与易混大小写对，并区分大小写。
- **简短且无碰撞** — 从 4 位开始，长度段用满才增长；同一长度段内是一一对应映射，无需数据库、无需碰撞重试。
- **确定且可逆** — 相同 Seed + 槽位永远生成相同 ID，解码可在本地还原原始槽位。
- **没有 Seed 就难以预测** — ID 不是顺序流水号，也不是随机猜测。高熵且保密的 Seed 驱动确定性的置换映射；**不知道 Seed 的攻击者无法预测下一个 ID**，也难以枚举序列。需要不可预测性时请使用高熵 Seed（例如 128 位随机值）并妥善保密；如果没有保密需求，使用常用、好记的 Seed 也完全没问题。
- **按需提供人工纠错与来源验证** — Checksum、Readability 规则、候选纠错、本地 Profile、可移植 Structured Seed、可选 Ed25519 签名都可用，但**默认全部关闭**。

## 三种使用方式

### 1. 极简模式 — 经典、最简单的用法

适合：脚本、嵌入式设备，或只想用最少概念获得短且确定的 ID 的开发者。这就是原 Tutorial 的极简用法。

```go
// 如果需要不可预测性，请保密并使用高熵 Seed；
// 没有保密需求时，用常用、好记的 Seed 也完全没问题。
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1)                  // 简短易读的 ID
slot, _ := g.DecodeSlot(code)               // 1
```

```python
from handyid import HandyID
h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)
assert h.decode(code) == 1
```

```bash
handyid encode -seed "use-a-high-entropy-seed" -slot 1
handyid decode -seed "use-a-high-entropy-seed" -code "<code>"
```

不会自动启用任何东西：没有校验位、没有可读性过滤、不需要 Profile。

### 2. Enhanced 模式 — 一个开关，减少人工录入错误

适合：标签、小票、现场录入等容易输错或写反字符的场景。只需设置 `enhanced=true`，即可获得一套合理的固定配置，无需逐个了解细项：

- 默认总长度 **4–16** 位（长度包含末尾校验位）；
- 末尾 1 位 **checksum**（radix-20 Damm 风格），用于检测误键与相邻写反；
- 整个最终 ID（包括 checksum 边界）**不允许相邻相同字符**；
- 启用后会重新计算实际可用容量。

```go
g, _ := handyid.NewWithOptions(seed, handyid.EnhancedOptions()) // 或 Options{Enhanced: true}
```

```python
from handyid import FeatureGenerator
g = FeatureGenerator(seed, enhanced=True)
```

```js
const code = handyid.encodeWithFeatures(seed, 1n, undefined, { enhanced: true });
```

```bash
handyid encode -seed "$SEED" -slot 1 -enhanced
```

JSON 配置：`{"enhanced":true}`。Checksum 只用于发现意外输入错误，不是加密，不能验证 Seed，也不是签名。

### 3. 按需组合 — 部分增强，默认全部关闭

适合：有特定要求的应用。每项额外能力都是独立可选 feature，**不显式开启就不会生效**：

- **仅 Checksum**：`{"checksum":{"enabled":true,"version":1}}`，长度包含校验位。
- **Readability 规则**：限制连续相同字符、单字符出现次数或禁用模式；采用确定且可逆的受限编码，可精确计算容量。`enhanced=true` 只是“checksum + 该预设”的组合。
- **候选纠错**：显式调用，返回通过 checksum/readability 校验的候选；不会自动修改输入，也不会替你挑选歧义候选。
- **本地 Profile**：本地 JSON 文件，通过显式 `key-id` 选择历史 Seed；不需要服务器或云端密钥管理。
- **Structured Seed**：一个可复制保存的字符串，包含 **128-bit Master Seed**、HKDF-SHA-256 派生的编码 Seed、完整规范化配置和 SHA-256 完整性校验；日后导入即可恢复完全一致的编码行为。
- **可选 Ed25519 签名**（独立于 Enhanced，默认关闭）：用独立可信公钥验证 Structured Seed 的来源。签名不改变 ID、长度或容量，私钥永远不会写入 Seed。

格式、配置结构、命令行/各语言操作、容量与安全边界见 [可选功能、配置与操作说明](docs/FEATURES.zh-CN.md)。

## 一句话安全提示

请把 Seed 当作秘密。高熵 Seed 使不知道它的攻击者无法预测下一个 ID；不要在高安全场景使用过短、可猜测或公开的 Seed。可选 checksum 只检测意外输入错误；SHA-256 只检测 Structured Seed 的意外损坏；Ed25519（开启时）只在用独立可信公钥验签时证明持有签名私钥。它们都不会加密 Seed，也不会自动证明现实身份。handyID ID 是标识符，不是加密或访问控制凭据。

## 文档

- [可选功能、配置与操作（中文）](docs/FEATURES.zh-CN.md) · [Optional Features & Operations](docs/FEATURES.md)
- [Go API 参考](docs/GO-API.md)
- [Bindings 总览](bindings/README.zh-CN.md) · 各语言指南：[CLI](bindings/cli/README.zh-CN.md) · [Python](bindings/python/README.zh-CN.md) · [JavaScript/TypeScript](bindings/js/README.zh-CN.md) · [C](bindings/c/README.zh-CN.md) · [C++](bindings/cpp/README.zh-CN.md) · [Java](bindings/java/README.zh-CN.md) · [C#](bindings/csharp/README.zh-CN.md) · [WASI](bindings/wasi/README.zh-CN.md)
- [设计文档](DESIGN.md) · [安全说明](SECURITY.md) · [变更日志](CHANGELOG.md) · [贡献指南](CONTRIBUTING.md)

## 许可证

MIT — 见 [LICENSE](LICENSE)。

## 联系方式

由 **Facheng Guo** 创建并维护。

- LinkedIn：[linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 问题反馈与功能请求：[GitHub Issues](https://github.com/FachengG/handyid/issues)
