[English](README.md) | 简体中文

# handyID for C

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错。**

`handyid` 是面向手写工作流的确定性、可逆标识符生成器（物联网标签、农场记录、外卖小票、
服装标签、户外配送与巡检单、维护记录）。编码默认从 4 个字符开始，避开易混淆字形，
无需数据库即可映射回槽位。

C 共享库内嵌 **Go 编译的原生核心**：默认 Feistel 置换（或 Cryptographic 模式的 FF1/AES-256 + Cycle Walking）、SHA-256 字母表洗牌、校验和逆运算都以编译后的机器码运行。使用方不需要 Go 工具链或运行时——只需要一个小的自包含共享库
和一个纯 C 头文件。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **现场标签容易看错。** 物联网设备标签、农场设备、外卖小票、服装标签以及配送或巡检单
  都需要人工书写、朗读和重新录入；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 和
  `K/k` 在光线不足、戴手套或潮湿天气下很容易混淆。
- **静默错误。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或巡检
  记录对不上时才发现错误。
- **现场没有数据库。** 嵌入式控制器、手持终端和离线设备需要在无网络访问的情况下完成
  解码/校验。
- **反馈不清晰。** 如果没有允许的字母表和长度范围，工作人员无法判断是看错了编码，
  还是编码本身无效。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码，能清晰打印在标签和小票上。
- 确定性、无冲突、可逆的编码/解码，无运行时依赖，库也不做动态内存分配。
- 一个小型共享库 + 头文件，内嵌 Go 编译的核心，可从纯 C 使用（也可供 C++/Rust 及其他
  FFI 调用方使用），返回状态码以及用于手工录入提示的已配置字母表。
- 自定义字母表和长度范围（`1..32`，int64 安全），并与存储的 ID 一起持久化。

### 实践建议

- **开局/贴标：** 使用组件的种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手持终端/手工录入：** 调用 `handyid_validate` 并启用 `trim`；遇到
  `HANDYID_ERR_INVALID_CODE` 时显示所配置的字母表和允许的长度范围，让操作员发现看错
  的字符。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子；另一个 seed 的编码仍按命名空间映射解码为另一个槽位，而不是在校验时失败（若需拒绝跨 seed 编码，可启用可选短生产者签名，并按组件使用独立的生产者签名密钥）。
- **离线使用：** 将 `libhandyid` 随固件/应用一起分发；所有调用都是无状态且线程安全的。
- **跨语言一致性：** 相同的种子和格式可在 Go、Python、JavaScript/TypeScript、Java、
  C#、C++、CLI 和 WASI 中工作，并由共享的黄金测试向量验证。

```c
/* 创建：种子 "42"、槽位 1 -> "y4PR" (char[])（打印到标签上）。 */
char code[32];
handyid_encode("42", 1, code, sizeof(code));

/* 之后手工录入：去除空白、校验，并把错误原因告诉操作员。 */
char normalized[32];
long long slot = 0;
if (handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized)) == HANDYID_OK) {
    printf("%s -> slot %lld\n", normalized, slot);
} else {
    char alphabet[64];
    handyid_base_alphabet(alphabet, sizeof(alphabet));
    fprintf(stderr, "Invalid code. Allowed characters: %s (length 4..12)\n", alphabet);
}
```

## 支持的平台与工具链

- C11 编译器（头文件兼容 C++17）
- 共享库 zip 包：Linux amd64/arm64、macOS arm64/x86_64、Windows amd64
- 头文件：`handyid.h`（正确使用 const 的函数原型、`extern "C"` 保护）
- 每个版本支持上面列出的平台/编译器；更旧的目标可从源码构建：
  https://github.com/FachengG/handyid

## 使用该库

发布 zip 包包含：

```text
handyid-c-<version>-<platform>/
  include/handyid.h
  lib/libhandyid.so        # 或 libhandyid.dylib / handyid.dll
  README.md
  README.zh-CN.md
```

链接时使用 `-L.../lib -lhandyid`（macOS：`-Wl,-rpath,.../lib`）。所有函数都是无状态、
线程安全的，并使用调用方提供的缓冲区；库从不返回需要释放的内存。

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char code[64];
    char normalized[64];
    long long slot = 0;

    if (handyid_encode("42", 1, code, sizeof(code)) == HANDYID_OK) {
        printf("slot 1 -> %s\n", code); /* slot 1 -> "y4PR" (char[]) */
    }
    if (handyid_decode("42", "y4PR", &slot) == HANDYID_OK) {
        printf("y4PR -> slot %lld\n", slot); /* "y4PR" -> slot 1 (long long) */
    }
    if (handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized)) == HANDYID_OK) {
        printf("validated %s -> slot %lld\n", normalized, slot); /* validated "y4PR" (char[]) -> slot 1 (long long) */
    }
    return 0;
}
```

## 特性

- **人工错误优先的默认值**——字母表 `3457DFHJPRTaefhjnrty`（20 个字符）排除
  `0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、`S/s`、`U/u`、`V/v`、`K/k`；
  区分大小写；手工录入错误时可以向用户展示允许的字母表。
- **确定且无冲突**——每个宽度段内都是双射；无运行时随机数、无盐值、无冲突重试；
  可精确还原为从 1 开始的槽位。
- **可定制**——通过 `*_with_options` 使用自定义可打印 ASCII 字母表和自定义长度范围
  （`1..32`，int64 安全）。
- **无状态且跨语言兼容**——已通过冻结的黄金测试向量
  （`testdata/format_v1_vectors.json`）验证，与 Go、Python、JS/TS、Java、C#、C++、CLI
  和 WASI 共享同一格式。

### 可选功能（默认关闭）

Enhanced 模式：`handyid_encode_with_features(seed, NULL, 0, 0, "{\"enhanced\":true}", slot, out, out_len)`。

### 功能示例

```c
const char* enhancedJson = "{\"enhanced\":true}";
const char* checksumJson = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
const char* highEntropySeed = "use-a-high-entropy-seed";
const char* seedMaterial = "0123456789abcdef";

char code[64];
long long slot = 0;

/* 基础格式（默认）：种子 "42"、槽位 1 -> "y4PR" (char[])。 */
if (handyid_encode("42", 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}

/* 校验和，默认范围 4..12 总长度：槽位 1 -> "43Ra" (char[])。 */
if (handyid_encode_with_features("42", NULL, 0, 0, checksumJson, 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}

/* 与 4 字符数据部分对齐的校验和（最小 5、最大 13 总长度）：槽位 1 -> "y4PRf" (char[])。 */
if (handyid_encode_with_features("42", NULL, 5, 13, checksumJson, 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}
if (handyid_decode_with_features("42", NULL, 5, 13, checksumJson, code, &slot) != HANDYID_OK || slot != 1) {
    return 1;
}

/* Enhanced（校验和 + 不允许相邻相同字符，总长度 4..16）：
   种子 "42"、槽位 1 -> "r4JF" (char[])。 */
if (handyid_encode_with_features("42", NULL, 0, 0, enhancedJson, 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}
if (handyid_decode_with_features("42", NULL, 0, 0, enhancedJson, code, &slot) != HANDYID_OK || slot != 1) {
    return 1;
}

/* 使用长种子的 Enhanced：槽位 1 -> "JD4H" (char[])。 */
if (handyid_encode_with_features(highEntropySeed, NULL, 0, 0, enhancedJson, 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}

/* 同一长种子下对齐校验和：槽位 1 -> "yttnr" (char[])。 */
if (handyid_encode_with_features(highEntropySeed, NULL, 5, 13, checksumJson, 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}

/* Structured Seed + 可选 Ed25519 签名。 */
char structured[1024], pub[128], priv[128], signed_seed[2048], verify_json[2048];
if (handyid_seed_structure(seedMaterial, NULL, 0, 0, enhancedJson,
                           structured, sizeof(structured)) != HANDYID_OK ||
    handyid_seed_keygen(pub, sizeof(pub), priv, sizeof(priv)) != HANDYID_OK ||
    handyid_seed_sign(structured, priv, "device-key", signed_seed, sizeof(signed_seed)) != HANDYID_OK ||
    handyid_seed_verify_json(signed_seed, pub, verify_json, sizeof(verify_json)) != HANDYID_OK) {
    return 1;
}
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md

C ABI 以下可选功能默认关闭： `handyid_capacity_for_options`、`handyid_capacity_for_options_128`（超过 int64 时用 high/low 两个 int64 拼装）、`handyid_shuffled_alphabet_with_features`、`handyid_encode_with_features`、`handyid_decode_with_features`、`handyid_validate_code_with_features`、`handyid_validate_checksum`、`handyid_suggest_corrections_json`、Profile 函数、Structured Seed 函数以及可选 Ed25519 函数（keygen/sign/verify_json/remove_signature）。

`handyid_capacity_for_options_128(alphabet, min_length, max_length, settings_json, &high_out, &low_out)` 的输入为 `alphabet`（`NULL`/`""` 表示默认字母表）、`min_length`/`max_length`（`0` 表示默认范围 4/12）和 `settings_json`（如 `{"enhanced":true}`）；它返回状态码，并通过 `high_out` 与 `low_out` 输出两个带符号的 `int64` 半段。两个半段共同表示容量 `High * 2^64 + uint64(Low)`：`High` 是带符号的高 64 位，`Low` 是带符号的 `int64`，按无符号二进制补码 64 位值重新解释。支持的容量范围为 `0..2^127-1`；容量超过 `2^127-1` 的配置会返回 `HANDYID_ERR_CAPACITY_OVERFLOW` (-36)。当容量可放入 `int64` 时，`high_out` 为 `0` 且 `low_out >= 0`；但仅凭 `high_out == 0` 不能判断容量可放入 `int64`——`high_out == 0` 且 `low_out` 为负时，表示的值仍然大于 `INT64_MAX`（例如 Enhanced 4..16）。具体数值：

| 配置 | `high_out` | `low_out` | 容量 |
|---|---:|---:|---:|
| Basic 4..12（空/NULL settings） | `0` | `4311578947360000` | `4311578947360000` |
| Checksum 4..12（`{"checksum":{"enabled":true,"version":1}}`） | `0` | `215578947368000` | `215578947368000` |
| Checksum 4..16（同上校验和 settings，范围 4/16） | `1` | `-2400856568471735232` | `34492631578947368000` |
| Enhanced 4..16（`{"enhanced":true}`） | `0` | `-2422221098580565537` | `16024522975128986079` |

完整说明见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。

功能配置通过 JSON 传入，如 `{"enhanced":true}`、`{"cryptographic":true}`（要求带 128-bit Master Seed 的 Structured Seed；使用 Master Seed `"000102030405060708090a0b0c0d0e0f"` 时槽位 1 编码为 `"PTPHtneHR3j3"`）或 `{"checksum":{"enabled":true,"version":1}}`；空/NULL 表示全部关闭，行为与原 V1 完全一致。详见 [handyid.h](handyid.h) 与 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。 使用高熵 Structured Seed 且域足够大时，Cryptographic 模式 ID 可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符。


## API 概览

<table align="center">
  <thead>
    <tr>
      <th align="center">函数</th>
      <th align="center">用途</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>int handyid_encode(seed, slot, out, out_len)</code></td>
      <td align="center">使用默认字母表/长度将槽位编码写入 <code>out</code>（需要 &gt;= 13 字节；建议 64）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_alphabet(seed, alphabet, slot, out, out_len)</code></td>
      <td align="center">同上，可选用自定义字母表（<code>NULL</code>/<code>&quot;&quot;</code> 表示默认）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_options(seed, alphabet, min_length, max_length, slot, out, out_len)</code></td>
      <td align="center">同上，可选用自定义字母表和长度范围（<code>0</code> 选择默认值 4/12；缓冲区需要 <code>max_length + 1</code>，最多 33）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode(seed, code, slot_out)</code></td>
      <td align="center">精确反向查找（不裁剪空白）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_alphabet(seed, alphabet, code, slot_out)</code></td>
      <td align="center">使用可选自定义字母表反向查找。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_options(seed, alphabet, min_length, max_length, code, slot_out)</code></td>
      <td align="center">使用可选自定义字母表和长度范围反向查找。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate(seed, input, trim, slot_out, normalized_out, normalized_len)</code></td>
      <td align="center">校验并反向查找；非零 <code>trim</code> 会先去除首尾空白。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_alphabet(...)</code> / <code>handyid_validate_with_options(...)</code></td>
      <td align="center">同上，可选用自定义字母表 / 长度范围。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_normalize(input, out, out_len)</code></td>
      <td align="center">仅去除首尾空白；保留大小写。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_valid_code(code)</code></td>
      <td align="center">按默认字母表进行格式级 1/0 检查。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_seed(seed)</code></td>
      <td align="center">种子为按原样使用的非空白普通种子或合法 Structured Seed 时为 1，否则为 0（畸形 structured 形状返回 0）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_alphabet(seed, out, out_len)</code> / <code>handyid_shuffled_alphabet(seed, alphabet, out, out_len)</code> / <code>handyid_shuffled_alphabet_with_options(...)</code></td>
      <td align="center">洗牌后的字母表；缓冲区 &gt;= <code>len(alphabet)+1</code>（最多 95 字节；建议 128）。</td>
    </tr>
    <tr>
      <td align="center"><code>long long handyid_total_slots(void)</code></td>
      <td align="center">默认容量 <code>4311578947360000</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_alphabet(alphabet, total_out)</code> / <code>handyid_total_slots_for_options(alphabet, min_length, max_length, total_out)</code></td>
      <td align="center">计算某配置的容量。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_format_version(void)</code>, <code>handyid_min_length()</code>, <code>handyid_max_length()</code></td>
      <td align="center">返回 <code>1</code>、<code>4</code>、<code>12</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_base_alphabet(out, out_len)</code></td>
      <td align="center">写入 <code>3457DFHJPRTaefhjnrty</code>。</td>
    </tr>
  </tbody>
</table>

`handyid_validate_seed` 委托给 Go `ValidateSeed`：按原样使用（不裁剪首尾空白、不转换大小写）的非空白普通种子或合法 Structured Seed 返回 `1`，空白输入或畸形 structured 形状返回 `0`。这是可用性/解析检查，不是安全检查，也不会验证 Ed25519 签名；如需来源验证，请使用可信公钥配合 `handyid_seed_verify_json`。

状态码：`HANDYID_OK` (0)、`HANDYID_ERR_INVALID_SEED` (-1)、
`HANDYID_ERR_EXHAUSTED` (-2)、`HANDYID_ERR_INVALID_CODE` (-3)、
`HANDYID_ERR_BUFFER_TOO_SMALL` (-4)、`HANDYID_ERR_INTERNAL` (-5)、
`HANDYID_ERR_INVALID_ALPHABET` (-6)、`HANDYID_ERR_INVALID_LENGTH` (-7)。

## 自定义字母表与长度示例

```c
const char* hexAlphabet = "0123456789ABCDEF";
char out[64];
long long slot = 0, total = 0;

/* 默认：种子 42，槽位 42 -> "JaD3" (char[])，洗牌后字母表 n7RehD3arPTFt54fyHjJ */
handyid_encode("42", 42, out, sizeof(out));

/* 十六进制字母表：槽位 42 -> "3137" (char[])；最后一个槽位 -> "C52F865344E6" (char[]) */
handyid_encode_with_alphabet("42", hexAlphabet, 42, out, sizeof(out));
handyid_total_slots_for_alphabet(hexAlphabet, &total); /* total = 300239975153664 (long long) */

/* 默认字母表，长度 2..4：槽位 1 -> "4R" (char[])，槽位 42 -> "54" (char[])，
   槽位 401 -> "43R" (char[])，最后一个槽位 -> "fDjP" (char[])；total = 168400 (long long) */
handyid_encode_with_options("42", NULL, 2, 4, 42, out, sizeof(out));
handyid_total_slots_for_options(NULL, 2, 4, &total);

/* 十六进制 + 长度 2..4：槽位 42 -> "DC" (char[])，最后一个槽位 -> "86E6" (char[])；total = 69888 (long long) */
handyid_encode_with_options("42", hexAlphabet, 2, 4, 42, out, sizeof(out));
handyid_total_slots_for_options(hexAlphabet, 2, 4, &total);

/* 二进制字母表：槽位 42 -> "11111" (char[])；长度 2..4 时槽位 1 -> "00" (char[])，最后一个 -> "0101" (char[]) */
handyid_encode_with_alphabet("42", "01", 42, out, sizeof(out));
handyid_encode_with_options("42", "01", 2, 4, 1, out, sizeof(out));

/* 错误：非法字母表 "aab" -> -6 (int)；最小 5 > 最大 3 -> -7 (int) */
```

Seed 映射是命名空间绑定，不是经过认证的绑定：另一个 Seed 的格式合法编码在当前 Seed
下会解码为另一个槽位，格式/checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并保持种子稳定。种子 + 字母表 + 长度范围共同构成部署格式；请将它们与存储的 ID 一起
持久化。若必须拒绝来自其他组件/Seed 的编码，请使用可选短生产者签名，并为每个 Seed/组件
使用独立的生产者密钥（错误密钥或被篡改的 tag 会以 `id_signature_verification_failed`
失败）；checksum 与 Seed 无关，多个 Seed 共用同一密钥时错误 Seed 的编码仍会验签成功并
解码为另一个槽位。此 C 封装不提供生产者签名 API——请使用 Go API（`Options.Signature`、
`SignSlot`/`VerifySignedID`）或 CLI（`-producer-key`）。4 位 tag 是轻量级在线检查；离线
验证需要至少 128 bit tag 熵（base 20 下为 30 位），或使用由可信公钥验证的 Ed25519 签名
Structured Seed 来验证 Seed 来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 完整 API 示例（所有导出的 C 函数）

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    const char* hexAlphabet = "0123456789ABCDEF";
    char buf[128];
    char code[64];
    char normalized[64];
    long long slot = 0;
    long long total = 0;

    /* 版本 / 格式常量 */
    printf("%d %d %d %lld\n",
           handyid_format_version(), /* 1 (int) */
           handyid_min_length(),     /* 4 (int) */
           handyid_max_length(),     /* 12 (int) */
           handyid_total_slots());   /* 4311578947360000 (long long) */

    /* 字母表 */
    handyid_base_alphabet(buf, sizeof(buf));          /* "3457DFHJPRTaefhjnrty" (char[]) */
    handyid_alphabet("42", buf, sizeof(buf));         /* "n7RehD3arPTFt54fyHjJ" (char[]) */
    handyid_shuffled_alphabet("42", hexAlphabet, buf, sizeof(buf));
    /* "46213DCBA87590EF" (char[]) */
    handyid_shuffled_alphabet_with_options("42", NULL, 2, 4, buf, sizeof(buf));
    /* "n7RehD3arPTFt54fyHjJ" (char[]) */

    /* 编码：默认、自定义字母表、自定义长度、组合 */
    handyid_encode("42", 1, code, sizeof(code));       /* "y4PR" (char[]) */
    handyid_encode("42", 42, code, sizeof(code));      /* "JaD3" (char[]) */
    handyid_encode_with_alphabet("42", hexAlphabet, 42, code, sizeof(code));
    /* "3137" (char[]) */
    handyid_encode_with_options("42", NULL, 2, 4, 401, code, sizeof(code));
    /* "43R" (char[]) */
    handyid_encode_with_options("42", hexAlphabet, 2, 4, 42, code, sizeof(code));
    /* "DC" (char[]) */
    handyid_encode_with_options("42", "01", 2, 4, 1, code, sizeof(code));
    /* "00" (char[]) */

    /* 解码 / 还原原始槽位 */
    handyid_decode("42", "y4PR", &slot);               /* slot = 1 (long long) */
    handyid_decode_with_alphabet("42", hexAlphabet, "3137", &slot);
    /* slot = 42 (long long) */
    handyid_decode_with_options("42", NULL, 2, 4, "43R", &slot);
    /* slot = 401 (long long) */
    handyid_decode_with_options("42", hexAlphabet, 2, 4, "DC", &slot);
    /* slot = 42 (long long) */

    /* 校验 + 裁剪 + 反向查找（默认、自定义字母表、自定义长度） */
    handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    /* normalized = "y4PR" (char[]), slot = 1 (long long) */
    handyid_validate_with_alphabet("42", hexAlphabet, " 3137 ", 1, &slot,
                                   normalized, sizeof(normalized));
    /* normalized = "3137" (char[]), slot = 42 (long long) */
    handyid_validate_with_options("42", NULL, 2, 4, "  4R ", 1, &slot,
                                  normalized, sizeof(normalized));
    /* normalized = "4R" (char[]), slot = 1 (long long) */
    handyid_validate_with_options("42", hexAlphabet, 2, 4, " EBC ", 1, &slot,
                                  normalized, sizeof(normalized));
    /* normalized = "EBC" (char[]), slot = 257 (long long) */

    /* 规范化、种子校验与格式校验 */
    handyid_normalize(" 57DF\n", buf, sizeof(buf));   /* "57DF" (char[]) */
    handyid_validate_seed("42");                       /* 1 (int, 合法) */
    handyid_validate_seed("   ");                      /* 0 (int, 非法) */
    handyid_valid_code("y4PR");                        /* 1 (int) */
    handyid_valid_code("579d");                        /* 0 (int) */

    /* 容量 */
    handyid_total_slots_for_alphabet(hexAlphabet, &total);
    /* total = 300239975153664 (long long) */
    handyid_total_slots_for_options(NULL, 2, 4, &total);
    /* total = 168400 (long long) */
    handyid_total_slots_for_options(hexAlphabet, 2, 4, &total);
    /* total = 69888 (long long) */

    /* 错误状态：-1 invalid_seed、-2 exhausted、-3 invalid_code、
       -4 buffer_too_small、-6 invalid_alphabet、-7 invalid_length */
    printf("%d %d %d %d %d\n",
           handyid_encode("", 1, code, sizeof(code)),              /* -1 (int) */
           handyid_encode("42", 0, code, sizeof(code)),            /* -2 (int) */
           handyid_validate("42", "579d", 0, &slot, NULL, 0),      /* -3 (int) */
           handyid_encode("42", 1, code, 2),                       /* -4 (int) */
           handyid_encode_with_options("42", hexAlphabet, 5, 3, 1,
                                       code, sizeof(code)));       /* -7 (int) */
    handyid_encode_with_alphabet("42", "aab", 1, code, sizeof(code)); /* -6 (int) */
    return 0;
}
```

## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- C++ 封装：https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md
- 格式规范：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
