[English](README.md) | 简体中文

# handyID for C# / .NET

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错。**

`handyid` 为手写工作流生成确定性、可逆的标识符——物联网设备标签、农场记录、外卖小票、
服装标签、户外配送与巡检单、维护记录。编码默认从 4 个字符开始，避开易混淆字形，无需
数据库即可还原回槽位。

C# 绑定是围绕 **Go 编译原生核心**（`libhandyid.so` / `libhandyid.dylib` /
`handyid.dll`）的轻量 P/Invoke 封装：编译后的快速运算、无冲突双射、确定性输出，运行时
无需 Go 工具链。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写的现场 ID 容易出错。** 物联网标签、农场记录、外卖小票、服装标签、配送单和
  维护记录仍需要人工抄写；易混淆字形（`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g`）
  以及大小写字母对（`K/k`）容易看错。
- **错误不易察觉。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或
  记录找不到时才发现不匹配。
- **离线 .NET 工具。** 桌面、工业和手持 .NET 应用无法总是联网查询数据库来解析或校验
  ID。
- **跨平台偏差。** 在 .NET 和后端服务中分别实现 ID 逻辑容易产生分歧，生成的编码在其
  他地方无法通过校验。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 围绕 Go 编译原生核心的轻量 P/Invoke 封装，无第三方依赖，运行时无需 Go 工具链。
- 清晰的异常信息，列出手工录入时允许的字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。
- 最小权限 P/Invoke 绑定：不使用 `System.Reflection`、不自定义动态 `DllImport` 解析器、
  不访问 shell；原生库使用标准 .NET 查找路径。这可减小漏洞面，并避免包安全扫描器报告
  动态代码执行能力。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 调用 `Validate` 并设置 `trim: true`；捕获 `HandyIdException` 并向
  操作员展示其消息（包括允许的字母表）。
- **稳定的组件种子：** 设备、订单、地块和巡检使用各自独立的种子。Seed 映射是命名空间
  绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝跨 Seed
  编码，请通过 Go API 或 CLI 使用可选短生产者签名，并按 Seed/组件使用独立密钥（此 C#
  封装不提供生产者签名 API；参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、Java、
  C++、C、CLI 和 WASI 中工作，并由共享的黄金测试向量验证。

```csharp
// 创建：种子 "42"、槽位 1 -> "y4PR" (string)（打印到标签上）。
string code = Generator.Encode("42", 1);

// 之后手工录入：去除空白、校验，出错时显示允许的字符。
try
{
    ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true);
}
catch (HandyIdException error)
{
    Console.Error.WriteLine(error.Message); // 包含允许的字母表
}
```

## 要求

- **.NET 6+**（`HandyId.csproj` 目标框架为 `net6.0`；测试使用 .NET 8 SDK 运行）
- 来自匹配 `handyid-c-*` 发布 zip 包的平台 C 共享库。将其放在应用同目录或系统库加载
  路径（macOS 的 `DYLD_LIBRARY_PATH`、Linux 的 `LD_LIBRARY_PATH`、Windows 的 `PATH`）；
  开发构建可从 `dist/c/<os>-<arch>/` 复制
- 每个版本支持 .NET 6+；更旧的 .NET 版本请从源码构建或适配：
  https://github.com/FachengG/handyid

## 发布 zip 包布局

```text
handyid-csharp-<version>/
  src/HandyID.cs
  src/HandyId.csproj
  tests/HandyId.Tests.csproj
  tests/Program.cs
  README.md
  README.zh-CN.md
```

将 `HandyID.cs` 添加到你的项目，或引用 `HandyId.csproj`。同时将平台原生库
（`libhandyid.so`、`libhandyid.dylib` 或 `handyid.dll`）复制到构建后的应用同目录，或
通过系统库加载路径暴露其目录。

## 快速开始

```csharp
using HandyId;

string code = Generator.Encode("42", 1);          // "y4PR" (string)
long slot = Generator.Decode("42", code);         // 1 (long)
string shuffled = Generator.Alphabet("42");       // "n7RehD3arPTFt54fyHjJ" (string)
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true); // ("y4PR", 1) (ValidationResult)
bool ok = Generator.Valid("42", "Hae3");          // true (bool)
string normalized = Generator.Normalize(" 57DF\n"); // "57DF" (string)
Console.WriteLine($"{code} {slot} {checked.Code} {checked.Slot} {ok} {normalized}"); // "y4PR 1 y4PR 1 True 57DF" (string)
Console.WriteLine(Generator.TotalSlots);          // 4311578947360000 (long)
```

## 特性

- **人工错误优先的默认值**——字母表 `3457DFHJPRTaefhjnrty`（20 个字符）排除易混淆字形
  和容易混淆的大小写字母对（`0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、
  `S/s`、`U/u`、`V/v`、`K/k`）；手工录入错误会包含所配置的字母表和长度范围。
- **确定、可逆、无冲突**——精确逆运算（默认 Feistel 或 Cryptographic 的 FF1）；无运行时随机数、盐值或冲突重试。
- **可定制**——每个操作都可选自定义可打印 ASCII 字母表和自定义长度范围（`1..32`，
  int64 安全）。
- **跨语言黄金测试向量**——与 Go、Python、JS/TS、Java、C/C++、CLI 和 WASI 使用相同
  的冻结测试向量验证。

### 可选功能（默认关闭）

Enhanced 模式：`Generator.EncodeWithFeatures(seed, slot, settingsJson: Generator.EnhancedSettings)`。

Cryptographic 模式：`Generator.StructureSeed(master, settingsJson: Generator.CryptographicSettings)`，再用 `Generator.SeedEncode(structuredSeed, slot)` / `SeedDecode`；要求高熵 Structured Seed。示例：`string master = "000102030405060708090a0b0c0d0e0f";` 与 `string structured = Generator.StructureSeed(master, settingsJson: Generator.CryptographicSettings);`，然后 `Generator.SeedEncode(structured, 1)` 返回 `"PTPHtneHR3j3"` (string)。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

### 功能示例

```csharp
using HandyId;

// 基础短 ID（所有可选功能关闭）：4 个字符。
string basic = Generator.Encode("42", 1);                    // "y4PR" (string)

// 仅校验和：默认范围 4–12 意味着 3 个数据字符 + 1 个校验和字符。
string checksum = Generator.EncodeWithFeatures("42", 1,
    settingsJson: Generator.ChecksumSettings);               // "43Ra" (string)

// 校验和与基础 4 字符数据部分对齐。
string aligned = Generator.EncodeWithFeatures("42", 1,
    minLength: 5, maxLength: 13, settingsJson: Generator.ChecksumSettings); // "y4PRf" (string)

// Enhanced：校验和 + 禁止相邻相同字符。
string enhanced = Generator.EncodeWithFeatures("42", 1,
    settingsJson: Generator.EnhancedSettings);               // "r4JF" (string)

string seed = "use-a-high-entropy-seed";
string code = Generator.EncodeWithFeatures(seed, 1, settingsJson: Generator.EnhancedSettings); // "JD4H" (string)
if (Generator.DecodeWithFeatures(seed, code, settingsJson: Generator.EnhancedSettings) != 1
    || !Generator.ValidCodeWithFeatures(code, settingsJson: Generator.EnhancedSettings))
{
    throw new InvalidOperationException("round-trip failed");
}
string material = "0123456789abcdef";
string structured = Generator.StructureSeed(material,
    settingsJson: Generator.EnhancedSettings);
var keys = Generator.Keygen();
string signed = Generator.SeedSign(structured, keys.PrivateKey, "device-key");
if (!Generator.SeedVerifyJson(signed, keys.PublicKey).Contains("valid"))
{
    throw new InvalidOperationException("signature verification failed");
}
if (Generator.SeedDecode(signed, Generator.SeedEncode(signed, 42)) != 42
    || !Generator.SeedValidate(signed, Generator.SeedEncode(signed, 42)))
{
    throw new InvalidOperationException("structured seed recovery failed");
}
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md

`Generator` 以下可选功能默认关闭： `CapacityForOptions`、`CapacityForOptions128`（超过 int64 用两个 int64 的 `Int128` 表示）、`AlphabetWithFeatures`、`EncodeWithFeatures`、`DecodeWithFeatures`、`ValidateCodeWithFeatures`、`ValidCodeWithFeatures`、`ValidateChecksum`、`SuggestCorrectionsJson`、Profile、Structured Seed（`StructureSeed`、`GenerateSeed`、`MigrateLegacySeed`、`InspectSeedJson`、`SeedEncode`、`SeedDecode`、`SeedValidate`）以及可选 Ed25519（`Keygen`、`SeedSign`、`SeedVerifyJson`、`SeedRemoveSignature`）。需要 .NET 6+（库目标框架为 `net6.0`；测试项目使用 .NET 8 SDK）。详见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。


## API 概览

命名空间 `HandyId`，静态类 `Generator`：

- 常量：`Generator.FormatVersion`（1）、`MinLength`（4）、`MaxLength`（12）、
  `BaseAlphabet`（`"3457DFHJPRTaefhjnrty"`）、`TotalSlots`（`4311578947360000L`）。
- `HandyIdException`，带 `ErrorCode`（`invalid_seed`、`invalid_alphabet`、
  `invalid_length`、`exhausted`、`invalid_code`、`buffer_too_small`、
  `library_not_found`、`internal`）。
- `ValidationResult(string Code, long Slot)`。

<table align="center">
  <thead>
    <tr>
      <th align="center">方法</th>
      <th align="center">用途</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>Encode(seed, slot, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">槽位 → 编码</td>
    </tr>
    <tr>
      <td align="center"><code>Decode(seed, code, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">编码 → 槽位</td>
    </tr>
    <tr>
      <td align="center"><code>Validate(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">校验并反向查找</td>
    </tr>
    <tr>
      <td align="center"><code>Valid(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">布尔校验</td>
    </tr>
    <tr>
      <td align="center"><code>Alphabet(seed, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">按种子洗牌的字母表</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlotsForAlphabet(string? alphabet = null)</code></td>
      <td align="center">字母表容量（默认长度范围）</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">字母表 + 长度范围的容量</td>
    </tr>
    <tr>
      <td align="center"><code>Normalize(input)</code>、<code>ValidateSeed(seed)</code>、<code>ValidCode(code)</code></td>
      <td align="center">辅助函数</td>
    </tr>
  </tbody>
</table>

`null` 或空字母表选择默认值；`0` 长度范围选择默认值 4/12。

## 自定义字母表与长度示例

```csharp
using HandyId;

// 默认字母表（种子 42）
Generator.Alphabet("42");          // "n7RehD3arPTFt54fyHjJ" (string)
Generator.Encode("42", 1);         // "y4PR" (string)
Generator.Encode("42", 42);        // "JaD3" (string)
Generator.Encode("42", 160000);    // "fDjP" (string)
Generator.Encode("42", 160001);    // "y4hPR" (string)
Generator.Encode("42", 4311578947360000L); // "TtaTfDy5eejP" (string)

// 十六进制字母表
string hexAlphabet = "0123456789ABCDEF";
Generator.Alphabet("42", hexAlphabet);                 // "46213DCBA87590EF" (string)
Generator.Encode("42", 1, hexAlphabet);                // "6E3C" (string)
Generator.Encode("42", 42, hexAlphabet);               // "3137" (string)
Generator.Decode("42", "3137", hexAlphabet);           // 42 (long)
Generator.Encode("42", 300239975153664L, hexAlphabet); // "C52F865344E6" (string)
Generator.TotalSlotsForAlphabet(hexAlphabet);          // 300239975153664 (long)

// 二进制字母表
string binaryAlphabet = "01";
Generator.Encode("42", 42, binaryAlphabet);   // "11111" (string)
Generator.Encode("42", 8176, binaryAlphabet); // "010001100001" (string)
Generator.TotalSlotsForAlphabet(binaryAlphabet); // 8176 (long)

// 自定义长度范围（默认字母表，2..4）
Generator.Encode("42", 1, null, 2, 4);      // "4R" (string)
Generator.Encode("42", 42, null, 2, 4);     // "54" (string)
Generator.Encode("42", 400, null, 2, 4);    // "DP" (string)
Generator.Encode("42", 401, null, 2, 4);    // "43R" (string)
Generator.Encode("42", 168400, null, 2, 4); // "fDjP" (string)
Generator.TotalSlotsForOptions(null, 2, 4); // 168400 (long)
Generator.Validate("42", "  4R ", trim: true, minLength: 2, maxLength: 4);
// ValidationResult { Code = 4R, Slot = 1 } (ValidationResult)

// 自定义字母表 + 自定义长度
Generator.Encode("42", 42, hexAlphabet, 2, 4);    // "DC" (string)
Generator.Encode("42", 257, hexAlphabet, 2, 4);   // "EBC" (string)
Generator.Encode("42", 69888, hexAlphabet, 2, 4); // "86E6" (string)
Generator.TotalSlotsForOptions(hexAlphabet, 2, 4); // 69888 (long)

// 错误
try {
    Generator.Encode("42", 1, "aab");       // throws HandyIdException; ErrorCode == "invalid_alphabet" (string)
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);     // "invalid_alphabet" (string)
}
try {
    Generator.Encode("42", 1, null, 5, 3);  // throws HandyIdException; ErrorCode == "invalid_length" (string)
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);     // "invalid_length" (string)
}
```

Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的格式合法编码在当前 Seed
下会解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。若必须拒绝来自其他组件/Seed 的
编码，请使用可选短生产者签名，并为每个 Seed/组件使用独立的生产者密钥（错误密钥或被篡改
的 tag 会以 `id_signature_verification_failed` 失败）；checksum 与 Seed 无关，多个 Seed
共用同一密钥时错误 Seed 的编码仍会验签成功并解码为另一个槽位。此 C# 封装不提供生产者
签名 API——请使用 Go API（`Options.Signature`、`SignSlot`/`VerifySignedID`）或 CLI
（`-producer-key`）。4 位 tag 是轻量级在线检查；离线验证需要至少 128 bit tag 熵
（base 20 下为 30 位），或使用由可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed
来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 完整 API 示例（所有暴露的 C# 符号）

```csharp
using HandyId;

string hexAlphabet = "0123456789ABCDEF";

// 常量
Console.WriteLine(Generator.FormatVersion); // 1 (int)
Console.WriteLine(Generator.MinLength);     // 4 (int)
Console.WriteLine(Generator.MaxLength);     // 12 (int)
Console.WriteLine(Generator.BaseAlphabet);  // "3457DFHJPRTaefhjnrty" (string)
Console.WriteLine(Generator.TotalSlots);    // 4311578947360000 (long)

// 辅助函数
Console.WriteLine(Generator.Normalize(" 57DF\n"));  // "57DF" (string)
Console.WriteLine(Generator.ValidateSeed("42"));    // True (bool)
Console.WriteLine(Generator.ValidateSeed("   "));   // False (bool)
Console.WriteLine(Generator.ValidCode("y4PR"));     // True (bool)
Console.WriteLine(Generator.ValidCode("579d"));     // False (bool)

// 字母表重载
Console.WriteLine(Generator.Alphabet("42"));                       // "n7RehD3arPTFt54fyHjJ" (string)
Console.WriteLine(Generator.Alphabet("42", hexAlphabet));          // "46213DCBA87590EF" (string)
Console.WriteLine(Generator.Alphabet("42", null, 2, 4));           // "n7RehD3arPTFt54fyHjJ" (string)

// 编码 / 解码（还原原始槽位）
Console.WriteLine(Generator.Encode("42", 1));                      // "y4PR" (string)
Console.WriteLine(Generator.Encode("42", 42));                     // "JaD3" (string)
Console.WriteLine(Generator.Encode("42", 42, hexAlphabet));        // "3137" (string)
Console.WriteLine(Generator.Encode("42", 1, null, 2, 4));          // "4R" (string)
Console.WriteLine(Generator.Encode("42", 42, hexAlphabet, 2, 4));  // "DC" (string)
Console.WriteLine(Generator.Decode("42", "y4PR"));                 // 1 (long)
Console.WriteLine(Generator.Decode("42", "3137", hexAlphabet));    // 42 (long)
Console.WriteLine(Generator.Decode("42", "4R", null, 2, 4));       // 1 (long)
Console.WriteLine(Generator.Decode("42", "DC", hexAlphabet, 2, 4)); // 42 (long)

// 校验 / valid
ValidationResult result = Generator.Validate("42", "  y4PR\n", trim: true);
Console.WriteLine($"{result.Code} {result.Slot}"); // "y4PR 1" (string)
Console.WriteLine(Generator.Validate("42", "y4PR").Slot); // 1 (long)
Console.WriteLine(Generator.Validate("42", " 4R ", true, null, 2, 4).Slot); // 1 (long)
Console.WriteLine(Generator.Valid("42", "Hae3"));                    // True (bool)
Console.WriteLine(Generator.Valid("42", "Hae3", false));             // True (bool)
Console.WriteLine(Generator.Valid("42", "DC", false, hexAlphabet, 2, 4)); // True (bool)
Console.WriteLine(Generator.Valid("42", "579d"));                    // False (bool)

// 容量辅助函数
Console.WriteLine(Generator.TotalSlotsForAlphabet(hexAlphabet)); // 300239975153664 (long)
Console.WriteLine(Generator.TotalSlotsForOptions(null, 2, 4));          // 168400 (long)
Console.WriteLine(Generator.TotalSlotsForOptions(hexAlphabet, 2, 4));   // 69888 (long)

// 通过 HandyIdException.ErrorCode 查看每种错误码
Action[] errors = {
    () => Generator.Encode("   ", 1),             // throws HandyIdException; ErrorCode == "invalid_seed" (string)
    () => Generator.Encode("42", 1, "aab"),       // throws HandyIdException; ErrorCode == "invalid_alphabet" (string)
    () => Generator.Encode("42", 1, null, 5, 3),  // throws HandyIdException; ErrorCode == "invalid_length" (string)
    () => Generator.Encode("42", 0, null, 2, 4),  // throws HandyIdException; ErrorCode == "exhausted" (string)
    () => Generator.Decode("42", "579d"),         // throws HandyIdException; ErrorCode == "invalid_code" (string)
};
foreach (Action run in errors) {
    try {
        run();
    } catch (HandyIdException error) {
        Console.WriteLine(error.ErrorCode);
    }
}
```

## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- C ABI 参考：https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md
- 格式规范：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
