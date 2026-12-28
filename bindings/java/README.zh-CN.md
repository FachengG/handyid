[English](README.md) | 简体中文

# handyID for Java

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错。**

`handyid` 为手写工作流生成确定性、可逆的标识符——物联网标签、农场记录、外卖小票、
服装标签、户外配送与巡检单、维护记录。编码默认从 4 个字符开始，避开易混淆字形，无需
数据库即可还原回槽位。

Java 绑定通过标准的 `java.lang.foreign` Foreign Function & Memory（FFM）API 调用
**Go 编译原生核心**。编码/解码/校验以编译后的 Go 机器码运行（快速、无冲突、确定性），
**无第三方库**，运行时无需 Go 工具链。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写的现场 ID 容易出错。** 物联网标签、农场记录、外卖小票、服装标签、配送单和
  维护记录需要人工抄写；易混淆字形（`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g`）
  以及大小写字母对（`K/k`）容易看错。
- **错误不易察觉。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或
  记录对不上时才发现。
- **离线与嵌入式 Java。** 手持和工业 Java 应用无法总是联网查询数据库来解析或校验 ID。
- **跨平台偏差。** 在 Java 和后端服务中分别实现 ID 逻辑，容易产生互不兼容的编码。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 仅使用标准库、基于 `java.lang.foreign`（JDK 22+）的绑定，底层调用 Go 编译原生核心
  ——无需 JNA/JNI，运行时无需 Go 工具链。
- 清晰的异常信息，包含用于手工录入提示的已配置字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 以 `trim = true` 调用 `validate`；捕获 `HandyIDException` 并向操作员
  展示其消息（其中包含允许的字母表）。
- **稳定的组件种子：** 设备、订单、地块和巡检使用各自独立的种子。Seed 映射是命名空间
  绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝跨 Seed
  编码，请通过 Go API 或 CLI 使用可选短生产者签名，并按 Seed/组件使用独立密钥（此 Java
  封装不提供生产者签名 API；参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、
  C#、C++、C、CLI 和 WASI 中工作，并由共享的黄金测试向量验证。

```java
// 创建：种子 "42"、槽位 1 -> "y4PR" (String)（打印到标签上）。
String code = HandyID.encode("42", 1);

// 之后手工录入：去除空白、校验，出错时显示允许的字符。
try {
    HandyID.ValidationResult checked = HandyID.validate("42", "  y4PR\n", true);
} catch (HandyID.HandyIDException error) {
    System.err.println(error.getMessage()); // 包含允许的字母表
}
```

## 要求

- **JDK 22+**（FFM 在 JDK 22 中正式定稿；无 JNA/JNI 依赖）
- 运行时加上 `--enable-native-access=ALL-UNNAMED` 可避免原生访问警告
- 来自匹配 `handyid-c-*` 发布 zip 包的平台 C 共享库（`libhandyid.so` /
  `libhandyid.dylib` / `handyid.dll`），可通过 `-Dhandyid.library=/path`、
  `HANDYID_LIBRARY` 或 `dist/c/<os>-<arch>/` 发现
- 每个版本支持 JDK 22+（标准 FFM API 所需）；更旧的 JDK 可以自行适配绑定，或使用
  CLI/C 版本

## 发布 zip 包布局

```text
handyid-java-<version>/
  handyid.jar
  README.md
  README.zh-CN.md
```

```bash
javac --release 22 -cp handyid.jar MyApp.java
java --enable-native-access=ALL-UNNAMED -cp .:handyid.jar \
  -Dhandyid.library=/path/to/libhandyid.so MyApp
```

## 快速开始

```java
import handyid.HandyID;

public class Main {
    public static void main(String[] args) {
        String code = HandyID.encode("42", 1);      // "y4PR" (String)
        long slot = HandyID.decode("42", code);     // 1 (long)
        String alphabet = HandyID.alphabet("42");   // "n7RehD3arPTFt54fyHjJ" (String)

        HandyID.ValidationResult checked =
            HandyID.validate("42", "  y4PR\n", true); // ("y4PR", 1) (HandyID.ValidationResult)
        System.out.println(code + " " + slot + " " + checked.code() + " " + checked.slot()); // "y4PR 1 y4PR 1" (String)

        System.out.println(HandyID.valid("42", "Hae3"));   // true (boolean)
        System.out.println(HandyID.normalize(" 57DF\n")); // "57DF" (String)
    }
}
```

## 特性

- **人工错误优先的默认值**——字母表 `3457DFHJPRTaefhjnrty`（20 个字符）排除易混淆字形
  和容易混淆的大小写字母对（`0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、
  `S/s`、`U/u`、`V/v`、`K/k`）；手工录入错误会包含所配置的字母表和长度范围。
- **确定、可逆、无冲突**——每个宽度段内都是数学双射；无运行时随机数、盐值或冲突重试。
- **可定制**——每个操作都可使用自定义可打印 ASCII 字母表和自定义长度范围（`1..32`，
  int64 安全）；容量始终根据配置计算。
- **跨语言黄金测试向量**——与 Go、Python、JS/TS、C#、C/C++、CLI 和 WASI 使用相同的
  冻结测试向量验证。

### 可选功能（默认关闭）

Enhanced 模式：`HandyID.encodeWithFeatures(seed, slot, null, 0, 0, HandyID.ENHANCED_SETTINGS)`。

Cryptographic 模式：`HandyID.structureSeed(master, null, 0, 0, HandyID.CRYPTOGRAPHIC_SETTINGS)`，再用 `HandyID.seedEncode(structuredSeed, slot)` / `seedDecode`；要求高熵 Structured Seed。示例：`String master = "000102030405060708090a0b0c0d0e0f";` 与 `String structured = HandyID.structureSeed(master, null, 0, 0, HandyID.CRYPTOGRAPHIC_SETTINGS);`，然后 `HandyID.seedEncode(structured, 1)` 返回 `"PTPHtneHR3j3"` (String)。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。

### 功能示例

```java
// 基础短 ID（所有可选功能关闭）：4 个字符。
String basic = HandyID.encode("42", 1);                                   // "y4PR" (String)

// 仅校验和：默认范围 4–12 意味着 3 个数据字符 + 1 个校验和字符。
String checksum = HandyID.encodeWithFeatures("42", 1, null, 0, 0,
        HandyID.CHECKSUM_SETTINGS);                                       // "43Ra" (String)

// 校验和与基础 4 字符数据部分对齐。
String aligned = HandyID.encodeWithFeatures("42", 1, null, 5, 13,
        HandyID.CHECKSUM_SETTINGS);                                       // "y4PRf" (String)

// Enhanced：校验和 + 禁止相邻相同字符。
String enhanced = HandyID.encodeWithFeatures("42", 1, null, 0, 0,
        HandyID.ENHANCED_SETTINGS);                                       // "r4JF" (String)

String seed = "use-a-high-entropy-seed";
String code = HandyID.encodeWithFeatures(seed, 1, null, 0, 0, HandyID.ENHANCED_SETTINGS); // "JD4H" (String)
long slot = HandyID.decodeWithFeatures(seed, code, null, 0, 0, HandyID.ENHANCED_SETTINGS); // 1 (long)
if (slot != 1 || !HandyID.validCodeWithFeatures(code, null, 0, 0, HandyID.ENHANCED_SETTINGS)) {
    throw new IllegalStateException("round-trip failed");
}
if (!HandyID.suggestCorrectionsJSON(code, null, 0, 0, HandyID.ENHANCED_SETTINGS, 0, false)
        .contains("\"VALID\"")) {
    throw new IllegalStateException("expected valid code");
}
String material = "0123456789abcdef";
String structured = HandyID.structureSeed(material, null, 0, 0,
        HandyID.ENHANCED_SETTINGS);
HandyID.Ed25519KeyPair keys = HandyID.keygen();
String signed = HandyID.seedSign(structured, keys.privateKey(), "device-key");
if (!HandyID.seedVerifyJSON(signed, keys.publicKey()).contains("\"valid\"")) {
    throw new IllegalStateException("signature verification failed");
}
if (HandyID.seedDecode(signed, HandyID.seedEncode(signed, 42)) != 42) {
    throw new IllegalStateException("structured seed recovery failed");
}
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md

`HandyID` 以下可选功能默认关闭： `capacityForOptions`、`capacityForOptions128`、`alphabetWithFeatures`、`encodeWithFeatures`、`decodeWithFeatures`、`validateCodeWithFeatures`、`validCodeWithFeatures`、`validateChecksum`、`suggestCorrectionsJSON`、Profile、Structured Seed（`structureSeed`、`generateSeed`、`migrateLegacySeed`、`inspectSeedJSON`、`seedEncode`、`seedDecode`、`seedValidate`）以及可选 Ed25519（`keygen`、`seedSign`、`seedVerifyJSON`、`seedRemoveSignature`）。功能配置 JSON 常量：`CHECKSUM_SETTINGS`、`ENHANCED_SETTINGS`、`CRYPTOGRAPHIC_SETTINGS`、`READABILITY_DEFAULT_SETTINGS`。详见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。


## API 概览

常量：`HandyID.FORMAT_VERSION`（1）、`MIN_LENGTH`（4）、`MAX_LENGTH`（12）、
`TOTAL_SLOTS`（`4311578947360000L`）、`BASE_ALPHABET`（`"3457DFHJPRTaefhjnrty"`）。

记录/类型：`ValidationResult(code, slot)`、`HandyIDException`，带 `errorCode()`
（`invalid_seed`、`invalid_alphabet`、`invalid_length`、`exhausted`、`invalid_code`、
`buffer_too_small`、`library_not_found`、`internal`）。

方法（全部为静态、无状态、线程安全）：

<table align="center">
  <thead>
    <tr>
      <th align="center">方法</th>
      <th align="center">用途</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>encode(seed, slot[, alphabet[, minLength, maxLength]])</code></td>
      <td align="center">槽位 → 编码</td>
    </tr>
    <tr>
      <td align="center"><code>decode(seed, code[, alphabet[, minLength, maxLength]])</code></td>
      <td align="center">编码 → 槽位（精确）</td>
    </tr>
    <tr>
      <td align="center"><code>validate(seed, input[, trim[, alphabet[, minLength, maxLength]]])</code></td>
      <td align="center">校验并反向查找</td>
    </tr>
    <tr>
      <td align="center"><code>valid(seed, input[, trim[, alphabet[, minLength, maxLength]]])</code></td>
      <td align="center">布尔校验</td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(seed[, customAlphabet[, minLength, maxLength]])</code></td>
      <td align="center">按种子洗牌的字母表</td>
    </tr>
    <tr>
      <td align="center"><code>totalSlots([alphabet[, minLength, maxLength]])</code></td>
      <td align="center">计算容量</td>
    </tr>
    <tr>
      <td align="center"><code>normalize(input)</code>、<code>validateSeed(seed)</code>、<code>validCode(code)</code></td>
      <td align="center">辅助函数</td>
    </tr>
  </tbody>
</table>

长度范围传 `0` 选择默认值 4/12；`null` 或空字母表选择默认值。非法编码消息包含所配置的
字母表和长度范围。

## 自定义字母表与长度示例

```java
import handyid.HandyID;

// 默认字母表（种子 42）
HandyID.alphabet("42");                    // "n7RehD3arPTFt54fyHjJ" (String)
HandyID.encode("42", 1);                   // "y4PR" (String)
HandyID.encode("42", 42);                  // "JaD3" (String)
HandyID.encode("42", 160000);              // "fDjP" (String)
HandyID.encode("42", 160001);              // "y4hPR" (String)
HandyID.encode("42", 4311578947360000L);   // "TtaTfDy5eejP" (String)

// 十六进制字母表
String hexAlphabet = "0123456789ABCDEF";
HandyID.alphabet("42", hexAlphabet);                    // "46213DCBA87590EF" (String)
HandyID.encode("42", 1, hexAlphabet);                   // "6E3C" (String)
HandyID.encode("42", 42, hexAlphabet);                  // "3137" (String)
HandyID.decode("42", "3137", hexAlphabet);              // 42 (long)
HandyID.encode("42", 300239975153664L, hexAlphabet);    // "C52F865344E6" (String)
HandyID.totalSlots(hexAlphabet);                        // 300239975153664 (long)

// 二进制字母表
String binaryAlphabet = "01";
HandyID.encode("42", 42, binaryAlphabet);            // "11111" (String)
HandyID.encode("42", 8176, binaryAlphabet);          // "010001100001" (String)
HandyID.totalSlots(binaryAlphabet);                  // 8176 (long)

// 默认字母表 + 长度范围
HandyID.encode("42", 1, null, 2, 4);       // "4R" (String)
HandyID.encode("42", 42, null, 2, 4);      // "54" (String)
HandyID.encode("42", 400, null, 2, 4);     // "DP" (String)
HandyID.encode("42", 401, null, 2, 4);     // "43R" (String)
HandyID.encode("42", 168400, null, 2, 4);  // "fDjP" (String)
HandyID.totalSlots(null, 2, 4);            // 168400 (long)
HandyID.validate("42", "  4R ", true, null, 2, 4); // ValidationResult[code=4R, slot=1] (HandyID.ValidationResult)

// 自定义字母表 + 自定义长度
HandyID.encode("42", 42, hexAlphabet, 2, 4); // "DC" (String)
HandyID.encode("42", 257, hexAlphabet, 2, 4); // "EBC" (String)
HandyID.encode("42", 69888, hexAlphabet, 2, 4); // "86E6" (String)
HandyID.totalSlots(hexAlphabet, 2, 4);       // 69888 (long)

// 错误
try {
    HandyID.encode("42", 1, "aab");        // throws HandyIDException; errorCode() == "invalid_alphabet" (String)
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // "invalid_alphabet" (String)
}
try {
    HandyID.encode("42", 1, null, 5, 3);   // throws HandyIDException; errorCode() == "invalid_length" (String)
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // "invalid_length" (String)
}
```

Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的格式合法编码在当前 Seed
下会解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并将种子 + 字母表 + 长度范围与存储的 ID 一起持久化。若必须拒绝来自其他组件/Seed 的
编码，请使用可选短生产者签名，并为每个 Seed/组件使用独立的生产者密钥（错误密钥或被篡改
的 tag 会以 `id_signature_verification_failed` 失败）；checksum 与 Seed 无关，多个 Seed
共用同一密钥时错误 Seed 的编码仍会验签成功并解码为另一个槽位。此 Java 封装不提供生产者
签名 API——请使用 Go API（`Options.Signature`、`SignSlot`/`VerifySignedID`）或 CLI
（`-producer-key`）。4 位 tag 是轻量级在线检查；离线验证需要至少 128 bit tag 熵
（base 20 下为 30 位），或使用由可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed
来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 完整 API 示例（所有暴露的 Java 符号）

```java
import handyid.HandyID;

public class Examples {
    public static void main(String[] args) {
        // 常量
        String hexAlphabet = "0123456789ABCDEF";
        System.out.println(HandyID.FORMAT_VERSION); // 1 (int)
        System.out.println(HandyID.MIN_LENGTH);     // 4 (int)
        System.out.println(HandyID.MAX_LENGTH);     // 12 (int)
        System.out.println(HandyID.TOTAL_SLOTS);    // 4311578947360000 (long)
        System.out.println(HandyID.BASE_ALPHABET);  // "3457DFHJPRTaefhjnrty" (String)

        // 辅助函数
        System.out.println(HandyID.normalize(" 57DF\n"));     // "57DF" (String)
        System.out.println(HandyID.validateSeed("42"));      // true (boolean)
        System.out.println(HandyID.validateSeed("   "));     // false (boolean)
        System.out.println(HandyID.validCode("y4PR"));       // true (boolean)
        System.out.println(HandyID.validCode("579d"));       // false (boolean)

        // 字母表重载
        System.out.println(HandyID.alphabet("42"));                       // "n7RehD3arPTFt54fyHjJ" (String)
        System.out.println(HandyID.alphabet("42", hexAlphabet));          // "46213DCBA87590EF" (String)
        System.out.println(HandyID.alphabet("42", null, 2, 4));           // "n7RehD3arPTFt54fyHjJ" (String)

        // 编码 / 解码重载
        System.out.println(HandyID.encode("42", 1));                      // "y4PR" (String)
        System.out.println(HandyID.encode("42", 42));                     // "JaD3" (String)
        System.out.println(HandyID.encode("42", 42, hexAlphabet));        // "3137" (String)
        System.out.println(HandyID.encode("42", 1, null, 2, 4));          // "4R" (String)
        System.out.println(HandyID.encode("42", 42, hexAlphabet, 2, 4));  // "DC" (String)
        System.out.println(HandyID.decode("42", "y4PR"));                 // 1 (long)
        System.out.println(HandyID.decode("42", "3137", hexAlphabet));    // 42 (long)
        System.out.println(HandyID.decode("42", "4R", null, 2, 4));       // 1 (long)
        System.out.println(HandyID.decode("42", "DC", hexAlphabet, 2, 4)); // 42 (long)

        // 校验 / valid 重载
        HandyID.ValidationResult result = HandyID.validate("42", "  y4PR\n", true);
        System.out.println(result.code() + " " + result.slot()); // "y4PR 1" (String)
        System.out.println(HandyID.validate("42", "y4PR").slot()); // 1 (long)
        System.out.println(HandyID.validate("42", " 4R ", true, null, 2, 4).slot()); // 1 (long)
        System.out.println(HandyID.valid("42", "Hae3"));                    // true (boolean)
        System.out.println(HandyID.valid("42", "Hae3", false));             // true (boolean)
        System.out.println(HandyID.valid("42", "DC", false, hexAlphabet, 2, 4)); // true (boolean)
        System.out.println(HandyID.valid("42", "579d"));                    // false (boolean)

        // totalSlots 重载
        System.out.println(HandyID.totalSlots());                            // 4311578947360000 (long)
        System.out.println(HandyID.totalSlots(hexAlphabet));                 // 300239975153664 (long)
        System.out.println(HandyID.totalSlots(null, 2, 4));                  // 168400 (long)
        System.out.println(HandyID.totalSlots(hexAlphabet, 2, 4));           // 69888 (long)

        // 通过 HandyIDException.errorCode() 查看每种错误码
        Runnable[] errors = {
            () -> HandyID.encode("   ", 1),                    // throws HandyIDException; errorCode() == "invalid_seed" (String)
            () -> HandyID.encode("42", 1, "aab"),              // throws HandyIDException; errorCode() == "invalid_alphabet" (String)
            () -> HandyID.encode("42", 1, null, 5, 3),         // throws HandyIDException; errorCode() == "invalid_length" (String)
            () -> HandyID.encode("42", 0, null, 2, 4),         // throws HandyIDException; errorCode() == "exhausted" (String)
            () -> HandyID.decode("42", "579d"),                // throws HandyIDException; errorCode() == "invalid_code" (String)
        };
        for (Runnable action : errors) {
            try {
                action.run();
            } catch (HandyID.HandyIDException error) {
                System.out.println(error.errorCode());
            }
        }
        // 原生共享库无法加载时，LibraryError 会以 errorCode() == "library_not_found" 暴露。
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
