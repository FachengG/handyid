[English](README.md) | 简体中文

# handyID for C++

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错。**

这是围绕 Go 编译的 `handyid` C 共享库的仅头文件 C++17 封装。核心运算（确定性字母表
洗牌 + 默认四轮 Feistel 置换，或 `cryptographic=true` 时的 FF1/AES-256 + Cycle Walking）以编译后的 Go 机器码运行，为手写 ID 工作流提供快速、无冲突
的编码和精确的反向查找：物联网标签、农场记录、外卖小票、服装标签、户外配送与巡检单、
维护记录。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写 ID 容易看错。** 物联网设备标签、农场设备、外卖小票、服装标签以及配送/巡检单上的
  ID 需要人工转抄和重新录入；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k`
  等大小写字母对很容易混淆。
- **静默的解释错误。** 打错一个字符后的编码可能仍然格式合法，却解码为错误的槽位。
  若需拒绝跨组件/错误 Seed 编码，可启用可选短生产者签名并按组件使用独立生产者密钥。
- **离线 C++ 应用。** 嵌入式、桌面和手持 C++ 工具无法总是联网查询数据库来解释或校验
  某个 ID。
- **不同团队重复实现逻辑。** C++ 和后端服务各自重新实现 ID 编码，导致两侧结果不一致。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码，打印清晰。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 基于经过测试的 Go 编译 C 核心的仅头文件 C++17 封装，异常信息清晰，并包含用于手工
  录入提示的允许字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化，并在所有
  其他语言绑定间共享。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并持久化保存槽位 + 种子 +
  字母表 + 长度范围。
- **手工录入：** 开启裁剪后进行规范化并调用 `validate`；捕获 `handyid::Error` 并展示
  `what()`（其中列出允许的字符），方便操作员纠正输入。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子。Seed 映射是
  命名空间绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝
  跨 Seed 编码，请通过 Go API 或 CLI 使用可选短生产者签名，并按 Seed/组件使用独立密钥
  （此 C++ 封装不提供生产者签名 API；参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、Java、
  C#、C、CLI 和 WASI 中工作，并由共享的黄金测试向量验证。

```cpp
// 创建：种子 "42"、槽位 1 -> "y4PR" (std::string)（打印到标签上）。
handyid::Generator g("42");
std::string code = g.encode(1);

// 之后手工录入：去除空白、校验，出错时显示允许的字母表。
try {
    auto checked = g.validate("  y4PR\n", true); // code "y4PR" (std::string), slot 1 (std::int64_t)
} catch (const handyid::Error& error) {
    std::cerr << error.what() << "\n";           // 列出允许的字符
}
```

## 要求

- C++17 编译器
- `handyid.h` 和平台 C 共享库（`libhandyid.so` / `libhandyid.dylib` /
  `handyid.dll`），两者都包含在 C 发布 zip 包中
- 支持：Linux amd64/arm64、macOS arm64/x86_64、Windows amd64；每个版本支持上述
  平台/编译器（更旧的目标可从源码构建）

## 发布 zip 包布局

```text
handyid-cpp-<version>/
  cpp/handyid.hpp
  c/handyid.h
  example.cpp
  README.md
  README.zh-CN.md
```

`handyid.hpp` 包含 `../c/handyid.h`，因此请保持 `cpp/` 和 `c/` 目录在一起。还需链接
平台 C 库（来自匹配的 `handyid-c-*` zip 包）。

```bash
c++ -std=c++17 -Ihandyid-cpp-<version>/cpp example.cpp \
  -Lpath/to/lib -lhandyid -Wl,-rpath,path/to/lib
```

## 快速开始

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    using handyid::Generator;

    Generator g("42");
    std::cout << g.encode(1) << "\n";          // "y4PR" (std::string)
    std::cout << g.decode("y4PR") << "\n";     // 1 (std::int64_t)
    std::cout << g.alphabet() << "\n";         // "n7RehD3arPTFt54fyHjJ" (std::string)

    handyid::ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // "y4PR" (std::string), 1 (std::int64_t)
    std::cout << g.valid("Hae3") << "\n";      // 1 (bool)
}
```

## 特性

- **人工错误优先的默认值**——字母表 `3457DFHJPRTaefhjnrty`（20 个字符）排除易混淆字形
  和容易混淆的大小写字母对（`0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、
  `S/s`、`U/u`、`V/v`、`K/k`）；手工录入错误会包含允许的字母表和长度范围。
- **确定、可逆、无冲突**——精确逆运算（默认 Feistel 或 Cryptographic 的 FF1）；相同的种子 + 槽位始终得到相同的
  编码；无运行时随机数或重试循环。
- **可定制**——每个 `Generator` 可使用自定义可打印 ASCII 字母表和长度范围
  （`1..32`，int64 安全）。
- **仅头文件 C++17**——对 C ABI 的轻量 RAII/异常封装；除标准库外无其他 C++ 运行时
  依赖。
- **跨语言黄金测试向量**——与 Go、Python、JS/TS、Java、C#、C、CLI 和 WASI 遵循相同的
  格式约定。

### 可选功能（默认关闭）

Enhanced 模式：`handyid::encodeWithFeatures(seed, slot, {}, 0, 0, "{\"enhanced\":true}")`。

Cryptographic 模式：`handyid::structureSeed(master, "", 0, 0, "{\"cryptographic\":true}")`，再用 `handyid::seedEncode(structuredSeed, slot)` / `seedDecode`；要求带 128-bit master 的高熵 Structured Seed。使用下方功能示例中的示例 master 时，槽位 1 编码为 `"PTPHtneHR3j3"`。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

### 功能示例

```cpp
const std::string checksumJson = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
const std::string enhancedJson = "{\"enhanced\":true}";
const std::string longSeed = "use-a-high-entropy-seed";
const std::string seedMaterial = "0123456789abcdef";
const std::string master = "000102030405060708090a0b0c0d0e0f";
const std::string cryptoJson = "{\"cryptographic\":true}";

// 基础格式：种子 "42"、槽位 1 -> "y4PR" (std::string)
const std::string basic = handyid::Generator("42").encode(1);

// 校验和，默认范围 4..12 总长度：槽位 1 -> "43Ra" (std::string)
handyid::FeatureGenerator checksum("42", "", 0, 0, checksumJson);
const std::string checksumCode = checksum.encode(1);

// 与 4 字符数据部分对齐的校验和（最小 5、最大 13 总长度）：槽位 1 -> "y4PRf" (std::string)
handyid::FeatureGenerator aligned("42", "", 5, 13, checksumJson);
const std::string alignedCode = aligned.encode(1);
if (aligned.decode(alignedCode) != 1) { // 解码 -> 1 (std::int64_t)
    throw std::runtime_error("checksum round-trip failed");
}

// Enhanced（校验和 + 不允许相邻相同字符，总长度 4..16）：
// 种子 "42"、槽位 1 -> "r4JF" (std::string)
handyid::FeatureGenerator enhanced("42", "", 0, 0, enhancedJson);
const std::string enhancedCode = enhanced.encode(1);
if (enhanced.decode(enhancedCode) != 1 || !enhanced.valid(enhancedCode)) {
    throw std::runtime_error("enhanced round-trip failed");
}

// 使用长种子的 Enhanced：槽位 1 -> "JD4H" (std::string)
handyid::FeatureGenerator highEntropy(longSeed, "", 0, 0, enhancedJson);
const std::string highEntropyCode = highEntropy.encode(1);

// 同一长种子下对齐校验和：槽位 1 -> "yttnr" (std::string)
handyid::FeatureGenerator highEntropyChecksum(longSeed, "", 5, 13, checksumJson);
const std::string highEntropyChecksumCode = highEntropyChecksum.encode(1);

// Cryptographic 模式（FF1/AES-256）：槽位 1 -> "PTPHtneHR3j3" (std::string)
const std::string structuredCrypto =
    handyid::structureSeed(master, "", 0, 0, cryptoJson);
const std::string cryptoCode = handyid::seedEncode(structuredCrypto, 1);

// Structured Seed + 可选 Ed25519 签名
const std::string structured =
    handyid::structureSeed(seedMaterial, "", 0, 0, enhancedJson);
const handyid::Ed25519KeyPair keys = handyid::ed25519Keygen();
const std::string signed_seed = handyid::seedSign(structured, keys.privateKey, "device-key");
if (handyid::seedVerifyJson(signed_seed, keys.publicKey).find("\"valid\"") == std::string::npos ||
    handyid::seedDecode(signed_seed, handyid::seedEncode(signed_seed, 42)) != 42) { // 42 (std::int64_t)
    throw std::runtime_error("structured seed or signature failed");
}
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md

`handyid.hpp` 以下可选功能默认关闭： `FeatureGenerator`、`capacityForOptions`、`capacityForOptions128`、`encodeWithFeatures`、`decodeWithFeatures`、`validCodeWithFeatures`、`validateChecksum`、`suggestCorrectionsJson`、Profile、Structured Seed（`structureSeed`、`generateSeed`、`migrateLegacySeed`、`inspectSeedJson`、`seedEncode`、`seedDecode`、`seedValidate`）以及可选 Ed25519（`ed25519Keygen`、`seedSign`、`seedVerifyJson`、`seedRemoveSignature`）。功能 JSON 如 `{"enhanced":true}`、`{"cryptographic":true}`。详见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。


## API 概览

- 常量：`kFormatVersion`（1）、`kMinLength`（4）、`kMaxLength`（12）、
  `kBaseAlphabet`（`"3457DFHJPRTaefhjnrty"`）、`kTotalSlots`（`4311578947360000`，
  `long long`，编译期推导）。
- `handyid::Error` —— 异常，提供 `status()`、`code()`（`invalid_seed`、
  `invalid_alphabet`、`invalid_length`、`exhausted`、`invalid_code` 等）、`what()`。
- `handyid::ValidationResult { std::string code; std::int64_t slot; }`。
- `handyid::Generator(seed, alphabet = {}, minLength = 0, maxLength = 0)`；在构造函数
  中校验配置；方法 `seed()`、`alphabet()`、`encode(slot)`、`decode(code)`、
  `validate(input, trim = false)`、`valid(input, trim = false)`。
- 自由辅助函数：`encode(seed, slot, alphabet = {}, minLength = 0, maxLength = 0)`、
  `decode(seed, code, alphabet = {}, minLength = 0, maxLength = 0)`、
  `validate(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`、
  `valid(...)`、`alphabet(seed, customAlphabet = {}, minLength = 0, maxLength = 0)`、
  `totalSlots(alphabet = {}, minLength = 0, maxLength = 0)`、`normalize(input)`、
  `validateSeed(seed)`、`validCode(code)`。

空字母表选择 `kBaseAlphabet`；`0` 长度范围选择默认值 4/12。缓冲区限制在内部处理；
字母表输出最多 94 个字符。

## 示例

```cpp
using namespace handyid;
const std::string hexAlphabet = "0123456789ABCDEF";

// 默认格式（种子 42）
Generator g("42");
// slot 1 -> "y4PR" (std::string), slot 42 -> "JaD3" (std::string), slot 160001 -> "y4hPR" (std::string)
// 最后一个槽位 4311578947360000 -> "TtaTfDy5eejP" (std::string)

// 自定义字母表
Generator hex("42", hexAlphabet);
hex.alphabet();              // "46213DCBA87590EF" (std::string)
hex.encode(1);               // "6E3C" (std::string)
hex.encode(42);              // "3137" (std::string)
hex.decode("3137");          // 42 (std::int64_t)
hex.encode(300239975153664); // "C52F865344E6" (std::string)（最后一个槽位）

// 二进制字母表
Generator binary("42", "01");
binary.encode(42);  // "11111" (std::string)
binary.encode(8176); // "010001100001" (std::string)（最后一个槽位）

// 自定义长度范围（默认字母表，2..4）
Generator shortGen("42", {}, 2, 4);
shortGen.encode(1);     // "4R" (std::string)
shortGen.encode(42);    // "54" (std::string)
shortGen.encode(400);   // "DP" (std::string)   （最后一个 2 字符槽位）
shortGen.encode(401);   // "43R" (std::string)  （第一个 3 字符槽位）
shortGen.encode(168400); // "fDjP" (std::string)（最后一个槽位）

// 自定义字母表 + 自定义长度
Generator hexShort("42", hexAlphabet, 2, 4);
hexShort.encode(42);   // "DC" (std::string)
hexShort.encode(257);  // "EBC" (std::string)
hexShort.encode(69888); // "86E6" (std::string)

// 容量和辅助函数
totalSlots();                                      // 4311578947360000 (std::int64_t)
totalSlots(hexAlphabet);                           // 300239975153664 (std::int64_t)
totalSlots("", 2, 4);                              // 168400 (std::int64_t)
totalSlots(hexAlphabet, 2, 4);                     // 69888 (std::int64_t)
totalSlots("01", 2, 4);                            // 28 (std::int64_t)
encode("42", 42);                                  // "JaD3" (std::string)
decode("42", "JaD3");                              // 42 (std::int64_t)
validate("42", "  4R ", true, {}, 2, 4);           // { code: "4R" (std::string), slot: 1 (std::int64_t) } (ValidationResult)

// 错误
try {
    Generator bad("42", "aab");                    // 抛出 Error
} catch (const Error& e) {
    e.code();                                      // "invalid_alphabet" (std::string)
}
try {
    Generator bad("42", "", 5, 3);                 // 抛出 Error
} catch (const Error& e) {
    e.code();                                      // "invalid_length" (std::string)
}
```

Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的格式合法编码在当前 Seed
下会解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。若必须拒绝来自其他组件/Seed 的
编码，请使用可选短生产者签名，并为每个 Seed/组件使用独立的生产者密钥（错误密钥或被篡改
的 tag 会以 `id_signature_verification_failed` 失败）；checksum 与 Seed 无关，多个 Seed
共用同一密钥时错误 Seed 的编码仍会验签成功并解码为另一个槽位。此 C++ 封装不提供生产者
签名 API——请使用 Go API（`Options.Signature`、`SignSlot`/`VerifySignedID`）或 CLI
（`-producer-key`）。4 位 tag 是轻量级在线检查；离线验证需要至少 128 bit tag 熵
（base 20 下为 30 位），或使用由可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed
来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 完整 API 示例（所有暴露的 C++ 符号）

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    using namespace handyid;
    const std::string hexAlphabet = "0123456789ABCDEF";

    // 常量（默认值）
    std::cout << kFormatVersion << " " << kMinLength << " " << kMaxLength << " "
              << kBaseAlphabet << " " << kTotalSlots << "\n";
    // 1 (int), 4 (int), 12 (int), "3457DFHJPRTaefhjnrty" (std::string_view), 4311578947360000 (long long)

    // Generator：seed()、alphabet()、encode/decode/validate/valid
    Generator g("42");
    std::cout << g.seed() << "\n";            // "42" (std::string)
    std::cout << g.alphabet() << "\n";        // "n7RehD3arPTFt54fyHjJ" (std::string)
    std::cout << g.encode(1) << "\n";         // "y4PR" (std::string)
    std::cout << g.encode(42) << "\n";        // "JaD3" (std::string)
    std::cout << g.decode("y4PR") << "\n";    // 1 (std::int64_t)
    ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // "y4PR" (std::string), 1 (std::int64_t)
    std::cout << g.valid("Hae3") << " " << g.valid("579d") << "\n"; // 1 (bool), 0 (bool)

    // 自定义字母表 + 自定义长度
    Generator custom("42", hexAlphabet, 2, 4);
    std::cout << custom.alphabet() << "\n";   // "46213DCBA87590EF" (std::string)
    std::cout << custom.encode(42) << "\n";   // "DC" (std::string)
    std::cout << custom.decode("DC") << "\n"; // 42 (std::int64_t)
    std::cout << custom.validate(" EBC ", true).slot << "\n"; // 257 (std::int64_t)

    // 自由的一次性辅助函数
    std::cout << encode("42", 42) << "\n";       // "JaD3" (std::string)
    std::cout << encode("42", 1, hexAlphabet, 2, 4) << "\n"; // "EC" (std::string)
    std::cout << decode("42", "JaD3") << "\n";   // 42 (std::int64_t)
    std::cout << decode("42", "EC", hexAlphabet, 2, 4) << "\n"; // 1 (std::int64_t)
    std::cout << validate("42", " 4R ", true, "", 2, 4).slot << "\n"; // 1 (std::int64_t)
    std::cout << valid("42", "Hae3") << "\n";    // 1 (bool)
    std::cout << alphabet("42") << "\n";         // "n7RehD3arPTFt54fyHjJ" (std::string)
    std::cout << alphabet("42", hexAlphabet) << "\n"; // "46213DCBA87590EF" (std::string)
    std::cout << normalize(" 57DF\n") << "\n";  // "57DF" (std::string)
    std::cout << validateSeed("42") << " " << validateSeed("   ") << "\n"; // 1 (bool), 0 (bool)
    std::cout << validCode("y4PR") << " " << validCode("579d") << "\n";    // 1 (bool), 0 (bool)

    // 容量
    std::cout << totalSlots() << "\n";                         // 4311578947360000 (std::int64_t)
    std::cout << totalSlots(hexAlphabet) << "\n";              // 300239975153664 (std::int64_t)
    std::cout << totalSlots("", 2, 4) << "\n";                 // 168400 (std::int64_t)
    std::cout << totalSlots(hexAlphabet, 2, 4) << "\n";        // 69888 (std::int64_t)

    // 错误：status()、code()、what()
    try {
        Generator bad("42", "aab");
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -6 (int), "invalid_alphabet" (std::string)
    }
    try {
        Generator bad("42", "", 5, 3);
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -7 (int), "invalid_length" (std::string)
    }
    return 0;
}
```

## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- C ABI 参考：https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md
- 格式规范：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
