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
- 精确处理 64 位槽位（`BigInt`/十进制字符串），且校验错误列出允许的字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 使用 `validate(seed, input, { trim: true })`；捕获 `HandyIDError` 并
  展示 `error.message`（其中列出允许的字符），方便用户纠正输入。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子；错误种子的编码
  不会报错，而是解码为另一个槽位。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、Java、C#、C/C++、CLI 和 WASI 中
  工作，并由共享的黄金测试向量验证。

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

// 创建：种子 "42"、槽位 1 -> "y4PR"（打印到标签上）。
const code = handyid.encode("42", 1);

// 之后手工录入：去除空白、校验，出错时显示允许的字符。
try {
  const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // slot 1n
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.message); // 列出允许的字母表
}
```

## 为什么快？（Go 编译的 WebAssembly）

标识符运算**不是**用 JavaScript 实现的。核心由 Go 编写并编译为 WebAssembly
（`handyid-js.wasm`），随本包一起分发：

- 默认 Feistel 置换（或 Cryptographic 模式的 FF1/AES-256 置换）、SHA-256 推导的字母表洗牌、校验和逆运算都以编译后的 WebAssembly 代码
  运行——远快于纯 JS 的字符串/循环实现，也不会受 JS 引擎 JIT 预热波动的影响；
- 相同的 Go 实现和黄金测试向量与 Go、Python、Java、C#、C/C++、CLI 和 WASI 版本共享，
  因此行为和性能保持一致；
- 槽位以十进制字符串跨越 JS 边界，并以 `BigInt` 返回，64 位槽位保持精确，同时热路径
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

const code = handyid.encode("42", 1); // "y4PR"
const slot = handyid.decode("42", code); // 1n (BigInt)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true }

console.log(handyid.valid("42", "Hae3")); // true
console.log(handyid.alphabet("42")); // "n7RehD3arPTFt54fyHjJ"
console.log(handyid.normalize(" 57DF\n")); // "57DF"
console.log(handyid.totalSlots()); // 4311578947360000n
```

### TypeScript

```ts
import { loadHandyID, HandyIDError, type HandyID } from "handyid";

const handyid: HandyID = await loadHandyID();
const code: string = handyid.encode("42", 42); // "JaD3"
const slot: bigint = handyid.decode("42", code); // 42n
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

## 功能

核心格式为确定性的 format v1 标识符；以下可选功能默认关闭：

Enhanced 模式：`handyid.encodeWithFeatures(seed, slot, undefined, { enhanced: true })`。

Cryptographic 模式：`handyid.structureSeed(masterHex, undefined, { cryptographic: true })`，再用 `handyid.seedEncode(structuredSeed, slot)` / `seedDecode`；legacy seed 会返回 `cryptographic_seed_required`。槽位在整个合法 ID 排名域上置换，因此输出以配置的最大长度为主（默认 4–12 时约 95% 为 12 字符）。

### 功能示例

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "use-a-high-entropy-seed";
const code = handyid.encodeWithFeatures(seed, 1n, undefined, { enhanced: true }); // "JD4H"
if (handyid.decodeWithFeatures(seed, code, undefined, { enhanced: true }) !== 1n) {
  throw new Error("round-trip failed");
}
if (handyid.suggestCorrections(code, undefined, { enhanced: true }).status !== "VALID") {
  throw new Error("expected valid code");
}
const cryptoSeed = handyid.structureSeed(
  "000102030405060708090a0b0c0d0e0f", undefined, { cryptographic: true },
);
const cryptoCode = handyid.seedEncode(cryptoSeed, 1n); // "PTPHtneHR3j3"
if (handyid.seedDecode(cryptoSeed, cryptoCode) !== 1n) {
  throw new Error("cryptographic round-trip failed");
}
const keys = handyid.seedKeygen();
const structured = handyid.structureSeed("0123456789abcdef", undefined, { enhanced: true });
const signed = handyid.seedSign(structured, keys.private_key, "device-key");
if (handyid.seedVerify(signed, keys.public_key).state !== "valid") {
  throw new Error("signature verification failed");
}
if (handyid.seedDecode(signed, handyid.seedEncode(signed, 42n)) !== 42n) {
  throw new Error("structured seed recovery failed");
}
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md

`loadHandyID()` 以下可选功能默认关闭：

- `encodeWithFeatures`、`decodeWithFeatures`、`alphabetWithFeatures`、`capacityForOptions`（返回 `BigInt`；超过 int64 的容量按两个 int64 拼装）
- `validateCode`、`validCode`、`validateChecksum`、`suggestCorrections`（显式调用，不修改输入）
- 选项：`enhanced`、`cryptographic`、`checksum`、`checksumVersion`、`readability`、`maxConsecutiveSame`、`maxOccurrences`、`forbiddenPatterns`、`checkChecksumBoundary`
- Profile：`profileActiveKeyID`、`profileEncode`、`profileDecode`
- Structured Seed：`structureSeed`、`generateSeed`、`migrateLegacySeed`、`inspectSeed`、`seedEncode`、`seedDecode`、`seedValidate`
- 可选 Ed25519：`seedKeygen`、`seedSign`、`seedVerify`（返回明确状态）、`seedRemoveSignature`

完整配置与操作说明见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。

## API

`loadHandyID(options?)` 加载并初始化模块，然后返回一个冻结的同步 API。

### `handyid.encode(seed, slot, alphabet?, options?)`

将基于 1 的槽位编码为短码。

- `slot`：`bigint`、安全整数 `number` 或十进制字符串。大于 `Number.MAX_SAFE_INTEGER`
  的数字槽位会抛出 `RangeError`；精确的 64 位槽位请使用 `bigint` 或十进制字符串。
- `alphabet?: string`：可选自定义字母表（省略 / `""` / `undefined` 表示默认）。
- `options?: { minLength?: number; maxLength?: number }`：可选自定义长度范围（省略或
  `0` 表示默认值 4 和 12）。

### `handyid.decode(seed, code, alphabet?, options?)`

将编码反向还原为从 1 开始的槽位，返回 `bigint`。不裁剪空白字符。

### `handyid.validate(seed, input, options?)`

校验并反向查找输入。返回 `{ code, slot: bigint, valid: true }`。

选项：`{ trim?: boolean; alphabet?: string; minLength?: number; maxLength?: number }`。
`trim: true` 时先去除首尾空白（保留大小写）。

### `handyid.valid(seed, input, options?)`

`validate` 的布尔形式。遇到 `invalid_code` 返回 `false`；其他配置错误仍会抛出。

### `handyid.alphabet(seed, alphabet?, options?)`

返回所配置字母表和长度范围下按种子洗牌的字母表。

### `handyid.totalSlots(alphabet?, options?)`

无需创建生成器即可计算某配置下可寻址的从 1 开始的槽位数量。

### `handyid.normalize(input)`

仅去除首尾 Unicode 空白；保留大小写；不做校验。

### 常量

`handyid.constants` 暴露默认格式元数据：

```js
{
  formatVersion: 1,
  minLength: 4,
  maxLength: 12,
  totalSlots: 4311578947360000n,
  baseAlphabet: "3457DFHJPRTaefhjnrty"
}
```

## 默认格式与常量

```js
const handyid = await loadHandyID();

console.log(handyid.constants);
// {
//   formatVersion: 1,
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   baseAlphabet: "3457DFHJPRTaefhjnrty"
// }

console.log(handyid.alphabet("42"));      // "n7RehD3arPTFt54fyHjJ"（洗牌后的默认字母表）
console.log(handyid.encode("42", 1));     // "y4PR"
console.log(handyid.encode("42", 42));    // "JaD3"
console.log(handyid.encode("42", 160000)); // "fDjP"     （最后一个 4 字符槽位）
console.log(handyid.encode("42", 160001)); // "y4hPR"    （第一个 5 字符槽位）
console.log(handyid.encode("42", 4311578947360000n)); // "TtaTfDy5eejP"（最后一个槽位）
```

## 自定义字母表与长度范围

字母表和 4–12 长度范围是默认值，而不是硬性限制。容量始终根据所配置的字母表和长度
范围计算。

### 自定义字母表

```js
// 十六进制字母表
const hex = "0123456789ABCDEF";
console.log(handyid.alphabet("42", hex));       // "46213DCBA87590EF"
console.log(handyid.encode("42", 1, hex));      // "6E3C"
console.log(handyid.encode("42", 42, hex));     // "3137"
console.log(handyid.decode("42", "3137", hex)); // 42n
console.log(handyid.encode("42", 300239975153664n, hex)); // "C52F865344E6"（最后一个槽位）
console.log(handyid.totalSlots(hex));           // 300239975153664n

// 二进制字母表
console.log(handyid.encode("42", 42, "01"));    // "11111"
console.log(handyid.encode("42", 8176n, "01")); // "010001100001"（最后一个槽位）
console.log(handyid.decode("42", "11111", "01")); // 42n
console.log(handyid.totalSlots("01"));          // 8176n

// 不含易混淆字形的大写字母表（24 个字符）
const upper = "ABCDEFGHJKLMNPQRSTUVWXYZ";
console.log(handyid.alphabet("42", upper));     // "TPDLJERYSCZVUNKFQWMBAGXH"
console.log(handyid.encode("42", 42, upper));   // "NVQZ"
console.log(handyid.totalSlots(upper));         // 38108188628914176n

// 数字字母表（10 进制）
console.log(handyid.encode("42", 42, "0123456789")); // "2830"
console.log(handyid.totalSlots("0123456789"));       // 1111111110000n
```

### 自定义长度范围

`minLength` 和 `maxLength` 默认为 4 和 12。省略或传 `0` 表示默认；自定义范围必须满足
`1 <= minLength <= maxLength <= 32`，并且容量和轮运算不能超出 int64。

```js
// 默认字母表，2..4 字符编码
const opts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, undefined, opts));   // "4R"
console.log(handyid.encode("42", 42, undefined, opts));  // "54"
console.log(handyid.encode("42", 400, undefined, opts)); // "DP"   （最后一个 2 字符槽位）
console.log(handyid.encode("42", 401, undefined, opts)); // "43R"  （第一个 3 字符槽位）
console.log(handyid.encode("42", 168400, undefined, opts)); // "fDjP"（最后一个槽位）
console.log(handyid.totalSlots(undefined, opts));       // 168400n
console.log(handyid.validate("42", "  4R ", { ...opts, trim: true }));
// { code: "4R", slot: 1n, valid: true }

// 默认长度范围会拒绝过短的编码，并说明允许的范围
try {
  handyid.decode("42", "4R");
} catch (error) {
  console.log(error instanceof HandyIDError && error.code === "invalid_code"); // true
  console.log(error.message.includes("4..12")); // true
}

// 组合自定义字母表 + 自定义长度范围
const hexOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, hex, hexOpts));    // "EC"
console.log(handyid.encode("42", 42, hex, hexOpts));   // "DC"
console.log(handyid.encode("42", 256, hex, hexOpts));  // "66"   （最后一个 2 字符槽位）
console.log(handyid.encode("42", 257, hex, hexOpts));  // "EBC"  （第一个 3 字符槽位）
console.log(handyid.encode("42", 69888, hex, hexOpts)); // "86E6"（最后一个槽位）
console.log(handyid.totalSlots(hex, hexOpts));         // 69888n

// 二进制字母表 + 较短范围
const binOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, "01", binOpts));  // "00"
console.log(handyid.encode("42", 4, "01", binOpts));  // "11"
console.log(handyid.encode("42", 28, "01", binOpts)); // "0101"（最后一个槽位）
console.log(handyid.totalSlots("01", binOpts));       // 28n

// 单字符最小长度 + 有界最大长度
const wideOpts = { minLength: 1, maxLength: 6 };
console.log(handyid.encode("42", 1, hex, wideOpts));      // "D"
console.log(handyid.encode("42", 42, hex, wideOpts));     // "DB"
console.log(handyid.totalSlots(hex, wideOpts));           // 17895696n

// 非法配置示例
try {
  handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 });
} catch (error) {
  console.log(error.code); // "invalid_length"
}
try {
  handyid.encode("42", 1, undefined, { minLength: 4, maxLength: 15 });
} catch (error) {
  console.log(error.code); // "invalid_length"
}
try {
  handyid.encode("42", 1, "aab");
} catch (error) {
  console.log(error.code); // "invalid_alphabet"
}
```

规则：

- 字母表：至少 2 个唯一的可打印 ASCII 字符（`0x21..0x7E`），不含空格。传入**原始**
  字母表；库会按种子对其洗牌。
- 长度：`1 <= minLength <= maxLength <= 32`，且容量和 Feistel 轮运算必须能放入
  `int64`（否则返回 `invalid_length` / `invalid_alphabet`）。
- 种子、字母表和长度范围都是部署格式的一部分——请将三者与存储的 ID 一起持久化。

**错误种子警告：** 另一个种子的格式合法编码不会被检测出来；在错误种子下它会解码为
不同的槽位。请按组件上下文路由编码，并保持种子稳定。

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
    // handyid: invalid identifier code: character '9' at position 3 is not in the
    // alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
  }
}
```

错误码：`invalid_seed`、`invalid_alphabet`、`invalid_length`、`exhausted`、
`invalid_code`、`invalid_slot`、`cryptographic_seed_required`、`cryptographic_domain`、
`unsupported_cryptographic_suite`、`capacity_overflow`、`internal`、`runtime_error`。

## 包内容

- `handyid.mjs` —— ES 模块封装
- `handyid.d.ts` —— TypeScript 声明
- `handyid-js.wasm` —— Go 编译的 WebAssembly 核心
- `wasm_exec.js` —— Go WebAssembly 运行时加载器
- `package.json`、`README.md`、`README.zh-CN.md`

## 解码与还原原始槽位

`handyid.decode(seed, code, alphabet?, options?)` 无需数据库即可将任何合法编码反向还原
为从 1 开始的槽位（`BigInt`）。接受用户输入时，使用带 `{ trim: true }` 的 `validate`
可去除首尾空白，并在出错时抛出详细的 `invalid_code` 错误，列明允许的字母表和长度范围。

```js
const code = handyid.encode("42", 42);        // "JaD3"
const recovered = handyid.decode("42", code); // 42n

console.log(handyid.decode("42", "y4PR"));    // 1n
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true }

// 自定义字母表 / 长度还原
const hex = "0123456789ABCDEF";
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n
console.log(handyid.validate("42", "  EBC ", { trim: true, alphabet: hex, minLength: 2, maxLength: 4 }));
// { code: "EBC", slot: 257n, valid: true }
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

// 常量
console.log(handyid.constants.formatVersion); // 1
console.log(handyid.constants.minLength);     // 4
console.log(handyid.constants.maxLength);     // 12
console.log(handyid.constants.totalSlots);    // 4311578947360000n
console.log(handyid.constants.baseAlphabet);  // "3457DFHJPRTaefhjnrty"

// 规范化
console.log(handyid.normalize(" 57DF\n"));   // "57DF"

// alphabet（默认、自定义字母表、自定义长度）
console.log(handyid.alphabet("42"));                     // "n7RehD3arPTFt54fyHjJ"
console.log(handyid.alphabet("42", "0123456789ABCDEF")); // "46213DCBA87590EF"
console.log(handyid.alphabet("42", undefined, { minLength: 2, maxLength: 4 })); // "n7RehD3arPTFt54fyHjJ"

// encode（默认、自定义字母表、自定义长度、组合）
console.log(handyid.encode("42", 1));          // "y4PR"
console.log(handyid.encode("42", 160001n)); // "y4hPR"（bigint 槽位）
console.log(handyid.encode("42", 42, "0123456789ABCDEF")); // "3137"
console.log(handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 })); // "4R"
console.log(handyid.encode("42", 42, "0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // "DC"

// decode —— 还原原始槽位
console.log(handyid.decode("42", "y4PR")); // 1n
console.log(handyid.decode("42", "3137", "0123456789ABCDEF")); // 42n
console.log(handyid.decode("42", "4R", undefined, { minLength: 2, maxLength: 4 })); // 1n
console.log(handyid.decode("42", "DC", "0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // 42n

// validate / valid
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true }
console.log(handyid.validate("42", "3137", { alphabet: "0123456789ABCDEF" }));
// { code: "3137", slot: 42n, valid: true }
console.log(handyid.valid("42", "Hae3")); // true
console.log(handyid.valid("42", " no ", { trim: true })); // false

// totalSlots
console.log(handyid.totalSlots()); // 4311578947360000n
console.log(handyid.totalSlots("0123456789ABCDEF")); // 300239975153664n
console.log(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 })); // 168400n
console.log(handyid.totalSlots("0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // 69888n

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
