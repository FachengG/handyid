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
- **C#**（.NET 6+）：使用[最新版本](https://github.com/FachengG/handyid/releases/latest)中的 C# 包，或使用 `bindings/csharp/src/HandyID.cs`；运行时需提供对应平台的 C 共享库。
- **C / C++**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载 C 与 C++ 包。
- **CLI**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载对应平台的 CLI 包，或执行 `go install github.com/FachengG/handyid/cmd/handyid@latest`。
- **WASI**：从[最新版本](https://github.com/FachengG/handyid/releases/latest)下载 WASI 包，使用 `wasmtime` 等 WASI preview 1 运行时执行。

## 快速开始：Python、Go、JavaScript 与 CLI

极简模式使用默认的 4–12 位 ID。Enhanced 模式通过 `enhanced=true` 启用，增加 1 位校验字符，并要求整个最终 ID（含校验位边界）不允许相邻相同字符（默认总长度 4–16；总长度包含校验位）。Cryptographic 模式通过 `cryptographic=true` 启用，要求高熵 Structured Seed，使用 FF1/AES-256 + Cycle Walking 的密钥化置换，在域大小与密钥管理约束内提供密码学安全的不可预测性，适合用作令牌类不透明标识符。

### Seed（种子）

在极简模式与 Enhanced 模式下，Seed 是**命名空间/置换参数，不是秘密**：请选用稳定、易记的字符串，例如 `my-app` 或 `42`。只有在 Cryptographic 模式下才需要高熵与保密性，该模式要求使用 Structured Seed。纯字符串 Seed 会原样参与运算（不裁剪、不折叠大小写）；如需处理用户输入，可先用 `NormalizeSeed` 仅去除首尾空白，并把 Seed 与已存储的 ID 一起持久化。

在 Go 中，`New` 遇到非法 Seed 会 panic；Seed 可能非法时应使用 `NewChecked` 或 `NewWithOptions`，只允许纯字符串 Basic Seed 时使用 `NewPlainChecked`（Structured Seed 形态会以 `ErrPlainSeedRequired` 拒绝；首尾空白会返回 `ErrSeedWhitespace`；两类错误都带有迁移提示，请用 `errors.Is` 判断）。`ValidatePlainSeed` 拒绝非纯字符串 Seed，`InspectSeed` 返回诊断元数据：类型、`Valid`、`NeedsTrim`、`PlainReady`、Profile、字母表、长度范围、签名标志、生效的功能标志（`Checksum`、`Readability`、`Enhanced`）以及精确容量（`TotalSlots`、`TotalSlotsText`、`TotalSlotsOverflowsInt64`）。`Valid` 表示可归类的合法纯字符串或 Structured 条目；带首尾空白的纯字符串 Seed 仍满足 `Valid=true`、`NeedsTrim=true`，但 `PlainReady=false`，因此请用 `PlainReady`（或 `Valid && !NeedsTrim && !Structured`）判断 `NewPlainChecked` 能否在无需裁剪的情况下接受该 Seed。`InspectSeed` 不会对 Ed25519 签名做密码学验证：`Valid=true` 且 `HasEd25519Signature=true` 只表示结构与摘要一致且存在签名块；验证来源请使用 `ParseVerifiedStructuredSeed` 或 `VerifySignature(...).RequireValid()`。`GeneratePlainSeed()`（Python `generate_plain_seed()`、JavaScript `handyid.generatePlainSeed()`、CLI `handyid seed generate-plain`）返回随机的 32 位小写十六进制纯字符串 Seed，用于 Basic 命名空间随机化；它不是密钥。

### 错误 Seed 的编码与如何拒绝

Seed 映射是命名空间绑定，不是经过认证的绑定：使用另一个 Seed 生成的格式合法编码在当前 Seed 下仍格式合法，并会确定性地解码为**另一个槽位**；仅靠格式与 checksum 校验无法证明 Seed 来源，若必须拒绝来自其他 Seed/组件的编码，请启用下文所述的可选短生产者签名。

如果信任模型要求拒绝为其他组件/Seed 生成的编码，可启用可选的**短生产者签名（ID tag）**（Go `Options.Signature`，CLI `-producer-key`；默认关闭）。它附加由 unid 数据部分与生产者密钥计算的可配置 tag（默认 4 位）；`y4PRT3TD`、`y4PRfT3TD`、`y4PRT3TDf` 等布局见[ID 布局与短 ID 示例](#id-布局与短-id-示例)，checksum 与签名都由 unid 数据部分派生。请在解码侧启用相同的签名布局并提供密钥：tag 与密钥不匹配，或签名覆盖的部分被篡改，校验会失败并返回 `id_signature_verification_failed`。**请为每个 Seed/组件使用独立的生产者密钥**（或从秘密/Seed 材料按组件派生密钥），使来自其他 Seed/组件的编码无法通过验证。

Go（使用按组件独立的生产者密钥签名并验签）：

```go
// golang
import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/FachengG/handyid"
)

keyA, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
keyB, _ := hex.DecodeString("101112131415161718191a1b1c1d1e1f")
sigOpts := handyid.Options{Signature: &handyid.SignatureOptions{Enabled: true, Length: 4}}

gA, _ := handyid.NewWithOptions("42", sigOpts)
gB, _ := handyid.NewWithOptions("43", sigOpts)
codeA, _ := gA.SignSlot(1, keyA) // "y4PRT3TD" (string)
codeB, _ := gB.SignSlot(1, keyB) // "JhfD7DDn" (string)

_, err := gA.VerifySignedID(codeB, keyA) // 来自其他 Seed/组件的 tag
fmt.Println(errors.Is(err, handyid.ErrIDSignatureVerificationFailed)) // true (bool)
slot, _ := gA.DecodeSignedSlot(codeA, keyA)
fmt.Println(slot) // 1 (int64)
```

CLI，使用固定演示密钥 `KEYA=AAECAwQFBgcICQoLDA0ODw`（seed `42`）与 `KEYB=EBESExQVFhcYGRobHB0eHw`（seed `43`）的已验证示例：

```sh
KEYA=AAECAwQFBgcICQoLDA0ODw
KEYB=EBESExQVFhcYGRobHB0eHw

handyid encode -seed 42 -slot 1 -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 43 -slot 1 -producer-key "$KEYB"
# {"code":"JhfD7DDn","ok":true}

# seed 42 使用 KEYA 校验 seed 43 用 KEYB 生成的 tag：失败
handyid decode -seed 42 -code JhfD7DDn -producer-key "$KEYA"
# stderr: {"ok":false,"error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed"}
# exit: 1

# 注意：多个 Seed 共用一个密钥时，错误 Seed 的编码仍会验签成功并解码为另一个槽位：
handyid decode -seed 43 -code y4PRT3TD -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true,"slot":48746,"slot_text":"48746"}
```

Python 与 JavaScript/TypeScript 封装未暴露短生产者签名 API；可通过检查解码后的槽位是否属于该组件预期/已分配的槽位域来拒绝错误 Seed 或跨组件编码，并把生产者密钥验签委托给上面的 Go API 或 CLI：

Python：

```python
# python3
from handyid import HandyID

expected_slots = {1}  # 或查询组件实体存储
code = HandyID("42").encode(1)  # "y4PR" (str)
slot = HandyID("43").decode(code)  # 48746 (int) —— 错误 Seed 会映射到另一个槽位
if slot not in expected_slots:
    raise ValueError("code does not belong to this seed/component")
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const expectedSlots = new Set([1n]); // 或查询组件实体存储
const code = handyid.encode("42", 1); // "y4PR" (string)
const slot = handyid.decode("43", code); // 48746n (bigint) —— 错误 Seed 会映射到另一个槽位
if (!expectedSlots.has(slot)) {
  throw new Error("code does not belong to this seed/component");
}
```

注意：多个 Seed 共用一个生产者密钥时，签名认证的是 unid 而不是 Seed，错误 Seed 的编码仍会验签成功并解码为另一个槽位；请按 Seed/组件隔离密钥。Checksum 与 Seed 无关，不能检测错误 Seed。默认 4 位 tag 在 base 20 下最多约 17.3 bit 熵，只是需配合严格尝试限制/封禁的轻量级在线来源检查；安全离线验证需要至少 128 bit tag 熵（base 20 下为 30 位，见[可选功能](docs/FEATURES.zh-CN.md)），或使用由可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed 来源。生产者签名只在对应密钥下认证 unid，不替代授权、传输安全或密钥轮换。

### 极简模式（默认）

Basic 默认 4–12 编码的仅格式校验无需 Seed：`handyid.ValidCode(code)` 只检查该 Basic 默认格式（默认字母表、无任何可选功能）；其他选项请使用 `handyid.ValidateCode(code, options)`。

Go：

```go
// golang
seed := "my-app"
g, err := handyid.NewPlainChecked(seed)
if err != nil {
    panic(err)
}
code, err := g.EncodeSlot(1) // "P3HF" (string)
if err != nil {
    panic(err)
}
slot, err := g.DecodeSlot(code) // 1 (int64)
if err != nil {
    panic(err)
}
```

Python：

```python
# python3
from handyid import HandyID

seed = "my-app"
h = HandyID(seed)
code = h.encode(1)  # "P3HF" (str)
slot = h.decode(code)  # 1 (int)
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "my-app";
const code = handyid.encode(seed, 1); // "P3HF" (string)
const slot = handyid.decode(seed, code); // 1n (bigint)
```

CLI：

```sh
handyid encode -seed my-app -slot 1
# {"code":"P3HF","ok":true}
handyid decode -seed my-app -code P3HF
# {"code":"P3HF","ok":true,"slot":1,"slot_text":"1"}
```

### Enhanced 模式（`enhanced=true`）

仅格式校验无需 Seed：`handyid.ValidateEnhancedCode(code)` 等价于 `handyid.ValidateCode(code, handyid.EnhancedOptions())`，`handyid.ValidEnhancedCode(code)` 是其布尔形式；两者都不会裁剪首尾空白，原始用户输入请使用 `ValidateEnhancedCodeNormalized`/`ValidEnhancedCodeNormalized`。包级 `handyid.ValidCode` 只校验 Basic 默认 4–12 格式。参见[无种子校验与容量辅助接口](#无种子校验与容量辅助接口)。

Go：

```go
// golang
seed := "my-app"
g, err := handyid.NewWithOptions(seed, handyid.EnhancedOptions())
if err != nil {
    panic(err)
}
code, err := g.EncodeSlot(1) // "Rrf5" (string)
if err != nil {
    panic(err)
}
slot, err := g.DecodeSlot(code) // 1 (int64)
if err != nil {
    panic(err)
}
```

Python：

```python
# python3
from handyid import FeatureGenerator

seed = "my-app"
g = FeatureGenerator(seed, enhanced=True)
code = g.encode(1)  # "Rrf5" (str)
slot = g.decode(code)  # 1 (int)
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "my-app";
const code = handyid.encodeWithFeatures(
  seed, 1, undefined, { enhanced: true },
); // "Rrf5" (string)
const slot = handyid.decodeWithFeatures(
  seed, code, undefined, { enhanced: true },
); // 1n (bigint)
```

CLI：

```sh
handyid encode -seed my-app -slot 1 -enhanced
# {"code":"Rrf5","ok":true}
handyid decode -seed my-app -code Rrf5 -enhanced
# {"code":"Rrf5","ok":true,"slot":1,"slot_text":"1"}
```

### Cryptographic 模式（`cryptographic=true`）

Cryptographic 模式要求高熵 Structured Seed（生产环境用 `GenerateStructuredSeed` 或 `StructureSeed` 提供 128-bit Master Seed；下面用固定示例 Master Seed 以便输出可复现），容量和现有输出形式不变，且可与 Enhanced/checksum/readability/签名组合。由于槽位是在整个合法 ID 排名域上置换，Cryptographic 模式不会优先使用较短 ID：输出长度可以是任意允许长度，且以配置的最大长度为主（默认 4–12 时约 95% 的排名位于 12 字符段）。Structured Seed 的签名流程：签发时可用一次性的 `GenerateSignedStructuredSeedString(options)` 获取序列化 Seed、编码公钥和指纹 Key ID，临时私钥会在返回前清零；若使用 `GenerateSignedStructuredSeed(options)`（或 `GenerateSignedStructuredSeedWithKey`/`SignEd25519WithKeyPair`），则用 `EncodeEd25519PublicKey` 导出可分发公钥，丢弃并清零返回的私钥（`clear(private)` 或显式字节循环），并把公钥存放在带外位置（配置/代码/独立存储，而不是只与 Seed 放在一起）。`GenerateSignedStructuredSeedWithKey` 会以 `ErrEmptySignatureKeyID` 拒绝空 Key ID。加载时调用 `ParseVerifiedStructuredSeed(storedSeed, publicKey, expectedKeyID...)`（传入多个期望 Key ID 时采用任意匹配，支持密钥轮换；显式传入 `""` 只匹配空的已签名 Key ID）或使用 `ParseAndVerifyStructuredSeed` 后要求 `verification.OK()`/`RequireValid()` 与 Key ID 匹配；用 `MatchesOptions` 确认配置，或用 `ValidateOptions`（返回带字段级差异的 `*OptionsConflictError`），也可直接使用 `GeneratorForOptions`，再调用 `Generator()`/`Validator()`。请使用这些解析 API 与访问器，不要断言 `.HIDSEED1.` 之类的序列化片段；完整流程与信任模型见 [Go API 参考](docs/GO-API.md)。

Go：

```go
// golang
master := "000102030405060708090a0b0c0d0e0f"
seed, _ := handyid.StructureSeed(master, handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1) // "PTPHtneHR3j3" (string)
slot, _ := g.DecodeSlot(code) // 1 (int64)
```

Python：

```python
# python3
from handyid import structure_seed, FeatureGenerator

master = "000102030405060708090a0b0c0d0e0f"
structured = structure_seed(master, cryptographic=True)
g = FeatureGenerator(structured, cryptographic=True)
code = g.encode(1)  # "PTPHtneHR3j3" (str)
slot = g.decode(code)  # 1 (int)
```

JavaScript / TypeScript：

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const master = "000102030405060708090a0b0c0d0e0f";
const structured = handyid.structureSeed(
  master, undefined, { cryptographic: true },
);
const code = handyid.seedEncode(structured, 1n); // "PTPHtneHR3j3" (string)
const slot = handyid.seedDecode(structured, code); // 1n (bigint)
```

CLI：

```sh
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED="$(handyid seed generate -seed "$MASTER" -cryptographic | jq -r .structured_seed)"
handyid encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"PTPHtneHR3j3","ok":true}
handyid decode -structured-seed "$STRUCTURED" -code PTPHtneHR3j3
# {"code":"PTPHtneHR3j3","ok":true,"slot":1,"slot_text":"1"}
```

### ID 布局与短 ID 示例

使用种子 `"42"` 与槽位 `1` 时，同一个 ID 可以按不同布局携带可选的校验位与可选的 4 位生产者签名 tag。可选的校验位与签名都由配置长度下的 unid 数据部分计算得出（例如 4 个数据字符布局中的 `y4PR`，或默认长度范围校验和布局中的 `43R`）。签名示例使用固定演示密钥 `KEY=AAECAwQFBgcICQoLDA0ODw`（字节 `0x00..0x0f`，base64url）；切勿在生产环境使用该密钥。

| 布局 | 选项 | 输出 | 组成 |
|---|---|---|---|
| 极简模式 | 默认 4–12 | `y4PR` | 4 字符 unid |
| Checksum | `-checksum`（默认总长 4–12） | `43Ra` | `43R` + 校验位 `a` |
| Checksum 对齐 | `-checksum -min-length 5 -max-length 13` | `y4PRf` | `y4PR` + 校验位 `f` |
| 签名 | `-producer-key "$KEY"` | `y4PRT3TD` | `y4PR` + tag `T3TD` |
| Checksum + 签名（`after_checksum`，默认长度范围） | `-checksum -producer-key "$KEY"` | `43RaTRhr` | `43R` + `a` + `TRhr` |
| 签名 + Checksum（`before_checksum`，默认长度范围） | 同上再加 `-producer-signature-placement before_checksum` | `43RTRhra` | `43R` + `TRhr` + `a` |
| Checksum + 签名（`after_checksum`，对齐长度） | `-checksum -min-length 5 -max-length 13 -producer-key "$KEY"` | `y4PRfT3TD` | `y4PR` + `f` + `T3TD` |
| 签名 + Checksum（`before_checksum`，对齐长度） | 同上再加 `-producer-signature-placement before_checksum` | `y4PRT3TDf` | `y4PR` + `T3TD` + `f` |
| Enhanced | `-enhanced`（默认总长 4–16） | `r4JF` | 3 位数据 + 校验位 |
| Enhanced + 签名 | `-enhanced -producer-key "$KEY"` | `r4JFHnh3` | `r4JF` + tag `Hnh3` |

Go：

```go
// golang
package main

import (
	"fmt"

	"github.com/FachengG/handyid"
)

func main() {
	seed := "42"

	g := handyid.New(seed)
	code, _ := g.EncodeSlot(1)
	fmt.Println(code) // "y4PR" (string)

	checksumOpts := handyid.Options{Checksum: &handyid.ChecksumOptions{Enabled: true}}
	checksumGen, _ := handyid.NewWithOptions(seed, checksumOpts)
	code, _ = checksumGen.EncodeSlot(1)
	fmt.Println(code) // "43Ra" (string)

	alignedOpts := handyid.Options{
		MinLength: 5, MaxLength: 13,
		Checksum: &handyid.ChecksumOptions{Enabled: true},
	}
	alignedGen, _ := handyid.NewWithOptions(seed, alignedOpts)
	code, _ = alignedGen.EncodeSlot(1)
	fmt.Println(code) // "y4PRf" (string)

	enhancedGen, _ := handyid.NewWithOptions(seed, handyid.EnhancedOptions())
	code, _ = enhancedGen.EncodeSlot(1)
	fmt.Println(code) // "r4JF" (string)

	key := []byte{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	}

	signedOpts := handyid.Options{
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	signedGen, _ := handyid.NewWithOptions(seed, signedOpts)
	code, _ = signedGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRT3TD" (string)
	if _, err := signedGen.VerifySignedID(code, key); err != nil {
		panic(err)
	}

	checksumSignedOpts := handyid.Options{
		Checksum:  &handyid.ChecksumOptions{Enabled: true},
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	checksumSignedGen, _ := handyid.NewWithOptions(seed, checksumSignedOpts)
	code, _ = checksumSignedGen.SignSlot(1, key)
	fmt.Println(code) // "43RaTRhr" (string)

	beforeChecksumDefaultOpts := checksumSignedOpts
	beforeChecksumDefaultOpts.Signature = &handyid.SignatureOptions{
		Enabled: true, Length: 4,
		Placement: handyid.SignaturePlacementBeforeChecksum,
	}
	beforeChecksumDefaultGen, _ := handyid.NewWithOptions(seed, beforeChecksumDefaultOpts)
	code, _ = beforeChecksumDefaultGen.SignSlot(1, key)
	fmt.Println(code) // "43RTRhra" (string)

	signedAlignedOpts := handyid.Options{
		MinLength: 5, MaxLength: 13,
		Checksum:  &handyid.ChecksumOptions{Enabled: true},
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	signedAlignedGen, _ := handyid.NewWithOptions(seed, signedAlignedOpts)
	code, _ = signedAlignedGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRfT3TD" (string)

	beforeChecksumOpts := signedAlignedOpts
	beforeChecksumOpts.Signature = &handyid.SignatureOptions{
		Enabled: true, Length: 4,
		Placement: handyid.SignaturePlacementBeforeChecksum,
	}
	beforeChecksumGen, _ := handyid.NewWithOptions(seed, beforeChecksumOpts)
	code, _ = beforeChecksumGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRT3TDf" (string)

	enhancedSignedOpts := handyid.EnhancedOptions()
	enhancedSignedOpts.Signature = &handyid.SignatureOptions{Enabled: true, Length: 4}
	enhancedSignedGen, _ := handyid.NewWithOptions(seed, enhancedSignedOpts)
	code, _ = enhancedSignedGen.SignSlot(1, key)
	fmt.Println(code) // "r4JFHnh3" (string)
}
```

CLI：

```sh
KEY=AAECAwQFBgcICQoLDA0ODw

handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

handyid encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true}

handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced -producer-key "$KEY"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code 43RaTRhr -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code 43RTRhra -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}
```

使用相同种子 `"42"` 与槽位 `1` 的 Python 与 JavaScript checksum / Enhanced 示例：

```python
# python3
from handyid import FeatureGenerator

seed = "42"
checksum_options = {"enabled": True, "version": 1}

g = FeatureGenerator(seed, min_length=5, max_length=13, checksum=checksum_options)
code = g.encode(1)  # "y4PRf" (str)
slot = g.decode(code)  # 1 (int)

enhanced = FeatureGenerator(seed, enhanced=True)
code = enhanced.encode(1)  # "r4JF" (str)
slot = enhanced.decode(code)  # 1 (int)
```

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "42";
const checksumOptions = { checksum: true, minLength: 5, maxLength: 13 };

const code = handyid.encodeWithFeatures(seed, 1, undefined, checksumOptions); // "y4PRf" (string)
const slot = handyid.decodeWithFeatures(seed, code, undefined, checksumOptions); // 1n (bigint)

const enhancedCode = handyid.encodeWithFeatures(seed, 1, undefined, { enhanced: true }); // "r4JF" (string)
const enhancedSlot = handyid.decodeWithFeatures(seed, enhancedCode, undefined, { enhanced: true }); // 1n (bigint)
```

### 无种子校验与容量辅助接口

格式校验无需 Seed 或生成器：`handyid.ValidateEnhancedCode(code)` / `handyid.ValidEnhancedCode(code)` 校验固定 Enhanced 配置，`handyid.ValidateCode(code, options)` 按任意选项校验，`handyid.ValidCode` 仅校验 Basic 默认 4–12 编码。校验按长度 → 字符 → 校验和（启用时）→ 可读性（启用时）的顺序执行，并在首个失败处停止。`ValidateCode` 与 `ValidateEnhancedCode` 不裁剪首尾空白；规范化变体 `ValidateCodeNormalized`、`ValidCodeNormalized`、`ValidateEnhancedCodeNormalized`、`ValidEnhancedCodeNormalized` 会先按 `Normalize`/Go `strings.TrimSpace` 语义裁剪首尾空白，同时保留大小写。在 JavaScript 中，`handyid/validate` 可在不加载 WebAssembly 的情况下同步完成默认字母表的同款 Basic/checksum/Enhanced 无种子校验，并提供 `*Normalized` 辅助函数及常量 `MIN_LENGTH`、`MAX_LENGTH`、`BASIC_MIN_LENGTH`、`BASIC_MAX_LENGTH`、`ENHANCED_MIN_LENGTH`、`ENHANCED_MAX_LENGTH`；详见 [JavaScript 指南](bindings/js/README.zh-CN.md#同步校验handyidvalidate)。

`Width` 指配置的总 ID 长度：启用校验和时包含校验位，不包含生产者签名 tag。可用 `WidthSegments(options)`、`CapacityAtWidth(options, width)`、`Generator.WidthSegments()`、`Generator.FirstSlotForWidth(width)`、`Generator.SlotWidth(slot)`、`Generator.CapacityAtWidth(width)` 获取精确的按宽度元数据。`WidthSegments` 每次调用都会重新计算；热路径请缓存结果。更多便于 int64 使用的辅助函数：`CapacityAtWidthInt64(options, width)`、`WidthSegment.CapacityInt64()`、`WidthSegment.FirstSlotInt64()`、`WidthSegment.LastSlotInt64()`、`Generator.WidthRange(width)`、`Generator.SlotWidthBig(slot)`。当精确容量超过 `int64` 时，`Format.TotalSlots` 与 `Generator.TotalSlots()` 返回 0；请改用 `Format.TotalSlotsText`、`Format.TotalSlotsBig()`、`Format.TotalSlotsOverflowsInt64()`、`Generator.TotalSlotsBig()`、`Generator.TotalSlotsOverflowsInt64()`、`Generator.MaxInt64Slot()`、`Generator.SlotFitsInt64(slot)`。解码/校验错误通过 `errors.As` 提供 `*handyid.CodeError`，字段包括 `Kind`、`Position`（从 1 开始的字节位置）、`Character`（首个出错字节）、`CharacterRune`（该位置解码后的 Unicode rune，不可用时为 `0`）、`AllowedAlphabet`、`MinLength`、`MaxLength`、`ChecksumVersion`；可读性错误也会填充 `Position`、`Character`、`CharacterRune`。编码越界错误同样是 `*handyid.CodeError`，`Kind` 为 exhausted，保留原有错误文本，可通过 `errors.Is` 匹配 `ErrExhausted`，且（与解码/校验错误不同）不匹配 `ErrInvalidCode`；解码/校验错误保留原有错误文本与包括 `ErrInvalidCode` 在内的 sentinel 匹配行为。

```go
// golang
handyid.ValidEnhancedCode("3337") // false (bool)
if _, err := handyid.ValidateEnhancedCode("r4JF"); err != nil { // err == nil (error) for a valid code
    panic(err)
}
handyid.ValidEnhancedCodeNormalized(" r4JF ") // true (bool；已裁剪首尾空白)
handyid.ValidCodeNormalized(" y4PR ", handyid.BasicOptions()) // true (bool)

// EnhancedOptions() 只是 Profile 标记：指针类功能子字段可能为 nil，Cryptographic 为 false；
// 请勿原地修改。需要自定义功能时请构造显式 Options 值。
opts := handyid.EnhancedOptions()
segments, _ := handyid.WidthSegments(opts)
// segments[0]: Width 4, Capacity 6840, FirstSlot 1, LastSlot 6840 (WidthSegment)
// segments[1]: Width 5, Capacity 130321, FirstSlot 6841, LastSlot 137161 (WidthSegment)
capacity4, _ := segments[0].CapacityInt64() // 6840 (int64)
first4, _ := segments[0].FirstSlotInt64()   // 1 (int64)
last4, _ := segments[0].LastSlotInt64()     // 6840 (int64)

g, _ := handyid.NewWithOptions("42", opts)
format := g.Format()
// format.TotalSlots: 0 (int64；容量超过 int64)
// g.TotalSlots(): 0 (int64；容量超过 int64)
// format.TotalSlotsText: "16024522975128986079" (string)
// format.TotalSlotsOverflowsInt64(): true (bool)
total, _ := format.TotalSlotsBig() // 16024522975128986079 (*big.Int)
first5, _ := g.FirstSlotForWidth(5) // 6841 (*big.Int)
first5Int, last5Int, ok := g.WidthRange(5) // 6841, 137161 (int64, int64), true (bool)
slotWidth, _ := g.SlotWidth(6841) // 5 (int)
capacity12, _ := handyid.CapacityAtWidthInt64(opts, 12) // 116490256415280 (int64)
```

Basic 与 Enhanced 是依次填满且先短后长的格式；Cryptographic 模式保留精确的按宽度容量，但 `FirstSlot`/`LastSlot` 为 nil，`FirstSlotForWidth`/`SlotWidth` 返回 `ErrSequentialSlotOrderUnavailable`。配置常量导出为 `BasicMinLength`、`BasicMaxLength`、`BasicTotalSlots`（编译期 `const`，值为 `4311578947360000`）、`EnhancedMinLength`、`EnhancedMaxLength`。

### 稳定性与一致性向量

- **Format v1 已冻结**：默认字母表、Basic 4–12 编解码代数以及 `testdata/format_v1_vectors.json` 中已有的黄金向量不会改变。
- **Basic 与 Enhanced 固定配置保持稳定**：Basic 默认配置（4–12，无任何可选功能）与 Enhanced 固定配置（checksum v1 + 整个最终 ID 禁止相邻相同字符，总长度 4–16）在各 minor 版本间保持输出与容量不变。`testdata/format_v1_feature_vectors.json` 发布了 Enhanced 固定 Seed 向量、按宽度容量（宽度 4：6840，宽度 5：130321，宽度 12：116490256415280，4–16 总容量：16024522975128986079），以及 Basic/checksum/Enhanced 校验接受/拒绝用例。只有 Go 测试与 JS `handyid/validate` 轻量校验器测试直接读取该文件；其他语言绑定在各自测试中覆盖等价用例。
- 自定义字母表、长度范围与可选功能组合在固定 Seed 与选项下保持确定性；修改它们会改变编码，因此请将 Seed、字母表、长度范围与功能选项随已存储 ID 一起持久化。

各语言的功能示例与完整 API 文档见 [`bindings/`](bindings/README.zh-CN.md) 中的对应语言指南。

## 核心特性

- **为人工识别设计的字符表** — 默认 20 字符（`3457DFHJPRTaefhjnrty`），避开形近字符与易混大小写对，并区分大小写。
- **简短且无碰撞** — 从 4 位开始，长度段用满才增长；同一长度段内是一一对应映射，无需数据库、无需碰撞重试。
- **确定且可逆** — 相同 Seed + 槽位永远生成相同 ID，解码可在本地还原原始槽位。
- **默认模式下的轻量打乱** — ID 不是顺序流水号，也不是随机串：Seed 只是命名空间/置换参数，因此 `42` 这样稳定、易记、非秘密的 Seed 就已经在视觉上打乱序列。在 Basic 与 Enhanced 模式下 Seed 不是密钥：知道它的人可以生成并解码所有 ID。需要依赖秘密的密钥化密码学不可预测性时请开启 Cryptographic 模式。
- **Cryptographic 模式下的密码学安全不可预测性** — 开启 `cryptographic=true` 后，槽位在完整合法 ID 排名域上经 NIST SP 800-38G FF1（AES-256，10 轮）+ Cycle Walking 的密钥化置换生成（因此输出长度分布在配置范围内且以最大长度为主，而不是优先最短长度）；不知道高熵 Master Seed 的攻击者在域大小与观察量允许的安全界内难以预测或伪造未观察的 ID。因此，在使用高熵 Structured Seed、选择足够大的域（较长 ID/较大字母表）并自行实施授权、撤销与密钥轮换的前提下，它可用作令牌类不可猜测的不透明标识符。不改变未开启该模式时的输出或容量。
- **按需提供人工纠错与来源验证** — Checksum、Readability 规则、候选纠错、本地 Profile、可移植 Structured Seed、可选 Ed25519 签名都可用，但**默认全部关闭**。

## 功能

- **极简模式（Basic，默认）**：每个字符都用于编码数据，无需校验位、可读性过滤或 Profile。
- **Enhanced 模式（`enhanced=true`）**：固定配置，包含 1 位校验字符、整个最终 ID（含校验位边界）禁止相邻相同字符，默认总长度 4–16。总长度包含校验位，容量随之重新计算。
- **自定义可选功能（默认全部关闭）**：
  - **Checksum**（`{"checksum":{"enabled":true,"version":1}}`）检测意外的单字符替换和相邻交换；它与 Seed 无关，不是加密、Seed 来源验证或认证机制。
  - **Readability 优化**：在完整生成 ID（含校验字符）上限制连续相同字符、单字符出现次数与禁用模式，使用可逆受限 rank/unrank 编码并精确计算容量，恢复不依赖数据库或重试。
  - **候选纠错**：必须显式调用，返回所有合法候选，不修改输入，也不会在存在歧义时自动选择。
  - **本地 Seed Profile**：通过显式 `key-id` 选择历史 Seed，不依赖服务器或云端密钥服务。
  - **Structured Seed**：包含 128-bit Master Seed、HKDF-SHA-256 派生的编码 Seed、规范化配置以及 SHA-256 完整性摘要。
  - **可选 Ed25519 签名**（独立于 Enhanced，默认关闭）：使用独立可信公钥验证 Structured Seed 来源，不改变 ID、ID 长度或容量。
  - **可选短生产者签名（ID tag）**：可配置 tag 长度（默认 4 位）和布局（`unid+sign`、`unid+checksum+sign`、`unid+sign+checksum`）；checksum 和 signature 都由配置长度下的 unid 数据部分计算（例如 `y4PR` 或 `43R`），布局写入 Structured Seed 的 `features.signature`（关闭时省略以保持旧配置字节兼容）以便恢复。tag 选择使用精确 DP rank/unrank 在合法后缀位置上映射（覆盖整个最终 ID 及所有边界/checksum/tag 规则），不是暴力枚举；无合法后缀时返回 `id_signature_exhausted`。请为每个 Seed/组件使用独立的生产者密钥：多个 Seed 共用同一密钥时，错误 Seed 的编码仍会验签成功并解码为另一个槽位。默认 4 位（base 20 下最多约 17.3 bit）只作为在线验证时的轻量级来源检查；若要安全离线验证，tag 熵需至少 128 bit（`length >= ceil(128 / log2(base))`，默认 base 20 需要 30 位），或使用 Ed25519 签名 Structured Seed 验证 Seed 来源；防范攻击是另一个话题（严格密钥管理、限流/封禁等）。Go API 与 CLI：`SignSlot` / `VerifySignedID` / `-producer-key`；参见[错误 Seed 的编码与如何拒绝](#错误-seed-的编码与如何拒绝)。
  - **可选 Cryptographic 模式**（`cryptographic=true`）：在完整合法 ID 排名域上使用 NIST SP 800-38G FF1（AES-256，10 轮）+ Cycle Walking 的密钥化置换；要求高熵 Structured Seed，独立于 checksum/readability/Enhanced/签名组合，不改变未开启该模式时的输出或容量。

完整配置、格式、CLI 与各语言绑定操作见 [可选功能、配置与操作说明](docs/FEATURES.zh-CN.md)。

## 安全说明

Seed 是命名空间，不是秘密。在 Basic 与 Enhanced 模式下不是密码学构造：知道 Seed 与字母表的人可以生成或枚举所有编码，解码也从不证明身份，因此请选择稳定的 Seed、按组件上下文路由编码，不要把 Basic/Enhanced 编码当作认证令牌。Seed 映射是命名空间绑定而非认证绑定：使用另一个 Seed 生成的格式合法编码在当前 Seed 下会解码为另一个槽位而不会失败。若必须拒绝来自其他组件/Seed 的编码，请启用可选短生产者签名并为每个 Seed/组件使用独立生产者密钥（或使用可信公钥验证 Ed25519 签名 Structured Seed 的 Seed 来源），参见[错误 Seed 的编码与如何拒绝](#错误-seed-的编码与如何拒绝)。开启 Cryptographic 模式（`cryptographic=true`，要求高熵 Structured Seed）后，置换改为密钥化的 FF1/AES-256 + Cycle Walking，使 ID 在域大小与观察量允许的安全界内难以被未持有 Master Seed 的攻击者预测或伪造，可用于令牌类不透明标识符；但它仍不扩大 ID 域、不保护已被观察的映射，短 ID（如 4 字符默认段 160,000 个可能值）仍可被枚举，选定槽位查询也会泄露对应关系，Master Seed 一旦泄露所有 ID 都会暴露。作为令牌使用时，请使用高熵 Structured Seed 和足够大的域，并自行实施服务端授权、过期/撤销、传输安全与密钥轮换；ID 不能替代访问控制或密码哈希。在 Basic/Enhanced 模式下，公开或易记的 Seed 不提供保密性；敏感令牌类标识符请使用 Cryptographic 模式。可选 checksum 只检测意外输入错误；SHA-256 只检测 Structured Seed 的意外损坏；Ed25519（开启时）只在用独立可信公钥验签时证明持有签名私钥。该公钥应来自单独的信任锚：如果攻击者能同时替换一起存放的 Seed 与公钥，本地验签无法发现。它们都不会加密 Seed，也不会自动证明现实身份。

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
