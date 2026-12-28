[English](README.md) | 简体中文

# handyID

**面向 JavaScript 和 TypeScript 的简短、无歧义、便于人工识别的 ID —— 由 Go 编译的
WebAssembly 核心驱动。**

```bash
npm install handyid
```

`handyid` 生成确定性、可逆的短标识符，让人们阅读、书写、复制、口述和重新录入时更少
出错。它面向真实世界的手写流程——设备标签、农场记录、外卖小票、服装标签、配送与巡检单、
维护记录——在这些场景中，长 UUID 和易混淆字符会给人工操作带来错误。

核心由 Go 编写并编译为 WebAssembly，因此本包提供与 Go 库相同的快速、无冲突实现，
**无需 Go 工具链**、**无运行时依赖**，并**附带 TypeScript 类型**。

- **快速的 Go 编译核心**——默认功能使用无易混淆字形字母表上的确定性四轮 Feistel 置换；`cryptographic: true` 时切换为 FF1/AES-256 + Cycle Walking。无哈希、无盐值、无冲突重试、无运行时随机数。
- **精确还原**——`decode` 无需数据库即可还原原始从 1 开始的槽位。
- **人工错误安全的默认值**——默认字母表 `3457DFHJPRTaefhjnrty` 排除容易混淆的字形
  和大小写字母对（`0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、`S/s`、
  `U/u`、`V/v`、`K/k`）。
- **可定制**——可传入自己的字母表和长度范围（`1..32`，int64 安全）。
- **跨语言兼容**——与 Go、Python、Java、C#、C/C++、CLI 和 WASI 使用相同的冻结黄金
  测试向量验证。
- **可选 Cryptographic 模式**——启用 `cryptographic: true` 并提供高熵 Structured Seed 时，
  ID 使用密钥化 NIST SP 800-38G FF1（AES-256）+ Cycle Walking 置换；在域足够大且应用
  自行实现授权、过期/撤销与密钥轮换的前提下，可用作令牌类不透明标识符。
- **手工录入安全**——非法编码会抛出错误，列明允许的字母表和长度范围，帮助用户发现看错
  的字符。
- **同步轻量校验器**——`handyid/validate` 以纯 JavaScript 在无 WebAssembly、无依赖的
  情况下校验默认字母表的 Basic、checksum 与 Enhanced 编码，提供处理首尾空白的规范化
  辅助函数，且布尔型 `valid*` 函数对非字符串值返回 `false`；适合浏览器表单校验。
- **可生成纯字符串 Seed**——`generatePlainSeed()` 返回 32 位小写十六进制纯字符串 Seed，
  用于 Basic 命名空间随机化（不是密钥）。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写和口述的 ID 容易出错。** 设备标签、农场记录、外卖小票、服装标签、配送单和
  巡检记录需要人工转抄；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k` 等
  大小写字母对很容易混淆。
- **错误悄无声息。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或
  记录对不上时才发现不匹配。
- **浏览器和边缘负载处于离线环境。** 现场平板或自助终端可能无法连接数据库来解析 ID。
- **前后端实现偏差。** 前端用 JavaScript 重新实现 ID 逻辑，而后端使用 Go（或其他
  语言），会产生跨组件无法校验的编码。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码，可安全打印、口述和输入。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 在浏览器和 Node.js 中提供与 Go 编译版本相同的行为：WASM 核心、无运行时依赖，
  使用方无需 Go 工具链。
- 精确处理 64 位槽位（`bigint`/十进制字符串），且校验错误列出允许的字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 使用 `validate(seed, input, { trim: true })`；捕获 `HandyIDError` 并
  展示 `error.message`（其中列出允许的字符），方便用户纠正输入。
- **按组件隔离种子：** 在 Basic 与 Enhanced 模式下种子是命名空间/置换参数，不是秘密——每个组件选用稳定、易记的字符串；只有 Cryptographic 模式才需要高熵与保密性。Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝此类编码，请通过 Go API 或 CLI 使用可选短生产者签名，并按 Seed/组件使用独立密钥（JS 封装不提供生产者签名 API；参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、Java、C#、C/C++、CLI 和 WASI 中
  工作，并由共享的黄金测试向量验证。

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

// 创建：种子 "42"、槽位 1 -> "y4PR"（打印到标签上）。
const code = handyid.encode("42", 1); // "y4PR" (string)

// 之后手工录入：去除空白、校验，出错时显示允许的字符。
try {
  const checked = handyid.validate("42", "  y4PR\n", { trim: true });
  // { code: "y4PR", slot: 1n, valid: true } (object)
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.message); // string（列出允许字母表）
}
```

## 为什么快？（Go 编译的 WebAssembly）

标识符运算**不是**用 JavaScript 实现的。核心由 Go 编写并编译为 WebAssembly
（`handyid-js.wasm`），随本包一起分发：

- 默认 Feistel 置换（或 Cryptographic 模式的 FF1/AES-256 置换）、SHA-256 推导的字母表洗牌、校验和逆运算都以编译后的 WebAssembly 代码
  运行——远快于纯 JS 的字符串/循环实现，也不会受 JS 引擎 JIT 预热波动的影响；
- 相同的 Go 实现和黄金测试向量与 Go、Python、Java、C#、C/C++、CLI 和 WASI 版本共享，
  因此行为和性能保持一致；
- 槽位以十进制字符串跨越 JS 边界，并以 `bigint` 返回，64 位槽位保持精确，同时热路径
  仍只是一次 WASM 调用；
- 运行时无需 Go 工具链或 npm 依赖——编译后的 WASM 和 `wasm_exec.js` 运行时已包含在
  包中。

## 要求

- Node.js **18+**（ESM）或支持 WebAssembly 的现代浏览器
- 使用 TypeScript 时需要 TypeScript 4.7+（NodeNext 模块解析）

每个版本支持 Node.js 18+ 及支持 WebAssembly 的现代浏览器；更旧的运行时请从源码构建
或适配：https://github.com/FachengG/handyid。

## 快速开始

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

const code = handyid.encode("42", 1); // "y4PR" (string)
const slot = handyid.decode("42", code); // 1n (bigint)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true } (object)

console.log(handyid.valid("42", "Hae3")); // true (boolean)
console.log(handyid.alphabet("42")); // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.normalize(" 57DF\n")); // "57DF" (string)
console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(String(handyid.totalSlots())); // "4311578947360000" (string)
```

### TypeScript

```ts
import { loadHandyID, HandyIDError, type HandyID } from "handyid";

const handyid: HandyID = await loadHandyID();
const code: string = handyid.encode("42", 42); // "JaD3" (string)
const slot: bigint = handyid.decode("42", code); // 42n (bigint)
```

### 浏览器

本库不会发起网络请求。请使用你应用的资源加载方式（或自己请求）加载
`handyid-js.wasm`，并将得到的字节作为 `wasmBytes` 传入。`wasm_exec.js` 默认从包内
导入；`wasmExecURL` 可覆盖其位置，`wasmURL` 仅用于 Node.js 文件加载：

```js
const wasmResponse = await fetch("/wasm/handyid-js.wasm");
const wasmBytes = new Uint8Array(await wasmResponse.arrayBuffer());
const handyid = await loadHandyID({
  wasmBytes,
  // 可选：wasmExecURL: "/wasm/wasm_exec.js",
});
```

每个 ES 模块实例只缓存一个已初始化的 WASM 实例。显式传入字节可让封装不包含任何网络原语
（`fetch`、XHR、WebSocket）；这一最小权限设计可减小漏洞面，并避免包安全扫描器报告
网络访问能力。

在浏览器中若只需同步、无种子的默认字母表 Basic/checksum/Enhanced 校验，请改用纯
JavaScript 的 `handyid/validate` 子路径，无需加载 WebAssembly——参见下文
[同步校验：`handyid/validate`](#同步校验handyidvalidate)。

## 功能

核心格式为确定性的 format v1 标识符；以下可选功能默认关闭：

Basic 模式：种子是命名空间/置换参数，不是秘密——请选用稳定、易记的字符串（例如 `"42"` 或 `"my-app"`）。只有 Cryptographic 模式才需要高熵与保密性。可用 `handyid.inspectSeed("42")` 查看 Seed 元数据；JavaScript 与 Python 绑定都不提供与 Go `ValidatePlainSeed`/`NewPlainChecked` 等价的仅限纯字符串 Seed 的严格校验器。

Checksum 模式：`handyid.encodeWithFeatures(seed, slot, undefined, { checksum: true })` 会追加一个校验字符；配置的**总**长度中有一个字符被保留给校验和（例如总长度 5–13 会留下 4–12 个数据字符）。

Enhanced 模式：`handyid.encodeWithFeatures(seed, slot, undefined, { enhanced: true })` 同时启用校验和与禁止相邻相同字符的易读规则。

Cryptographic 模式：`handyid.structureSeed(masterHex, undefined, { cryptographic: true })`，再用 `handyid.seedEncode(structuredSeed, slot)` / `seedDecode`；向 `seedEncode`/`seedDecode` 传入 legacy seed 会抛出 `invalid_structured_seed`，而向 `encodeWithFeatures`/`decodeWithFeatures` 传入 `{ cryptographic: true }` 与 legacy seed 会抛出 `cryptographic_seed_required`。槽位在整个合法 ID 排名域上置换，因此输出以配置的最大长度为主（默认 4–12 时约 95% 为 12 字符）。

纯字符串 Seed 辅助：`handyid.generatePlainSeed()` 同步返回由 16 个随机字节生成的 32 位小写十六进制字符，用于 Basic 命名空间随机化；它不是密钥。

无种子校验：`handyid/validate` 无需 WebAssembly 即可同步校验默认字母表的 Basic、checksum 与 Enhanced 编码，并提供会先裁剪首尾空白的规范化变体；参见下文[同步校验：`handyid/validate`](#同步校验handyidvalidate)。

### 短 ID 功能示例

以下均为槽位 `1` 的真实输出。较长字面量会先单独赋值给变量。

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();

// 基础短 ID："y4PR"
const basic = handyid.encode("42", 1); // "y4PR" (string)
const basicSlot = handyid.decode("42", basic); // 1n (bigint)

// 仅校验和，默认总长度范围 4..12："43R" + 校验字符 "a"
const checksumCode = handyid.encodeWithFeatures("42", 1, undefined, { checksum: true }); // "43Ra" (string)
const checksumSlot = handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true }); // 1n (bigint)

// 仅校验和，minLength 5 / maxLength 13，使数据部分与基础 4 字符 ID 对齐："y4PR" + 校验字符 "f"
const alignedBounds = { checksum: true, minLength: 5, maxLength: 13 };
const alignedCode = handyid.encodeWithFeatures("42", 1, undefined, alignedBounds); // "y4PRf" (string)
const alignedSlot = handyid.decodeWithFeatures("42", alignedCode, undefined, alignedBounds); // 1n (bigint)

// Enhanced（校验和 + 禁止相邻相同字符），种子 "42"、槽位 1："r4JF"（4 字符：3 数据 + 校验和）
const enhancedCode = handyid.encodeWithFeatures("42", 1, undefined, { enhanced: true }); // "r4JF" (string)
const enhancedSlot = handyid.decodeWithFeatures("42", enhancedCode, undefined, { enhanced: true }); // 1n (bigint)

// 另一个稳定种子下的 Enhanced，槽位 1："Rrf5"
const seed = "my-app";
const otherSeedEnhanced = handyid.encodeWithFeatures(seed, 1, undefined, { enhanced: true }); // "Rrf5" (string)
if (handyid.decodeWithFeatures(seed, otherSeedEnhanced, undefined, { enhanced: true }) !== 1n) {
  throw new Error("round-trip failed");
}
if (handyid.suggestCorrections(otherSeedEnhanced, undefined, { enhanced: true }).status !== "VALID") {
  throw new Error("expected valid code");
}

// Cryptographic 模式：由 master 值生成 Structured Seed
const master = "000102030405060708090a0b0c0d0e0f";
const cryptoSeed = handyid.structureSeed(master, undefined, { cryptographic: true });
const cryptoCode = handyid.seedEncode(cryptoSeed, 1n); // "PTPHtneHR3j3" (string)
if (handyid.seedDecode(cryptoSeed, cryptoCode) !== 1n) {
  throw new Error("cryptographic round-trip failed");
}

// 带 Ed25519 签名的 Structured Seed
const keys = handyid.seedKeygen();
const structuredInput = "0123456789abcdef";
const structured = handyid.structureSeed(structuredInput, undefined, { enhanced: true });
const signed = handyid.seedSign(structured, keys.private_key, "device-key");
if (handyid.seedVerify(signed, keys.public_key).state !== "valid") {
  throw new Error("signature verification failed");
}
if (handyid.seedDecode(signed, handyid.seedEncode(signed, 42n)) !== 42n) {
  throw new Error("structured seed recovery failed");
}
```

### 跨语言短 ID 布局

JS 封装直接支持基础、校验和与 Enhanced 布局。4 字符生产者签名标签布局
（`y4PRT3TD`、`y4PRfT3TD`、`y4PRT3TDf`）由 Go API 和 CLI 提供（使用共享演示密钥
`KEY=AAECAwQFBgcICQoLDA0ODw`，base64url），JS 封装不提供生产者签名标签 API。相同种子与
选项在各语言中产出的 ID 一致。

| 布局 | 种子 | 编码 | 生成方式 |
| --- | --- | --- | --- |
| 基础 | `"42"` | `y4PR` | JS `encode` |
| 校验和，默认总长度 4–12 | `"42"` | `43Ra` | JS `encodeWithFeatures(..., { checksum: true })` |
| 校验和对齐，min 5 / max 13 | `"42"` | `y4PRf` | JS `encodeWithFeatures(..., { checksum: true, minLength: 5, maxLength: 13 })` |
| Enhanced | `"42"` | `r4JF` | JS `encodeWithFeatures(..., { enhanced: true })` |
| Enhanced，另一个稳定种子 | `"my-app"` | `Rrf5` | JS `encodeWithFeatures(..., { enhanced: true })` |
| 仅生产者签名（4 字符标签） | `"42"` | `y4PRT3TD` | Go API / CLI（`-producer-key "$KEY"`） |
| 校验和 + 生产者签名（`after_checksum`），min 5 / max 13 | `"42"` | `y4PRfT3TD` | Go API / CLI |
| 生产者签名 + 校验和（`before_checksum`），min 5 / max 13 | `"42"` | `y4PRT3TDf` | Go API / CLI |

默认字母表 Basic、checksum 与 Enhanced 编码的无种子格式校验可通过 `handyid/validate` 同步调用：`validCode("y4PR")`、`validCode("43Ra", { checksum: true })`、`validCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 })`、`validEnhancedCode("r4JF")` 返回 `true`，而 `validEnhancedCode("3337")` 返回 `false`。输入可能带首尾空白时请使用 `validCodeNormalized`/`validEnhancedCodeNormalized`；布尔型 `valid*` 函数接受任意值，对非字符串返回 `false`。主 WASM 绑定通过 `handyid.validateCode`/`handyid.validCode` 提供相同校验。

### 启用功能选项时的容量与 `totalSlots()`

`handyid.totalSlots(alphabet?, options?)` 只接受字母表和长度范围（`LengthOptions`），
返回普通 V1 格式的容量（`bigint`），会忽略 `checksum`、`readability`、`enhanced` 等
功能设置。需要按功能配置计算容量时，请使用 `handyid.capacityForOptions(alphabet?, options?)`
（同样返回 `bigint`）。当容量超过 int64 时，核心会以两个有符号 int64 半部（High/Low）
返回，`capacityForOptions` 会将它们拼装成一个 JS `bigint`，调用方仍只得到一个
`bigint` 值。

启用相邻相同字符检测（Enhanced 模式，或 readability 配置 `readability: true, maxConsecutiveSame: 1`）会减少
**每个**长度下合法 ID 的数量，因此每一段长度都会更快被填满（“消耗”更快），ID 会更早
进入更长长度；同一长度范围的总容量也小得多。对默认 20 进制字母表来说，禁止相邻相同
字符的数据串每增加一个字符约有 19 种选择而不是 20 种，并且启用校验和时校验字符也必须
与其相邻字符不同。启用校验和功能后，配置的**总**长度中有一个字符被保留给校验和（总长
4 实际只有 3 个数据字符）。Enhanced 的总容量 `16024522975128986079` 大于普通 4–12，
只是因为 Enhanced 默认 `maxLength` 为 16 而不是 12；限制到 4–12 后，Enhanced 容量为
`122961936936618`。

| 配置（默认字母表，20 进制） | 有效槽位（`bigint`） |
| --- | --- |
| 普通 V1，长度 4–12（`totalSlots()`） | `4311578947360000` |
| 校验和功能，总长度 4–12 | `215578947368000` |
| 仅易读性（`readability: true, maxConsecutiveSame: 1`，无校验和），4–12 | `2459238798954780` |
| Enhanced（`enhanced: true`，总长度 4–16） | `16024522975128986079` |
| Enhanced 限制到总长度 4–12 | `122961936936618` |

单长度对比（同一配置限制到单一长度）：

| 长度 | 普通 V1 | Enhanced |
| --- | ---: | ---: |
| 4 | `160000` | `6840` |
| 5 | `3200000` | `130321` |
| 12 | `4096000000000000` | `116490256415280` |

```js
const bounds5to13 = { minLength: 5, maxLength: 13 };

console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(handyid.totalSlots(undefined, bounds5to13)); // 86231578947200000n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true })); // 215578947368000n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true, minLength: 5, maxLength: 13 })); // 4311578947360000n (bigint)
console.log(handyid.capacityForOptions(undefined, { readability: true, maxConsecutiveSame: 1 })); // 2459238798954780n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true })); // 16024522975128986079n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 12 })); // 122961936936618n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 4 })); // 6840n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 5, maxLength: 5 })); // 130321n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 12, maxLength: 12 })); // 116490256415280n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 4, maxLength: 4 })); // 160000n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 5, maxLength: 5 })); // 3200000n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 12, maxLength: 12 })); // 4096000000000000n (bigint)
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md

`loadHandyID()` 以下可选功能默认关闭：

- `encodeWithFeatures`、`decodeWithFeatures`、`alphabetWithFeatures`、`capacityForOptions`（返回 `bigint`；超过 int64 的容量按两个 int64 拼装）
- `validateCode`、`validCode`、`validateChecksum`、`suggestCorrections`（显式调用，不修改输入）
- 选项：`enhanced`、`cryptographic`、`checksum`、`checksumVersion`、`readability`、`maxConsecutiveSame`、`maxOccurrences`、`forbiddenPatterns`、`checkChecksumBoundary`、`expectedLength`、`includeNonAdjacent`（`expectedLength` 与 `includeNonAdjacent` 用于 `suggestCorrections`）
- Profile：`profileActiveKeyID`、`profileEncode`、`profileDecode`
- Structured Seed：`structureSeed`、`generateSeed`、`migrateLegacySeed`、`inspectSeed`、`seedEncode`、`seedDecode`、`seedValidate`
- 可选 Ed25519：`seedKeygen`、`seedSign`、`seedVerify`（返回明确状态）、`seedRemoveSignature`

纯字符串 Seed 辅助：`generatePlainSeed()`（同步返回由 16 个随机字节生成的 32 位小写十六进制字符；用于 Basic 命名空间随机化，不是密钥）。

完整配置与操作说明见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。

## API

`loadHandyID(options?)` 加载并初始化模块，然后返回一个冻结的同步 API。

### `handyid.encode(seed, slot, alphabet?, options?)`

将基于 1 的槽位编码为短码，始终以 `string` 返回。

- `slot`：`bigint`、安全整数 `number` 或十进制字符串。例如 `1`（`number`）和
  `"1"`（十进制字符串）都会编码槽位 1。大于
  `Number.MAX_SAFE_INTEGER`（`9,007,199,254,740,991`）的数字槽位会抛出 `RangeError`；
  精确的 64 位槽位请使用 `bigint` 或十进制字符串。
- `alphabet?: string`：可选自定义字母表（省略 / `""` / `undefined` 表示默认）。
- `options?: { minLength?: number; maxLength?: number }`：可选自定义长度范围（省略或
  `0` 表示默认值 4 和 12）。

### `handyid.decode(seed, code, alphabet?, options?)`

将编码反向还原为从 1 开始的槽位，返回 `bigint`（例如 `1`）。不裁剪空白字符。使用
`String(slot)` 可得到普通十进制字符串，例如 `"1"`。

### `handyid.validate(seed, input, options?)`

校验并反向查找输入。返回 `{ code, slot: bigint, valid: true }`。其中 `slot` 字段是
`bigint`（例如 `1`），`code` 是 `string`。

选项：`{ trim?: boolean; alphabet?: string; minLength?: number; maxLength?: number }`。
`trim: true` 时先去除首尾空白（保留大小写）。

### `handyid.valid(seed, input, options?)`

`validate` 的布尔形式。遇到 `invalid_code` 返回 `false`；其他配置错误仍会抛出。

### `handyid.alphabet(seed, alphabet?, options?)`

返回所配置字母表和长度范围下按种子洗牌的字母表。

### `handyid.totalSlots(alphabet?, options?)`

无需创建生成器即可计算某配置下可寻址的从 1 开始的槽位数量，返回 `bigint`。它只接受
字母表和长度范围（`minLength`/`maxLength`），不了解功能设置。启用校验和、易读性或
Enhanced 模式时请改用 `capacityForOptions`——参见
[启用功能选项时的容量与 `totalSlots()`](#启用功能选项时的容量与-totalslots)。

### `handyid.capacityForOptions(alphabet?, options?)`

返回功能配置（`checksum`、`readability` 配合 `maxConsecutiveSame`、`enhanced` 以及长度
范围）下有效的从 1 开始的槽位数量（`bigint`）。超过 `Number.MAX_SAFE_INTEGER` 的容量
保持精确，超过 int64 的容量按两个 int64 拼装。

### `handyid.generatePlainSeed()`

同步生成纯字符串 Seed：通过 `globalThis.crypto.getRandomValues` 从 16 个随机字节生成 32 位小写十六进制字符的 `string`。用于 Basic 命名空间随机化（需要可复现时请选用稳定的易记 Seed）；它**不是密钥**。若 `globalThis.crypto.getRandomValues` 不可用，会抛出 `code` 为 `runtime_error` 的 `HandyIDError`。

```js
const plainSeed = handyid.generatePlainSeed();
console.log(plainSeed.length); // 32 (number)
console.log(/^[0-9a-f]{32}$/.test(plainSeed)); // true (boolean)
```

### `handyid.inspectSeed(value)`

返回纯字符串（legacy）或 Structured Seed 的 Seed 元数据：

```js
console.log(handyid.inspectSeed("42")); // { encoding: "v1", kind: "legacy", legacy: true } (object)
```

传入空白值会抛出 `code` 为 `invalid_seed` 的 `HandyIDError`。JavaScript 与 Python 绑定都不提供与 Go `ValidatePlainSeed`/`NewPlainChecked` 等价的仅限纯字符串 Seed 的严格校验器；`inspectSeed` 只返回元数据，不强制配置。需要拒绝 Structured Seed 形态时请在应用代码中校验 Seed，或使用 Go API。

### `handyid.normalize(input)`

返回 `string`：仅去除首尾 Unicode 空白；保留大小写；不做校验。

### 常量

`handyid.constants` 暴露默认格式元数据：

```js
{
  formatVersion: 1,                    // number
  minLength: 4,                        // number
  maxLength: 12,                       // number
  totalSlots: 4311578947360000n,        // bigint
  baseAlphabet: "3457DFHJPRTaefhjnrty", // string
  checksumDefaultVersion: 1,           // number
  checksumWidth: 1                     // number
}
```

`totalSlots` 是 `bigint`；`String(handyid.constants.totalSlots)` 为 `"4311578947360000"`。

## 默认格式与常量

```js
const handyid = await loadHandyID();

console.log(handyid.constants);
// {
//   formatVersion: 1,
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   baseAlphabet: "3457DFHJPRTaefhjnrty",
//   checksumDefaultVersion: 1,
//   checksumWidth: 1
// } (object)

console.log(handyid.alphabet("42"));      // "n7RehD3arPTFt54fyHjJ" (string; 洗牌后的默认字母表)
console.log(handyid.encode("42", 1));     // "y4PR" (string)
console.log(handyid.encode("42", 42));    // "JaD3" (string)
console.log(handyid.encode("42", 160000)); // "fDjP" (string; 最后一个 4 字符槽位)
console.log(handyid.encode("42", 160001)); // "y4hPR" (string; 第一个 5 字符槽位)
const lastSlot = 4311578947360000n;
console.log(handyid.encode("42", lastSlot)); // "TtaTfDy5eejP" (string; 最后一个槽位)
console.log(String(handyid.constants.totalSlots)); // "4311578947360000" (string)
```

## 自定义字母表与长度范围

字母表和 4–12 长度范围是默认值，而不是硬性限制。容量始终根据所配置的字母表和长度
范围计算。

### 自定义字母表

```js
// 十六进制字母表
const hex = "0123456789ABCDEF";
console.log(handyid.alphabet("42", hex));       // "46213DCBA87590EF" (string)
console.log(handyid.encode("42", 1, hex));      // "6E3C" (string)
console.log(handyid.encode("42", 42, hex));     // "3137" (string)
console.log(handyid.decode("42", "3137", hex)); // 42n (bigint)
const lastHexSlot = 300239975153664n;
console.log(handyid.encode("42", lastHexSlot, hex)); // "C52F865344E6" (string; 最后一个槽位)
console.log(handyid.totalSlots(hex));           // 300239975153664n (bigint)

// 二进制字母表
const binary = "01";
const lastBinarySlot = 8176n;
console.log(handyid.encode("42", 42, binary));    // "11111" (string)
console.log(handyid.encode("42", lastBinarySlot, binary)); // "010001100001" (string; 最后一个槽位)
console.log(handyid.decode("42", "11111", binary)); // 42n (bigint)
console.log(handyid.totalSlots(binary));          // 8176n (bigint)

// 不含易混淆字形的大写字母表（24 个字符）
const upper = "ABCDEFGHJKLMNPQRSTUVWXYZ";
console.log(handyid.alphabet("42", upper));     // "TPDLJERYSCZVUNKFQWMBAGXH" (string)
console.log(handyid.encode("42", 42, upper));   // "NVQZ" (string)
console.log(handyid.totalSlots(upper));         // 38108188628914176n (bigint)

// 数字字母表（10 进制）
const digits = "0123456789";
console.log(handyid.encode("42", 42, digits)); // "2830" (string)
console.log(handyid.totalSlots(digits));       // 1111111110000n (bigint)
```

### 自定义长度范围

`minLength` 和 `maxLength` 默认为 4 和 12。省略或传 `0` 表示默认；自定义范围必须满足
`1 <= minLength <= maxLength <= 32`，并且容量和轮运算不能超出 int64。

```js
const hex = "0123456789ABCDEF";
const binary = "01";

// 默认字母表，2..4 字符编码
const opts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, undefined, opts));   // "4R" (string)
console.log(handyid.encode("42", 42, undefined, opts));  // "54" (string)
console.log(handyid.encode("42", 400, undefined, opts)); // "DP" (string; 最后一个 2 字符槽位)
console.log(handyid.encode("42", 401, undefined, opts)); // "43R" (string; 第一个 3 字符槽位)
console.log(handyid.encode("42", 168400, undefined, opts)); // "fDjP" (string; 最后一个槽位)
console.log(handyid.totalSlots(undefined, opts));       // 168400n (bigint)
console.log(handyid.validate("42", "  4R ", { ...opts, trim: true }));
// { code: "4R", slot: 1n, valid: true } (object)

// 默认长度范围会拒绝过短的编码，并说明允许的范围
try {
  handyid.decode("42", "4R");
} catch (error) {
  console.log(error instanceof HandyIDError && error.code === "invalid_code"); // true (boolean)
  console.log(error.message.includes("4..12")); // true (boolean)
}

// 组合自定义字母表 + 自定义长度范围
const hexOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, hex, hexOpts));    // "EC" (string)
console.log(handyid.encode("42", 42, hex, hexOpts));   // "DC" (string)
console.log(handyid.encode("42", 256, hex, hexOpts));  // "66" (string; 最后一个 2 字符槽位)
console.log(handyid.encode("42", 257, hex, hexOpts));  // "EBC" (string; 第一个 3 字符槽位)
console.log(handyid.encode("42", 69888, hex, hexOpts)); // "86E6" (string; 最后一个槽位)
console.log(handyid.totalSlots(hex, hexOpts));         // 69888n (bigint)

// 二进制字母表 + 较短范围
const binOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, binary, binOpts));  // "00" (string)
console.log(handyid.encode("42", 4, binary, binOpts));  // "11" (string)
console.log(handyid.encode("42", 28, binary, binOpts)); // "0101" (string; 最后一个槽位)
console.log(handyid.totalSlots(binary, binOpts));       // 28n (bigint)

// 单字符最小长度 + 有界最大长度
const wideOpts = { minLength: 1, maxLength: 6 };
console.log(handyid.encode("42", 1, hex, wideOpts));      // "D" (string)
console.log(handyid.encode("42", 42, hex, wideOpts));     // "DB" (string)
console.log(handyid.totalSlots(hex, wideOpts));           // 17895696n (bigint)

// 非法配置示例
try {
  handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 });
} catch (error) {
  console.log(error.code); // "invalid_length" (string)
}
try {
  handyid.encode("42", 1, undefined, { minLength: 4, maxLength: 15 });
} catch (error) {
  console.log(error.code); // "invalid_length" (string)
}
try {
  handyid.encode("42", 1, "aab");
} catch (error) {
  console.log(error.code); // "invalid_alphabet" (string)
}
```

规则：

- 字母表：至少 2 个唯一的可打印 ASCII 字符（`0x21..0x7E`），不含空格。传入**原始**
  字母表；库会按种子对其洗牌。
- 长度：`1 <= minLength <= maxLength <= 32`，且容量和 Feistel 轮运算必须能放入
  `int64`（否则返回 `invalid_length` / `invalid_alphabet`）。
- 种子、字母表和长度范围都是部署格式的一部分——请将三者与存储的 ID 一起持久化。

**跨 Seed 行为：** Seed 映射是命名空间绑定，不是经过认证的绑定；另一个 Seed 的格式合法
编码在当前 Seed 下会解码为另一个槽位，格式或 checksum 校验不能证明 Seed 来源。请按组件
上下文路由编码，并保持种子稳定。若必须拒绝来自其他组件/Seed 的编码，请使用可选短生产者
签名，并为每个 Seed/组件使用独立的生产者密钥（错误密钥或被篡改的 tag 会以
`id_signature_verification_failed` 失败）；checksum 与 Seed 无关，多个 Seed 共用同一密钥
时错误 Seed 的编码仍会验签成功并解码为另一个槽位。JS 封装不提供生产者签名 API——请使用
Go API（`Options.Signature`、`SignSlot`/`VerifySignedID`）或 CLI（`-producer-key`）。4 位
tag 是轻量级在线检查；离线验证需要至少 128 bit tag 熵（base 20 下为 30 位），或使用由
可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed 来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 错误处理

错误会抛出带 `code` 属性的 `HandyIDError`：

```js
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError && error.code === "invalid_code") {
    console.error(error.message);
    // "handyid: invalid identifier code: character '9' at position 3 is not in the
    // alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)" (string)
  }
}
```

错误码：`invalid_seed`、`invalid_structured_seed`、`invalid_alphabet`、`invalid_length`、
`exhausted`、`invalid_code`、`invalid_slot`、`cryptographic_seed_required`、
`cryptographic_domain`、`unsupported_cryptographic_suite`、`capacity_overflow`、
`internal`、`runtime_error`。

`unsupported_lite_option` 只是 `handyid/validate` 子路径 `ValidationError` 的 code，不是
`HandyIDError` 的 code。

向 `seedEncode`/`seedDecode` 传入 legacy seed 会抛出 `invalid_structured_seed`；向 `encodeWithFeatures`/`decodeWithFeatures` 传入 `{ cryptographic: true }` 与 legacy seed 会抛出 `cryptographic_seed_required`。同步子路径 `handyid/validate` 抛出 `ValidationError`（不是 `HandyIDError`），并带有自己的 `code` 取值；见下一节。

## 同步校验：`handyid/validate`

`handyid/validate` 是纯 JavaScript 的 ESM 子路径（同步、无 WebAssembly、无依赖），用于按默认字母表 `3457DFHJPRTaefhjnrty`（20 进制）校验 format v1 编码。可独立于 `loadHandyID()` 导入：

```js
import {
  ALPHABET,
  BASIC_MAX_LENGTH,
  BASIC_MIN_LENGTH,
  CHECKSUM_VERSION,
  ENHANCED_MAX_LENGTH,
  ENHANCED_MIN_LENGTH,
  MAX_LENGTH,
  MIN_LENGTH,
  ValidationError,
  normalizeCode,
  validCode,
  validCodeNormalized,
  validEnhancedCode,
  validEnhancedCodeNormalized,
  validateCode,
  validateCodeNormalized,
  validateEnhancedCode,
  validateEnhancedCodeNormalized,
} from "handyid/validate";
```

导出项：

- `validateCode(code, options?)`——校验并返回与主绑定 `handyid.validateCode` 相同的结果结构：`{ valid: true, code, data, checksum, checksumOk, readabilityOk, length, dataLength, checksumVersion }`。失败时抛出 `ValidationError`（含 `.code`、`.valid === false`，以及可选的 `.result`、`.position`、`.character`、`.characterRune`、`.allowedAlphabet`、`.maxConsecutiveSame`、`.minLength`、`.maxLength`、`.checksumVersion`）；`code` 不是字符串时抛出 `TypeError`。不会裁剪首尾空白。
- `validCode(code, options?)`——布尔形式；对编码校验失败（`invalid_length`、`invalid_character`、`checksum_mismatch`、`readability_violation`）以及任意非字符串 `code` 返回 `false`。配置错误与不支持的选项错误仍会抛出。
- `validateCodeNormalized(code, options?)` / `validCodeNormalized(code, options?)`——先用 `normalizeCode` 裁剪首尾空白，再分别按 `validateCode`/`validCode` 处理。`validateCodeNormalized` 对非字符串 `code` 抛出 `TypeError`；`validCodeNormalized` 对非字符串 `code` 返回 `false`。
- `validateEnhancedCode(code)` / `validEnhancedCode(code)`——固定 Enhanced 配置（`enhanced: true`：checksum v1，整个最终 ID 禁止相邻相同字符，默认总长度 4–16）的快捷入口。不会裁剪首尾空白；`validEnhancedCode("3337")` 返回 `false`，非字符串值也返回 `false`。
- `validateEnhancedCodeNormalized(code)` / `validEnhancedCodeNormalized(code)`——先用 `normalizeCode` 裁剪，再应用固定 Enhanced 配置。`validate*` 变体对非字符串 `code` 抛出 `TypeError`；`valid*` 变体对非字符串 `code` 返回 `false`。
- `normalizeCode(input)`——按 Go `strings.TrimSpace` 语义去除首尾 Unicode 空白并保留大小写；不做校验；对非字符串输入抛出 `TypeError`。它会去除 U+0085（NEL）但**不会**去除 U+FEFF（BOM），与 JavaScript `String.prototype.trim()` 正好相反（后者去除 U+FEFF，但不去除 U+0085）；从现有校验代码迁移时请使用 `normalizeCode` 或 `*Normalized` 函数，而不是 `input.trim()`。
- 常量：`ALPHABET`——`"3457DFHJPRTaefhjnrty"`；`CHECKSUM_VERSION`——`1`；`MIN_LENGTH`——`4`；`MAX_LENGTH`——`12`；`BASIC_MIN_LENGTH`——`4`（`MIN_LENGTH` 的别名）；`BASIC_MAX_LENGTH`——`12`（`MAX_LENGTH` 的别名）；`ENHANCED_MIN_LENGTH`——`4`；`ENHANCED_MAX_LENGTH`——`16`。
- `ValidationError`——`validateCode`/`validateEnhancedCode`（及其 `*Normalized` 形式）在非法编码、非法配置与不支持的选项下抛出的错误类。字段与 Go `CodeError` 对齐：`code`、`valid === false`、可选 `result`、`position`（从 1 开始的字节位置）、`character`（首个出错原始字节的字符串形式，为向后兼容保留）、`characterRune`（出错字节位置解码后的 Unicode rune，字节序列不是合法 UTF-8 时回退为原始字节字符）、`allowedAlphabet`、`maxConsecutiveSame`、`minLength`/`maxLength`（所有编码校验错误都会提供实际生效范围）、`checksumVersion`（校验和错误时提供）。所有结构化细节也会出现在冻结的 `.details` 对象上。

校验按长度 → 字符 → 校验和（启用时）→ 可读性（启用时）的顺序执行，并在首个失败处停止。`validateCode`、`validateEnhancedCode` 及其 `*Normalized` 变体对非字符串 `code` 抛出 `TypeError`；`normalizeCode` 同样抛出 `TypeError`；布尔型 `validCode`、`validEnhancedCode` 及其 `*Normalized` 变体对非字符串值返回 `false`。

支持的选项子集：

- **Basic**：默认总长度 4–12 与默认字母表成员校验。
- **Checksum v1**（`checksum: true` 或 `enhanced: true`）：配置的**总**长度中有一个字符保留给校验和；采用 Damm 风格校验符号验证。默认总长度 4–12（Enhanced 为 4–16）。
- **Readability 连续重复规则**：仅在 `enhanced: true` 或 `readability` 为真（`readability: true`）时启用。启用后，`maxConsecutiveSame` 设置上限（默认 2；`0` 也表示 2；`1` 禁止任意相邻相同字符）。只传 `maxConsecutiveSame` 不会启用 readability；readability 被禁用时，readability 子选项（`maxConsecutiveSame`、`maxTotalOccurrencesPerCharacter`、`forbiddenPatterns`、`checkChecksumBoundary`）会被忽略。
- **Enhanced**（`enhanced: true`）：checksum v1，且整个最终 ID 的 `maxConsecutiveSame` 固定为 1；默认总长度 4–16。
- 支持范围内的自定义 `minLength`/`maxLength`。

不支持的请求会抛出 `error.code === "unsupported_lite_option"` 的 `ValidationError`：自定义字母表、`cryptographic: true`，以及未知选项键（包括 `maxOccurrences`；轻量入口的选项名是 `maxTotalOccurrencesPerCharacter`）。启用 readability（`enhanced: true` 或 `readability: true`）时，`maxTotalOccurrencesPerCharacter > 0`、非空 `forbiddenPatterns` 与 `checkChecksumBoundary` 也会抛出 `unsupported_lite_option`；readability 被禁用时这些子选项会被忽略。自定义字母表、Cryptographic 模式、出现次数上限、禁用模式或 checksum 边界选项请使用主 WebAssembly 绑定（`loadHandyID()`）。生产者签名 tag 不属于 JavaScript 封装，仅由 Go API 与 CLI 提供。

`validateCode`/`validateEnhancedCode` 抛出的 `ValidationError.code` 为 `invalid_length`、`invalid_character`、`checksum_mismatch`、`readability_violation`、`invalid_readability`、`invalid_enhanced_profile`、`unsupported_checksum_version` 或 `unsupported_lite_option`。

JS 轻量校验器测试与 Go 测试一样直接读取已发布的 `testdata/format_v1_feature_vectors.json`；其他语言绑定在各自测试中覆盖等价用例。

```js
const basicOk = validCode("y4PR"); // true (boolean)
const checksumOk = validCode("43Ra", { checksum: true }); // true (boolean)
const alignedOk = validCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }); // true (boolean)
const enhancedOk = validEnhancedCode("r4JF"); // true (boolean)
const badEnhanced = validEnhancedCode("3337"); // false (boolean)
const normalized = normalizeCode(" y4PR "); // "y4PR" (string)
const normalizedOk = validCodeNormalized(" y4PR "); // true (boolean)
const enhancedNormalizedOk = validEnhancedCodeNormalized(" r4JF "); // true (boolean)
const nonStringOk = validEnhancedCode(null); // false (boolean；任意非字符串值都返回 false)
const readabilityDisabled = validCode("y4PRR", { maxConsecutiveSame: 1 }); // true (boolean; 单独传入不会启用 readability)
const readabilityEnabled = validCode("y4PRR", { readability: true, maxConsecutiveSame: 1 }); // false (boolean)

const aligned = validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 });
// { valid: true, code: "y4PRf", data: "y4PR", checksum: "f", checksumOk: true,
//   readabilityOk: true, length: 5, dataLength: 4, checksumVersion: 1 } (object)

const enhanced = validateEnhancedCode("r4JF");
// { valid: true, code: "r4JF", data: "r4J", checksum: "F", checksumOk: true,
//   readabilityOk: true, length: 4, dataLength: 3, checksumVersion: 1 } (object)

try {
  validateEnhancedCode("3337");
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "readability_violation" (string)
    console.log(error.message);
    // "handyid: readability constraint violated: character '3' repeats more than 1 times consecutively" (string)
    console.log(error.position); // 2 (number)
    console.log(error.character); // "3" (string)
    console.log(error.characterRune); // "3" (string)
    console.log(error.maxConsecutiveSame); // 1 (number)
    console.log(error.minLength); // 4 (number)
    console.log(error.maxLength); // 16 (number)
  }
}

try {
  validateCode("43R4", { checksum: true });
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "checksum_mismatch" (string)
    console.log(error.checksumVersion); // 1 (number)
    console.log(error.minLength, error.maxLength); // 4 12 (number, number)
  }
}

try {
  validateCode("éabc");
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "invalid_character" (string)
    console.log(error.position); // 1 (number)
    console.log(error.character); // "Ã" (string；出错位置的原始字节)
    console.log(error.characterRune); // "é" (string；解码后的 Unicode rune)
    console.log(error.minLength, error.maxLength); // 4 12 (number, number)
  }
}

try {
  validateCode("y4PR", { cryptographic: true });
} catch (error) {
  console.log(error instanceof ValidationError && error.code === "unsupported_lite_option"); // true (boolean)
}

console.log(ALPHABET); // "3457DFHJPRTaefhjnrty" (string)
console.log(CHECKSUM_VERSION); // 1 (number)
console.log(MIN_LENGTH, MAX_LENGTH); // 4 12 (number, number)
console.log(BASIC_MIN_LENGTH, BASIC_MAX_LENGTH); // 4 12 (number, number)
console.log(ENHANCED_MIN_LENGTH, ENHANCED_MAX_LENGTH); // 4 16 (number, number)
```

最小 ESM/浏览器示例与适用于任意前端输入的辅助函数：

```js
import {
  ALPHABET,
  normalizeCode,
  validEnhancedCode,
  validEnhancedCodeNormalized,
} from "handyid/validate";

const cleaned = normalizeCode(" r4JF "); // "r4JF" (string；Go TrimSpace 语义)
console.log(ALPHABET); // "3457DFHJPRTaefhjnrty" (string)

// 布尔型辅助函数接受任意前端值；非字符串返回 false。
const isValidUNID = (v) => validEnhancedCode(typeof v === "string" ? v : String(v ?? ""));

// 或先裁剪首尾空白（Go strings.TrimSpace 语义）：
const isValidUNIDNormalized = (v) => validEnhancedCodeNormalized(String(v ?? ""));

isValidUNID("r4JF"); // true (boolean)
isValidUNIDNormalized(" r4JF "); // true (boolean)
isValidUNID(null); // false (boolean)
```

**浏览器中如何选择：**

- 需要同步、无种子的默认字母表 Basic/checksum/Enhanced 格式校验（表单校验、渲染时检查、`isValidUNID` 类辅助函数，可使用 `validEnhancedCode`/`validEnhancedCodeNormalized`，它们对非字符串值安全返回 `false`）时使用 **`handyid/validate`**。它无需加载 WASM、无需异步初始化，并与 WASM 绑定共享冻结的字母表与 checksum v1 表。
- 需要编解码、轻量入口子集之外的自定义字母表或长度/功能组合、Cryptographic 模式、出现次数上限、禁用模式、checksum 边界选项、Structured Seed 或 Ed25519 签名时使用 **`loadHandyID()`**（异步、WebAssembly）。生产者签名 tag 仅由 Go API 与 CLI 提供，不在此 JavaScript 封装中。

## 包内容

- `handyid.mjs` —— ES 模块封装
- `handyid.d.ts` —— TypeScript 声明
- `handyid-validate.mjs` —— `handyid/validate` 子路径的纯 JavaScript 同步校验器（无 WebAssembly）
- `handyid-validate.d.ts` —— `handyid/validate` 的 TypeScript 声明
- `handyid-js.wasm` —— Go 编译的 WebAssembly 核心
- `wasm_exec.js` —— Go WebAssembly 运行时加载器
- `package.json`、`README.md`、`README.zh-CN.md`

`package.json` 导出 `"."`（WebAssembly 封装）与 `"./validate"`（同步校验器），其 `files` 列表包含 `handyid.mjs`、`handyid.d.ts`、`handyid-validate.mjs`、`handyid-validate.d.ts` 与两个 README。

## 解码与还原原始槽位

`handyid.decode(seed, code, alphabet?, options?)` 无需数据库即可将任何合法编码反向还原
为从 1 开始的槽位（`bigint`）。编码本身始终是普通字符串（例如 `"y4PR"`）；需要打印或
存储普通十进制槽位时，使用 `String(slot)`（例如 `"1"`）。接受用户输入时，使用带
`{ trim: true }` 的 `validate` 可去除首尾空白，并在出错时抛出详细的 `invalid_code`
错误，列明允许的字母表和长度范围。

```js
const code = handyid.encode("42", 42);        // "JaD3" (string)
const recovered = handyid.decode("42", code); // 42n (bigint)
console.log(String(recovered));               // "42" (string)

console.log(handyid.decode("42", "y4PR"));    // 1n (bigint)
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true } (object)

// 自定义字母表 / 长度还原
const hex = "0123456789ABCDEF";
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n (bigint)
console.log(handyid.validate("42", "  EBC ", { trim: true, alphabet: hex, minLength: 2, maxLength: 4 }));
// { code: "EBC", slot: 257n, valid: true } (object)
```

## 完整 API 示例

下面展示了所有暴露的成员和错误码。

```js
import { loadHandyID, HandyIDError } from "handyid";

// loadHandyID(options?) —— Node 默认查找捆绑的 wasm/exec；浏览器传入 wasmBytes
const handyid = await loadHandyID();
// const handyid = await loadHandyID({
//   wasmBytes, // handyid-js.wasm 的 Uint8Array/ArrayBuffer（浏览器必需）
//   wasmExecURL: "/wasm/wasm_exec.js",
// });
const hex = "0123456789ABCDEF";

// 常量
console.log(handyid.constants.formatVersion); // 1 (number)
console.log(handyid.constants.minLength);     // 4 (number)
console.log(handyid.constants.maxLength);     // 12 (number)
console.log(handyid.constants.totalSlots);    // 4311578947360000n (bigint)
console.log(handyid.constants.baseAlphabet);  // "3457DFHJPRTaefhjnrty" (string)

// 规范化
console.log(handyid.normalize(" 57DF\n"));   // "57DF" (string)

// generatePlainSeed —— 32 位小写十六进制字符，用于 Basic 命名空间随机化（不是密钥）
const plainSeed = handyid.generatePlainSeed();
console.log(plainSeed.length); // 32 (number)
console.log(/^[0-9a-f]{32}$/.test(plainSeed)); // true (boolean)

// alphabet（默认、自定义字母表、自定义长度）
console.log(handyid.alphabet("42"));                     // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.alphabet("42", hex));                // "46213DCBA87590EF" (string)
console.log(handyid.alphabet("42", undefined, { minLength: 2, maxLength: 4 })); // "n7RehD3arPTFt54fyHjJ" (string)

// encode（默认、自定义字母表、自定义长度、组合）
console.log(handyid.encode("42", 1));          // "y4PR" (string)
console.log(handyid.encode("42", 1n));         // "y4PR" (string; bigint 槽位输入)
console.log(handyid.encode("42", "1"));        // "y4PR" (string; 十进制字符串槽位输入)
console.log(handyid.encode("42", 160001n)); // "y4hPR" (string)
console.log(handyid.encode("42", 42, hex)); // "3137" (string)
console.log(handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 })); // "4R" (string)
console.log(handyid.encode("42", 42, hex, { minLength: 2, maxLength: 4 })); // "DC" (string)

// decode —— 还原原始槽位（始终是 bigint；需要普通十进制时用 String()）
console.log(handyid.decode("42", "y4PR")); // 1n (bigint)
console.log(handyid.decode("42", "3137", hex)); // 42n (bigint)
console.log(handyid.decode("42", "4R", undefined, { minLength: 2, maxLength: 4 })); // 1n (bigint)
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n (bigint)
console.log(String(handyid.decode("42", "y4PR"))); // "1" (string)

// validate / valid
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true } (object)
console.log(handyid.validate("42", "3137", { alphabet: hex }));
// { code: "3137", slot: 42n, valid: true } (object)
console.log(handyid.valid("42", "Hae3")); // true (boolean)
console.log(handyid.valid("42", " no ", { trim: true })); // false (boolean)

// totalSlots（普通 V1 容量）与 capacityForOptions（含功能选项的容量）
console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(handyid.totalSlots(hex)); // 300239975153664n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 })); // 168400n (bigint)
console.log(handyid.totalSlots(hex, { minLength: 2, maxLength: 4 })); // 69888n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true })); // 215578947368000n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 12 })); // 122961936936618n (bigint)

// 每种错误码
const errorCases = [
  () => handyid.encode("   ", 1),                      // invalid_seed
  () => handyid.encode("42", 1, "aab"),                // invalid_alphabet
  () => handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 }), // invalid_length
  () => handyid.encode("42", 0, undefined, { minLength: 2, maxLength: 4 }), // exhausted
  () => handyid.decode("42", "579d"),                  // invalid_code
  () => handyid.encode("42", "not-a-number"),           // invalid_slot
];
for (const run of errorCases) {
  try {
    run();
  } catch (error) {
    console.log(error instanceof HandyIDError, error.code);
    // 例如 true "invalid_seed" (boolean, string)
  }
}
```

## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- 格式设计与保证：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 跨语言绑定指南：https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md
- 问题反馈：https://github.com/FachengG/handyid/issues
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
