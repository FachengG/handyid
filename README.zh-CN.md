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

- **Go**：`go get github.com/FachengG/handyid@v1.0.6`（或 `@latest`），然后导入 `github.com/FachengG/handyid`。
- **Python**（3.8+）：`pip install handyid`；平台 wheel 已包含原生共享库。
- **JavaScript / TypeScript**（Node 18+）：`npm install handyid`；包含 WebAssembly 核心与 TypeScript 类型声明。
- **Java**（JDK 22+）：从 [Releases](https://github.com/FachengG/handyid/releases) 下载 `handyid-java-1.0.6.zip`，或构建 `dist/java/handyid.jar`；运行时需提供对应平台的 C 共享库。
- **C#**（.NET 8+）：使用 `handyid-csharp-1.0.6.zip` 或 `bindings/csharp/src/HandyID.cs`；运行时需提供对应平台的 C 共享库。
- **C / C++**：从 [Releases](https://github.com/FachengG/handyid/releases) 下载 `handyid-c-1.0.6-<platform>.zip` 或 `handyid-cpp-1.0.6.zip`。
- **CLI**：从 [Releases](https://github.com/FachengG/handyid/releases) 下载 `handyid-cli-1.0.6-<platform>.zip`，或执行 `go install github.com/FachengG/handyid/cmd/handyid@v1.0.6`。
- **WASI**：下载 `handyid-wasi-1.0.6.zip`，使用 `wasmtime` 等 WASI preview 1 运行时执行。

## 快速开始：Python、Go 与 JavaScript

极简模式使用默认的 4–12 位 ID。Enhanced 模式通过 `enhanced=true` 启用，增加 1 位校验字符，并要求整个最终 ID（含校验位边界）不允许相邻相同字符（默认总长度 4–16；总长度包含校验位）。

### 极简模式（默认）

Go：

```go
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1)
slot, _ := g.DecodeSlot(code)
```

Python：

```python
from handyid import HandyID

h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)
slot = h.decode(code)
```

JavaScript / TypeScript：

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encode("use-a-high-entropy-seed", 1);
const slot = handyid.decode("use-a-high-entropy-seed", code);
```

### Enhanced 模式（`enhanced=true`）

Go：

```go
g, _ := handyid.NewWithOptions("use-a-high-entropy-seed", handyid.EnhancedOptions())
code, _ := g.EncodeSlot(1)
slot, _ := g.DecodeSlot(code)
```

Python：

```python
from handyid import FeatureGenerator

g = FeatureGenerator("use-a-high-entropy-seed", enhanced=True)
code = g.encode(1)
slot = g.decode(code)
```

JavaScript / TypeScript：

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encodeWithFeatures(
  "use-a-high-entropy-seed", 1, undefined, { enhanced: true },
);
const slot = handyid.decodeWithFeatures(
  "use-a-high-entropy-seed", code, undefined, { enhanced: true },
);
```

各语言的功能示例与完整 API 文档见 [`bindings/`](bindings/README.zh-CN.md) 中的对应语言指南。

## 核心特性

- **为人工识别设计的字符表** — 默认 20 字符（`3457DFHJPRTaefhjnrty`），避开形近字符与易混大小写对，并区分大小写。
- **简短且无碰撞** — 从 4 位开始，长度段用满才增长；同一长度段内是一一对应映射，无需数据库、无需碰撞重试。
- **确定且可逆** — 相同 Seed + 槽位永远生成相同 ID，解码可在本地还原原始槽位。
- **没有 Seed 就难以预测** — ID 不是顺序流水号，也不是随机猜测。高熵且保密的 Seed 驱动确定性的置换映射；**不知道 Seed 的攻击者无法预测下一个 ID**，也难以枚举序列。需要不可预测性时请使用高熵 Seed（例如 128 位随机值）并妥善保密；如果没有保密需求，使用常用、好记的 Seed 同样可行。
- **按需提供人工纠错与来源验证** — Checksum、Readability 规则、候选纠错、本地 Profile、可移植 Structured Seed、可选 Ed25519 签名都可用，但**默认全部关闭**。

## 功能

- **极简模式（Basic，默认）**：每个字符都用于编码数据，无需校验位、可读性过滤或 Profile。
- **Enhanced 模式（`enhanced=true`）**：固定配置，包含 1 位校验字符、整个最终 ID（含校验位边界）禁止相邻相同字符，默认总长度 4–16。总长度包含校验位，容量随之重新计算。
- **自定义可选功能（默认全部关闭）**：
  - **Checksum**（`{"checksum":{"enabled":true,"version":1}}`）检测意外的单字符替换和相邻交换；它不是加密、Seed 验证或认证机制。
  - **Readability 优化**：限制连续相同字符、单字符出现次数与禁用模式，使用可逆受限 rank/unrank 编码并精确计算容量。
  - **候选纠错**：必须显式调用，返回所有合法候选，不修改输入，也不会在存在歧义时自动选择。
  - **本地 Seed Profile**：通过显式 `key-id` 选择历史 Seed，不依赖服务器或云端密钥服务。
  - **Structured Seed**：包含 128-bit Master Seed、HKDF-SHA-256 派生的编码 Seed、规范化配置以及 SHA-256 完整性摘要。
  - **可选 Ed25519 签名**（独立于 Enhanced，默认关闭）：使用独立可信公钥验证 Structured Seed 来源，不改变 ID、ID 长度或容量。

完整配置、格式、CLI 与各语言绑定操作见 [可选功能、配置与操作说明](docs/FEATURES.zh-CN.md)。

## 安全说明

请把 Seed 当作秘密。高熵 Seed 使不知道它的攻击者无法预测下一个 ID；不要在高安全场景使用过短、可猜测或公开的 Seed。可选 checksum 只检测意外输入错误；SHA-256 只检测 Structured Seed 的意外损坏；Ed25519（开启时）只在用独立可信公钥验签时证明持有签名私钥。它们都不会加密 Seed，也不会自动证明现实身份。handyID ID 是标识符，不是加密或访问控制凭据。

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
