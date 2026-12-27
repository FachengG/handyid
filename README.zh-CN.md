[English](README.md) | 简体中文

<h1 align="center">handyID</h1>

<p align="center">
  <strong>简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制、<br/>
  口述和重新录入时更少出错。</strong>
</p>

<p align="center">
  <a href="https://github.com/FachengG/handyid/actions/workflows/ci.yml"><img src="https://github.com/FachengG/handyid/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/FachengG/handyid/actions/workflows/release.yml"><img src="https://github.com/FachengG/handyid/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/handyid"><img src="https://pkg.go.dev/badge/github.com/FachengG/handyid.svg" alt="Go Reference"></a>
  <a href="https://golangci-lint.run/"><img src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb" alt="Linted with golangci-lint"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.18%20to%201.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.18 to 1.27+">
</p>

## 为什么需要 handyID

> 许多标识符本是为机器设计的，却仍然要经过人之手：**现场贴标的物联网（IoT）设备**
> 是主要应用场景，此外还有农田地块与设备、外卖及餐饮配送订单小票、服装标签，以及
> 需要手抄的户外配送、维护和巡检记录等。最终总有人要阅读、书写、口述或重新录入
> 这些 ID。**handyID 致力于减少这些环节中的人工转录错误。**

`handyID` 是一套确定性、可逆的标识符系统——**为人类设计，而不仅仅是为机器设计的
标识符**。编码默认从 4 个字符开始，使用专为清晰书写和口述而挑选的、无易混淆字形的
字母表，并且无需数据库即可还原为原始槽位。字母表和长度范围都只是默认值，你可以自行
定制。

<table align="center">
  <thead>
    <tr>
      <th align="center">顺序计数器</th>
      <th align="center">随机大小写可能出现的例子</th>
      <th align="center">handyID（种子 42）</th>
    </tr>
  </thead>
  <tbody>
    <tr><td align="center">1001</td><td align="center"><code>9gg9</code></td><td align="center"><code>HnJT</code></td></tr>
    <tr><td align="center">1002</td><td align="center"><code>1l9g</code></td><td align="center"><code>j5T4</code></td></tr>
    <tr><td align="center">1003</td><td align="center"><code>0O6b</code></td><td align="center"><code>aRar</code></td></tr>
    <tr><td align="center">1004</td><td align="center"><code>KkCc</code></td><td align="center"><code>4eey</code></td></tr>
  </tbody>
</table>

随机字符串可能包含易混淆字形和大小写字母对（`9gg9`、`1l9g`、`0O6b`、`KkCc`）；
默认的 handyID 字母表经过挑选，确保这些**永远不会出现**。

## 安装方式

各语言绑定提供一致的标识符行为；按应用所用运行时选择对应安装方式。

- **Go**：`go get github.com/FachengG/handyid@latest`，然后导入 `github.com/FachengG/handyid`。
- **Python**（3.8+）：`pip install handyid`；平台 wheel 已包含原生共享库。
- **JavaScript / TypeScript**（Node 18+）：`npm install handyid`；包含 WebAssembly 核心与 TypeScript 类型声明。
- **Java**（JDK 22+）：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载 Java 包，或构建 `dist/java/handyid.jar`；运行时需提供对应平台的 C 共享库。
- **C#**（.NET 8+）：使用[最新版本](https://github.com/FachengG/handyid/releases/latest)中的 C# 包，或使用 `bindings/csharp/src/HandyID.cs`；运行时需提供对应平台的 C 共享库。
- **C / C++**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载 C 与 C++ 包。
- **CLI**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载对应平台的 CLI 包，或执行 `go install github.com/FachengG/handyid/cmd/handyid@latest`。
- **WASI**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载 WASI 包，使用 `wasmtime` 等 WASI preview 1 运行时执行。

## 快速开始：Python、Go 与 JavaScript

极简模式使用默认的 4–12 位 ID。Enhanced 模式通过 `enhanced=true` 启用，增加 1 位校验字符，并要求整个最终 ID（含校验位边界）不允许相邻相同字符（默认总长度 4–16；总长度包含校验位）。Cryptographic 模式通过 `cryptographic=true` 启用，要求高熵 Structured Seed，使用 FF1/AES-256 + Cycle Walking 的密钥化置换，在域大小与密钥管理约束内提供密码学安全的不可预测性，适合用作令牌类不透明标识符。

### 极简模式（默认）

Go：

```go
// golang
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1) // "yttn"
slot, _ := g.DecodeSlot(code) // 1
```

Python：

```python
# python3
from handyid import HandyID

h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)  # "yttn"
slot = h.decode(code)  # 1
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encode("use-a-high-entropy-seed", 1); // "yttn"
const slot = handyid.decode("use-a-high-entropy-seed", code); // 1 (BigInt)
```

### Enhanced 模式（`enhanced=true`）

Go：

```go
// golang
g, _ := handyid.NewWithOptions("use-a-high-entropy-seed", handyid.EnhancedOptions())
code, _ := g.EncodeSlot(1) // "JD4H"
slot, _ := g.DecodeSlot(code) // 1
```

Python：

```python
# python3
from handyid import FeatureGenerator

g = FeatureGenerator("use-a-high-entropy-seed", enhanced=True)
code = g.encode(1)  # "JD4H"
slot = g.decode(code)  # 1
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encodeWithFeatures(
  "use-a-high-entropy-seed", 1, undefined, { enhanced: true },
); // "JD4H"
const slot = handyid.decodeWithFeatures(
  "use-a-high-entropy-seed", code, undefined, { enhanced: true },
); // 1 (BigInt)
```

### Cryptographic 模式（`cryptographic=true`）

Cryptographic 模式要求高熵 Structured Seed（生产环境用 `GenerateStructuredSeed` 或 `StructureSeed` 提供 128-bit Master Seed；下面用固定示例 Master Seed 以便输出可复现），容量和现有输出形式不变，且可与 Enhanced/checksum/readability/签名组合。由于槽位是在整个合法 ID 排名域上置换，Cryptographic 模式不会优先使用较短 ID：输出长度可以是任意允许长度，且以配置的最大长度为主（默认 4–12 时约 95% 的排名位于 12 字符段）。

Go：

```go
// golang
seed, _ := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1) // "PTPHtneHR3j3"
slot, _ := g.DecodeSlot(code) // 1
```

Python：

```python
# python3
from handyid import structure_seed, FeatureGenerator

structured = structure_seed("000102030405060708090a0b0c0d0e0f", cryptographic=True)
g = FeatureGenerator(structured, cryptographic=True)
code = g.encode(1)  # "PTPHtneHR3j3"
slot = g.decode(code)  # 1
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const structured = handyid.structureSeed(
  "000102030405060708090a0b0c0d0e0f", undefined, { cryptographic: true },
);
const code = handyid.seedEncode(structured, 1n); // "PTPHtneHR3j3"
const slot = handyid.seedDecode(structured, code); // 1 (BigInt)
```

各语言的功能示例与完整 API 文档见 [`bindings/`](bindings/README.zh-CN.md) 中的对应语言指南。

## 核心特性

- **为人工识别设计的字符表** — 默认 20 字符（`3457DFHJPRTaefhjnrty`），避开形近字符与易混大小写对，并区分大小写。
- **简短且无碰撞** — 从 4 位开始，长度段用满才增长；同一长度段内是一一对应映射，无需数据库、无需碰撞重试。
- **确定且可逆** — 相同 Seed + 槽位永远生成相同 ID，解码可在本地还原原始槽位。
- **未开启 `cryptographic=true` 时的实用不可预测性** — ID 不是顺序流水号，也不是随手可猜的随机串。高熵且保密的 Seed 会让序列对外人显得无序，使不了解 Seed 的人难以预测下一个 ID。在实际使用中，这是一项有益的特性：它提高了仅凭猜测编号冒领订单、插队或伪造编号之类的机会型滥用的难度。未开启 `cryptographic=true` 时不是密码学构造，该特性依赖 Seed 的熵与保密性，Seed 一旦泄露所有 ID 都会暴露；需要密码学意义的不可预测性时请开启 Cryptographic 模式。
- **Cryptographic 模式下的密码学安全不可预测性** — 开启 `cryptographic=true` 后，槽位在完整合法 ID 排名域上经 NIST SP 800-38G FF1（AES-256，10 轮）+ Cycle Walking 的密钥化置换生成（因此输出长度分布在配置范围内且以最大长度为主，而不是优先最短长度）；不知道高熵 Master Seed 的攻击者在域大小与观察量允许的安全界内难以预测或伪造未观察的 ID。因此，在使用高熵 Structured Seed、选择足够大的域（较长 ID/较大字母表）并自行实施授权、撤销与密钥轮换的前提下，它可用作令牌类不可猜测的不透明标识符。不改变未开启该模式时的输出或容量。
- **按需提供人工纠错与来源验证** — Checksum、Readability 规则、候选纠错、本地 Profile、可移植 Structured Seed、可选 Ed25519 签名都可用，但**默认全部关闭**。

## 功能

- **极简模式（Basic，默认）**：每个字符都用于编码数据，无需校验位、可读性过滤或 Profile。
- **Enhanced 模式（`enhanced=true`）**：固定配置，包含 1 位校验字符、整个最终 ID（含校验位边界）禁止相邻相同字符，默认总长度 4–16。总长度包含校验位，容量随之重新计算。
- **自定义可选功能（默认全部关闭）**：
  - **Checksum**（`{"checksum":{"enabled":true,"version":1}}`）检测意外的单字符替换和相邻交换；它不是加密、Seed 验证或认证机制。
  - **Readability 优化**：在完整生成 ID（含校验字符）上限制连续相同字符、单字符出现次数与禁用模式，使用可逆受限 rank/unrank 编码并精确计算容量，恢复不依赖数据库或重试。
  - **候选纠错**：必须显式调用，返回所有合法候选，不修改输入，也不会在存在歧义时自动选择。
  - **本地 Seed Profile**：通过显式 `key-id` 选择历史 Seed，不依赖服务器或云端密钥服务。
  - **Structured Seed**：包含 128-bit Master Seed、HKDF-SHA-256 派生的编码 Seed、规范化配置以及 SHA-256 完整性摘要。
  - **可选 Ed25519 签名**（独立于 Enhanced，默认关闭）：使用独立可信公钥验证 Structured Seed 来源，不改变 ID、ID 长度或容量。
  - **可选短生产者签名（ID tag）**：可配置 tag 长度（默认 4 位）和布局（`unid+sign`、`unid+checksum+sign`、`unid+sign+checksum`）；checksum 和 signature 都只由 unid 部分计算，布局写入 Structured Seed 的 `features.signature`（关闭时省略以保持旧配置字节兼容）以便恢复。tag 选择使用精确 DP rank/unrank 在合法后缀位置上映射（覆盖整个最终 ID 及所有边界/checksum/tag 规则），不是暴力枚举；无合法后缀时返回 `id_signature_exhausted`。默认 4 位（base 20 下最多约 17.3 bit）只作为在线验证时的轻量级来源检查；若要安全离线验证，tag 熵需至少 128 bit（`length >= ceil(128 / log2(base))`，默认 base 20 需要 30 位）；防范攻击是另一个话题（严格密钥管理、限流/封禁等）。Go API 与 CLI：`SignSlot` / `VerifySignedID` / `-producer-key`。
  - **可选 Cryptographic 模式**（`cryptographic=true`）：在完整合法 ID 排名域上使用 NIST SP 800-38G FF1（AES-256，10 轮）+ Cycle Walking 的密钥化置换；要求高熵 Structured Seed，独立于 checksum/readability/Enhanced/签名组合，不改变未开启该模式时的输出或容量。

完整配置、格式、CLI 与各语言绑定操作见 [可选功能、配置与操作说明](docs/FEATURES.zh-CN.md)。

## 安全说明

请把 Seed 当作秘密。未开启 `cryptographic=true` 时不是密码学构造：使用高熵且保密的 Seed 时，不知道 Seed 的人难以预测后续 ID，但这只是依赖 Seed 熵与保密性的实用特性，并非经过独立密码学审计的安全保证。可选的 Cryptographic 模式（FF1/AES-256 + Cycle Walking，要求高熵 Structured Seed）提供了密钥化的密码学派生置换，使 ID 在域大小与观察量允许的安全界内难以被未持有 Master Seed 的攻击者预测或伪造，可用于令牌类不透明标识符；但它仍不扩大 ID 域、不保护已被观察的映射，短 ID（如 4 字符默认段 160,000 个可能值）仍可被枚举，选定槽位查询也会泄露对应关系，Master Seed 一旦泄露所有 ID 都会暴露。作为令牌使用时，请使用高熵 Structured Seed 和足够大的域，并自行实施服务端授权、过期/撤销、传输安全与密钥轮换；ID 不能替代访问控制或密码哈希。不要在高安全场景使用过短、可猜测或公开的 Seed。可选 checksum 只检测意外输入错误；SHA-256 只检测 Structured Seed 的意外损坏；Ed25519（开启时）只在用独立可信公钥验签时证明持有签名私钥。它们都不会加密 Seed，也不会自动证明现实身份。

## 文档

- [可选功能、配置与操作（中文）](docs/FEATURES.zh-CN.md) · [Optional Features & Operations](docs/FEATURES.md)
- [Go API 参考](docs/GO-API.md)
- [Bindings 总览](bindings/README.zh-CN.md) · 各语言指南：[CLI](bindings/cli/README.zh-CN.md) · [Python](bindings/python/README.zh-CN.md) · [JavaScript/TypeScript](bindings/js/README.zh-CN.md) · [C](bindings/c/README.zh-CN.md) · [C++](bindings/cpp/README.zh-CN.md) · [Java](bindings/java/README.zh-CN.md) · [C#](bindings/csharp/README.zh-CN.md) · [WASI](bindings/wasi/README.zh-CN.md)
- [设计文档](DESIGN.md) · [安全说明](SECURITY.md) · [变更日志](CHANGELOG.md) · [贡献指南](CONTRIBUTING.md)

## 联系方式

由 **Facheng Guo** 创建并维护。

- LinkedIn：[linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 问题反馈与功能请求：[GitHub Issues](https://github.com/FachengG/handyid/issues)

## 许可证

MIT — 见 [LICENSE](LICENSE)。
