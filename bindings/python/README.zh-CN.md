[English](README.md) | 简体中文

# handyID for Python

**简短、无歧义、便于人工识别的 ID，让人们阅读、书写、复制和重新录入时更少出错。**

`handyid` 为仍需手写 ID 的人们生成确定性、可逆的短标识符——物联网设备标签、农场记录、
外卖订单小票、服装标签、户外配送与巡检单，或维护记录。编码默认从 4 个字符开始，避开
易混淆字形，无需数据库即可映射回原始槽位。

这个 Python 包通过标准库 `ctypes` 绑定封装 **Go 编译的 `handyid` 原生核心**：

- **Go 编译的性能**——编码和解码在编译后的 Go 中运行（每次调用约微秒级）；没有纯
  Python 算术循环，也不存在 Python 重新实现带来的偏差。
- **无需 Go 工具链**——发布 wheel 内嵌平台原生库（Linux/macOS/Windows）；
  `pip install handyid` 即可使用。
- **零运行时依赖**——仅使用 Python 标准库（`ctypes`）。
- **跨语言格式兼容**——与 Go、JS/TS、Java、C#、C/C++、CLI 和 WASI 实现使用相同的
  冻结黄金测试向量验证。
- **可选 Cryptographic 模式**——启用 `cryptographic=True` 并提供高熵 Structured Seed 时，
  ID 使用密钥化 NIST SP 800-38G FF1（AES-256）+ Cycle Walking 置换；在域足够大且应用
  自行实现授权、过期/撤销与密钥轮换的前提下，可用作令牌类不透明标识符。

> **专为有人参与的工作流而设计：** 现场贴标的物联网设备、外卖和餐饮配送订单小票、
> 农田地块与设备、服装标签，以及户外配送、维护或巡检记录，往往依赖手写或转抄的 ID。
> `handyid` 致力于减少这些环节中的人工转录错误。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **手写的现场 ID 容易出错。** 物联网标签、农场记录、外卖小票、服装标签、配送单和
  维护记录需要人工抄写；`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k` 等
  大小写字母对容易混淆。
- **错误不易察觉。** 打错一个字符后的编码可能看起来仍然合法；往往要等到设备、订单或
  记录对不上时才发现不匹配。
- **离线数据工具。** 现场笔记本电脑、手持终端和本地脚本无法总是联网查询数据库来解析
  或校验 ID。
- **服务之间的偏差。** 在 Python 和后端 Go（或其他语言）服务中分别实现 ID 逻辑，
  容易产生跨组件无法校验的编码。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的编码。
- 无需数据库的确定性、无冲突、可逆的编码 ↔ 槽位映射。
- 通过仅依赖标准库的 `ctypes` 封装调用快速 Go 编译的编码/解码，运行时无需 Go 工具链，
  也没有第三方依赖。
- 清晰的 `InvalidCodeError` 消息，列出手工录入时允许的字母表和长度范围。
- 自定义字母表和长度范围（`1..32`，int64 安全），与存储的 ID 一起持久化。
- 最小权限加载器：不导入 `platform`、不调用 shell/子进程、不执行动态代码；操作系统和
  架构识别仅使用 `sys.platform`、`os.uname()` 与环境变量回退。这可减小漏洞面，并避免
  包安全扫描器报告 shell 访问能力。

### 实践建议

- **开局/贴标：** 使用组件种子对槽位编码，打印编码，并保存槽位 + 种子 + 字母表 +
  长度范围。
- **手工录入：** 调用 `validate(value, trim=True)`；捕获 `InvalidCodeError` 并展示其
  消息（包括允许的字母表），方便操作员纠正输入。
- **按组件隔离种子：** 设备、订单、地块和巡检使用各自独立的稳定种子。Seed 映射是
  命名空间绑定，不是经过认证的绑定：另一个 Seed 的编码会解码为另一个槽位。若需拒绝
  跨 Seed 编码，请通过 Go API 或 CLI 使用可选短生产者签名，并按 Seed/组件使用独立密钥
  （此 Python 封装不提供生产者签名 API；参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)）。
- **跨语言一致性：** 相同的种子和格式可在 Go、JS/TS、Java、C#、C/C++、CLI 和 WASI 中
  工作，并由共享的黄金测试向量验证。

```python
from handyid import HandyID, InvalidCodeError

h = HandyID("42")                      # 组件种子，保持稳定
code = h.encode(1)                     # "y4PR" (str) —— 打印到标签上

# 之后手工录入：去除空白、校验，出错时显示允许的字符。
try:
    result = h.validate("  y4PR\n", trim=True)  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
except InvalidCodeError as error:
    print(error)                       # 列出允许的字母表和长度范围
```

## 为什么快？（Go 编译的核心）

标识符运算**不是**用 Python 实现的。核心由 Go 编写并编译为原生共享库
（`libhandyid.so` / `libhandyid.dylib` / `handyid.dll`），随每个 wheel 一起分发。
Python 通过 `ctypes` 调用它：

- 默认 Feistel 轮运算（或 Cryptographic 模式的 FF1/AES-256 轮运算）、SHA-256 推导的字母表洗牌、校验和逆运算都以编译后的机器码运行，避免 Python 解释器循环和内存分配；
- Go 基准测试显示核心编码/解码每次操作仅需数十纳秒；`ctypes` 边界只增加很小的固定
  开销；
- 相同的 Go 实现和黄金测试向量与 Go、JS/TS、Java、C#、C/C++、CLI 和 WASI 版本共享，
  因此行为和性能保持一致。

使用 Python 包不需要安装 Go 工具链——只需要 wheel 中内嵌的预构建原生库。

## 支持的版本

- **Python 3.8+**（至当前 Python 3.x）
- 预构建 wheel 覆盖 Linux amd64/arm64、macOS arm64/x86_64、Windows amd64
- 本发布支持 Python 3.8+；更旧的 Python 版本请从源码构建或适配：
  https://github.com/FachengG/handyid

## 安装

```bash
pip install handyid
```

## 快速开始

```python
from handyid import HandyID, encode, decode, validate, valid, total_slots

code = encode("42", 1)                    # "y4PR" (str)
slot = decode("42", code)                 # 1 (int)

validator = HandyID("42")
normalized, slot = validator.validate("  y4PR\n", trim=True)
print(normalized, slot)                   # y4PR 1 (str, int)
print(validator.valid("Hae3"))            # True (bool)
print(validator.alphabet())               # "n7RehD3arPTFt54fyHjJ" (str)
print(total_slots())                      # 4311578947360000 (int)
```

## 特性

- **人工错误优先的设计**——默认 20 字符字母表 `3457DFHJPRTaefhjnrty` 排除易混淆字形
  和容易混淆的大小写字母对（`0/O/o`、`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、
  `S/s`、`U/u`、`V/v`、`K/k`）。
- **确定且可逆**——相同的种子和槽位始终映射为相同的编码，解码可精确还原槽位
  （默认使用确定性四轮 Feistel 置换，`cryptographic=True` 时切换为 FF1/AES-256 + Cycle Walking；无运行时随机数、盐值或冲突重试）。
- **每个宽度段内无冲突**——数学双射；随着各段填满，编码默认从 4 个字符增长到 12 个
  字符。
- **可定制默认值**——传入自己的字母表（`alphabet=`）和长度范围（`min_length=`、
  `max_length=`，1..32，int64 安全）。容量始终根据配置重新计算。
- **手工录入校验**——非法输入会抛出 `InvalidCodeError`，其消息包含允许的字母表和长度
  范围，帮助用户发现看错的字符。
- **无状态、线程安全的 API**——不可变的 `HandyID` 对象；C 桥接不持有每次调用的状态。

### 可选功能（默认关闭）

Enhanced 模式：`FeatureGenerator(seed, enhanced=True)` 或 `encode_with_features(seed, slot, enhanced=True)`。

Cryptographic 模式：`FeatureGenerator(structured_seed, cryptographic=True)` / `structure_seed(master_hex, cryptographic=True)`；要求高熵 Structured Seed，legacy seed 会抛出 `CryptographicSeedRequiredError`。槽位在整个合法 ID 排名域上置换，因此输出以配置的最大长度为主（默认 4–12 时约 95% 为 12 字符）。

### 功能示例

```python
from handyid import (
    FeatureGenerator, seed_encode, seed_decode, seed_keygen, seed_sign,
    seed_verify, structure_seed, suggest_corrections, generate_plain_seed,
)

# 随机 32 字符小写十六进制普通种子，用于 Basic 命名空间/置换随机化。
# 它不是密钥；Cryptographic 模式仍然要求高熵 Structured Seed。
plain_seed = generate_plain_seed()   # 32 个小写十六进制字符 (str)，不是密钥
plain_code = FeatureGenerator(plain_seed).encode(1)  # 该 Basic 命名空间下的编码 (str)

# 基础短 ID（所有可选功能关闭）：4 个字符。
basic = FeatureGenerator("42").encode(1)                     # "y4PR" (str)

# 仅校验和：默认范围 4–12 意味着 3 个数据字符 + 1 个校验和字符。
checksum = FeatureGenerator("42", checksum=True).encode(1)   # "43Ra" (str)

# 校验和与基础 4 字符数据部分对齐：4 个数据字符 + 1 个校验和。
aligned = FeatureGenerator("42", checksum=True, min_length=5, max_length=13).encode(1)  # "y4PRf" (str)

# Enhanced：校验和 + 禁止相邻相同字符。
enhanced = FeatureGenerator("42", enhanced=True).encode(1)   # "r4JF" (str)

# 可选功能默认关闭，除非显式启用。
seed = "use-a-high-entropy-seed"
g = FeatureGenerator(seed, enhanced=True)
code = g.encode(1)                    # "JD4H" (str) — 校验和 + 禁止相邻相同字符
assert g.decode(code) == 1
assert g.valid(code)
assert suggest_corrections(code, enhanced=True)["status"] == "VALID"

# Cryptographic 模式（要求高熵 Structured Seed）。
master = "000102030405060708090a0b0c0d0e0f"
crypto_seed = structure_seed(master, cryptographic=True)
crypto = FeatureGenerator(crypto_seed, cryptographic=True)
crypto_code = crypto.encode(1)        # "PTPHtneHR3j3" (str)
assert crypto.decode(crypto_code) == 1

seed_material = "0123456789abcdef"
seed = structure_seed(seed_material, enhanced=True)
keys = seed_keygen()
signed = seed_sign(seed, keys["private_key"], "device-key")
assert seed_decode(signed, seed_encode(signed, 42)) == 42
assert seed_verify(signed, keys["public_key"])["state"] == "valid"
```

完整 API 文档（GitHub）：https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md

以下可选功能默认关闭：

- `FeatureGenerator(seed, alphabet=None, min_length=None, max_length=None, *, enhanced=False, checksum=False, checksum_version=None, readability=False, max_consecutive_same=None, max_occurrences=None, forbidden_patterns=None, check_checksum_boundary=False, cryptographic=False)` 及 `.encode()/.decode()/.validate()/.valid()/.alphabet()/.total_slots()`
- `capacity_for_options(...)`（返回 Python int；Enhanced 超过 int64 的容量按两个 int64 拼装还原）
- `encode_with_features`、`decode_with_features`、`validate_code`、`valid_code`、`validate_checksum`
- `suggest_corrections(...)`：显式返回候选字典（`checksum_validated`、`status`、`candidates`，不自动改输入）
- Profile：`profile_active_key_id`、`profile_encode`、`profile_decode(path, key_id, format_version, code)`
- Structured Seed：`structure_seed(random_material, ..., enhanced=True, cryptographic=True)`、`generate_seed`、`migrate_legacy_seed`、`inspect_seed`、`seed_encode`、`seed_decode`、`seed_validate`
- 可选 Ed25519：`seed_keygen`、`seed_sign`、`seed_verify`、`seed_remove_signature`、`ed25519_key_fingerprint`，明确区分 `unsigned` / `signed_not_verified` / `valid` / `invalid`
- 类型化错误包括 `ChecksumMismatchError`、`ReadabilityViolationError`、`InvalidStructuredSeedError`、`StructuredSeedHashMismatchError`、`SignatureVerificationFailedError`、`TrustedPublicKeyRequiredError`、`CryptographicSeedRequiredError`、`CryptographicDomainError`、`UnsupportedCryptographicSuiteError`。

独立的普通种子辅助函数：`generate_plain_seed()` 从 16 字节操作系统随机数返回 32 个小写十六进制字符；它用于 Basic 命名空间/置换随机化，不是密钥，也无法启用 Cryptographic 模式（该模式要求高熵 Structured Seed）。生成值是合法的 plain seed，按原样使用：plain seed 不会裁剪首尾空白或转换大小写，且必须包含非空白字符。Python（与 JS 绑定一样）不提供像 Go `ValidatePlainSeed`/`NewPlainChecked` 那样单独的 plain-only 严格校验器；`validate_seed` 检查可用性（非空白普通种子或合法 Structured Seed，畸形 structured 形状为 false），`HandyID`/`FeatureGenerator` 在构造时拒绝不可用的种子。

完整配置与操作说明见 [可选功能文档](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.zh-CN.md)。


## API 概览

<table align="center">
  <thead>
    <tr>
      <th align="center">成员</th>
      <th align="center">行为</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>HandyID(seed, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">绑定种子的生成器/校验器。空或 <code>None</code> 字母表选择默认值；<code>None</code>/0 长度选择默认值 4..12。可能抛出 <code>InvalidSeedError</code>、<code>InvalidAlphabetError</code> 或 <code>InvalidLengthError</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>.encode(slot) -&gt; str</code></td>
      <td align="center">从 1 开始的槽位 → 稳定编码。超出范围时抛出 <code>ExhaustedError</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>.decode(code) -&gt; int</code></td>
      <td align="center">精确地将编码还原为从 1 开始的槽位（不裁剪空白）。抛出 <code>InvalidCodeError</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>.validate(value, *, trim=False) -&gt; ValidationResult</code></td>
      <td align="center">校验并反向查找；<code>trim=True</code> 时先去除首尾空白（保留大小写）。返回 <code>ValidationResult(code, slot)</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>.valid(value, *, trim=False) -&gt; bool</code></td>
      <td align="center"><code>validate</code> 的布尔形式。</td>
    </tr>
    <tr>
      <td align="center"><code>.alphabet() -&gt; str</code></td>
      <td align="center">当前配置下按种子洗牌的字母表。</td>
    </tr>
    <tr>
      <td align="center"><code>.configured_alphabet</code>, <code>.min_length</code>, <code>.max_length</code></td>
      <td align="center">生效的配置元数据。</td>
    </tr>
    <tr>
      <td align="center"><code>encode(seed, slot, *, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">一次性编码。</td>
    </tr>
    <tr>
      <td align="center"><code>decode(seed, code, *, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">一次性反向查找。</td>
    </tr>
    <tr>
      <td align="center"><code>validate(seed, value, *, trim=False, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">一次性校验/反向查找。</td>
    </tr>
    <tr>
      <td align="center"><code>valid(seed, value, *, trim=False, ...)</code></td>
      <td align="center">一次性布尔校验。</td>
    </tr>
    <tr>
      <td align="center"><code>total_slots(alphabet=None, min_length=None, max_length=None) -&gt; int</code></td>
      <td align="center">无需构造对象即可计算某配置的槽位容量。</td>
    </tr>
    <tr>
      <td align="center"><code>normalize(value) -&gt; str</code></td>
      <td align="center">仅去除首尾 Unicode 空白；保留大小写。</td>
    </tr>
    <tr>
      <td align="center"><code>validate_seed(seed) -&gt; bool</code></td>
      <td align="center">种子可用性检查：非空白的普通种子（按原样使用）或合法 Structured Seed 返回 <code>True</code>；空白输入或畸形 structured 形状返回 <code>False</code>。不裁剪、不转换大小写，也不验证 Ed25519 签名。</td>
    </tr>
    <tr>
      <td align="center"><code>generate_plain_seed() -&gt; str</code></td>
      <td align="center">从 16 字节操作系统随机数生成 32 字符小写十六进制普通（Basic）种子；不是密钥（Cryptographic 模式仍要求 Structured Seed）。</td>
    </tr>
  </tbody>
</table>

导出的常量：`FORMAT_VERSION`、`MIN_LENGTH`、`MAX_LENGTH`、`TOTAL_SLOTS`、
`BASE_ALPHABET`。

错误（全部是带 `.code` 的 `HandyIDError` 子类）：`LibraryError`、
`InvalidSeedError`、`InvalidAlphabetError`、`InvalidLengthError`、`ExhaustedError`、
`InvalidCodeError`，以及可选功能异常（含 `CryptographicSeedRequiredError`、
`CryptographicDomainError`、`UnsupportedCryptographicSuiteError`、
`ChecksumMismatchError`、`ReadabilityViolationError`、`InvalidStructuredSeedError`、
`StructuredSeedHashMismatchError`、`SignatureVerificationFailedError` 等）。

## 默认格式与常量

```python
from handyid import (
    BASE_ALPHABET,
    FORMAT_VERSION,
    MIN_LENGTH,
    MAX_LENGTH,
    TOTAL_SLOTS,
    HandyID,
    total_slots,
)

print(BASE_ALPHABET)   # "3457DFHJPRTaefhjnrty" (str)
print(FORMAT_VERSION)  # 1 (int)
print(MIN_LENGTH)      # 4 (int)
print(MAX_LENGTH)      # 12 (int)
print(TOTAL_SLOTS)     # 4311578947360000 (int)
print(total_slots())   # 4311578947360000 (int)

g = HandyID("42")
print(g.alphabet())          # "n7RehD3arPTFt54fyHjJ" (str) —— 按种子洗牌的默认字母表
print(g.encode(1))           # "y4PR" (str)
print(g.encode(42))          # "JaD3" (str)
print(g.encode(160000))      # "fDjP" (str)      （最后一个 4 字符槽位）
print(g.encode(160001))      # "y4hPR" (str)     （第一个 5 字符槽位）
print(g.encode(TOTAL_SLOTS)) # "TtaTfDy5eejP" (str)（最后一个 12 字符槽位）
```

## 自定义字母表与长度范围

默认字母表和 4..12 长度范围都是默认值，而不是硬性限制。容量始终根据所配置的字母表和
长度范围计算。

### 自定义字母表

```python
from handyid import HandyID, total_slots

# 十六进制字母表
hex_alphabet = "0123456789ABCDEF"
hex_id = HandyID("42", alphabet=hex_alphabet)
print(hex_id.alphabet())       # "46213DCBA87590EF" (str)
print(hex_id.encode(1))        # "6E3C" (str)
print(hex_id.encode(42))       # "3137" (str)
print(hex_id.decode("3137"))   # 42 (int)
print(hex_id.encode(300239975153664))  # "C52F865344E6" (str)（最后一个 12 字符槽位）
print(total_slots(hex_alphabet)) # 300239975153664 (int)

# 二进制字母表
binary_alphabet = "01"
binary = HandyID("42", alphabet=binary_alphabet)
print(binary.alphabet())        # "01" (str)
print(binary.encode(42))        # "11111" (str)
print(binary.encode(8176))      # "010001100001" (str)（最后一个 12 字符槽位）
print(binary.decode("11111"))   # 42 (int)
print(total_slots(binary_alphabet))        # 8176 (int)

# 不含易混淆字形的大写字母表（24 个字符）
upper_alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ"
upper = HandyID("42", alphabet=upper_alphabet)
print(upper.alphabet())         # "TPDLJERYSCZVUNKFQWMBAGXH" (str)
print(upper.encode(42))         # "NVQZ" (str)
print(upper.decode("NVQZ"))     # 42 (int)
print(total_slots(upper_alphabet))  # 38108188628914176 (int)

# 数字字母表（容量按 10 进制计算）
digits_alphabet = "0123456789"
digits = HandyID("42", alphabet=digits_alphabet)
print(digits.encode(42))        # "2830" (str)
print(total_slots(digits_alphabet)) # 1111111110000 (int)
```

### 自定义长度范围

`min_length` 和 `max_length` 默认为 4 和 12。零或 `None` 选择默认值；自定义范围必须满足
`1 <= min_length <= max_length <= 32`，并且容量和轮运算不能超出 int64。

```python
from handyid import (
    ExhaustedError,
    HandyID,
    InvalidAlphabetError,
    InvalidCodeError,
    InvalidLengthError,
    total_slots,
)

short = HandyID("42", min_length=2, max_length=4)
print(short.min_length, short.max_length)  # 2 4 (int, int)
print(short.encode(1))      # "4R" (str)
print(short.encode(42))     # "54" (str)
print(short.encode(400))    # "DP" (str)   （最后一个 2 字符槽位）
print(short.encode(401))    # "43R" (str)  （第一个 3 字符槽位）
print(short.encode(168400)) # "fDjP" (str) （最后一个 4 字符槽位）
print(total_slots(min_length=2, max_length=4))  # 168400 (int)
print(short.validate("  4R ", trim=True))        # ValidationResult(code='4R', slot=1) (ValidationResult)
try:
    short.encode(168401)
except ExhaustedError:
    print("exhausted")      # "exhausted" (str)

# 默认范围会拒绝过短的编码，并说明允许的范围
try:
    HandyID("42").decode("4R")
except InvalidCodeError as error:
    print("4..12" in str(error))  # True (bool)

# 组合自定义字母表和自定义长度范围
hex_alphabet = "0123456789ABCDEF"
hex_short = HandyID("42", alphabet=hex_alphabet, min_length=2, max_length=4)
print(hex_short.encode(1))     # "EC" (str)
print(hex_short.encode(42))    # "DC" (str)
print(hex_short.encode(256))   # "66" (str)   （最后一个 2 字符槽位）
print(hex_short.encode(257))   # "EBC" (str)  （第一个 3 字符槽位）
print(hex_short.encode(69888)) # "86E6" (str) （最后一个 4 字符槽位）
print(total_slots(hex_alphabet, min_length=2, max_length=4))  # 69888 (int)

# 二进制字母表 + 较短范围
binary_alphabet = "01"
binary_short = HandyID("42", alphabet=binary_alphabet, min_length=2, max_length=4)
print(binary_short.encode(1))   # "00" (str)
print(binary_short.encode(4))   # "11" (str)
print(binary_short.encode(28))  # "0101" (str)（最后一个槽位）
print(total_slots(binary_alphabet, 2, 4))  # 28 (int)

# 很短的单字符最小长度 + 有界最大长度
hex_wide = HandyID("42", alphabet=hex_alphabet, min_length=1, max_length=6)
print(hex_wide.encode(1))       # "D" (str)
print(hex_wide.encode(42))      # "DB" (str)
print(hex_wide.encode(17895696)) # "F864E6" (str)（最后一个 6 字符槽位）
print(total_slots(hex_alphabet, 1, 6))  # 17895696 (int)

# 非法配置示例
try:
    HandyID("42", min_length=5, max_length=3)
except InvalidLengthError:
    print("invalid bounds")     # "invalid bounds" (str)
try:
    HandyID("42", min_length=4, max_length=15)  # 轮运算溢出
except InvalidLengthError:
    print("too long")           # "too long" (str)
try:
    HandyID("42", alphabet="aab")  # 重复字符
except InvalidAlphabetError:
    print("invalid alphabet")   # "invalid alphabet" (str)
```

种子、字母表和长度范围属于部署格式的一部分；请与存储的标识符一起持久化。Seed 映射是
命名空间绑定，不是经过认证的绑定：另一个 Seed 的合法编码在当前 Seed 下会解码为另一个
槽位而不会抛出异常，格式或 checksum 校验不能证明 Seed 来源。请按组件上下文路由编码，
并保持种子稳定。若必须拒绝来自其他组件/Seed 的编码，请使用可选短生产者签名，并为每个
Seed/组件使用独立的生产者密钥（错误密钥或被篡改的 tag 会以
`id_signature_verification_failed` 失败）；checksum 与 Seed 无关，多个 Seed 共用同一密钥
时错误 Seed 的编码仍会验签成功并解码为另一个槽位。此 Python 封装不提供生产者签名 API
——请使用 Go API（`Options.Signature`、`SignSlot`/`VerifySignedID`）或 CLI
（`-producer-key`）。4 位 tag 是轻量级在线检查；离线验证需要至少 128 bit tag 熵
（base 20 下为 30 位），或使用由可信公钥验证的 Ed25519 签名 Structured Seed 来验证 Seed
来源。参见[根 README](https://github.com/FachengG/handyid/blob/main/README.zh-CN.md#错误-seed-的编码与如何拒绝)。

## 解码与还原原始槽位

`decode` 无需数据库即可将任何合法编码还原为从 1 开始的槽位。接受用户输入文本时，使用
`validate`（`trim=True`）去除首尾空白，并让错误信息说明允许的字母表和长度范围。

```python
from handyid import HandyID, decode, validate

code = HandyID("42").encode(42)       # "JaD3" (str)
print(decode("42", code))             # 42 (int)（还原出原始槽位）

h = HandyID("42")
print(h.decode("y4PR"))               # 1 (int)
normalized, slot = h.validate("  y4PR\n", trim=True)
print(normalized, slot)               # y4PR 1 (str, int)

# 使用自定义字母表 / 长度还原
hex_alphabet = "0123456789ABCDEF"
hex_id = HandyID("42", alphabet=hex_alphabet, min_length=2, max_length=4)
print(hex_id.decode("DC"))            # 42 (int)
print(hex_id.validate("  EBC ", trim=True)) # ValidationResult(code='EBC', slot=257) (ValidationResult)
```

## 完整 API 示例

下面展示了每个公共常量、函数、类、方法和错误类。

```python
from handyid import (
    BASE_ALPHABET,        # "3457DFHJPRTaefhjnrty" (str)
    FORMAT_VERSION,       # 1 (int)
    MIN_LENGTH,           # 4 (int)
    MAX_LENGTH,           # 12 (int)
    TOTAL_SLOTS,          # 4311578947360000 (int)
    HandyID,
    ValidationResult,
    LibraryError,
    InvalidSeedError,
    InvalidAlphabetError,
    InvalidLengthError,
    ExhaustedError,
    InvalidCodeError,
    encode,
    decode,
    validate,
    valid,
    normalize,
    validate_seed,
    generate_plain_seed,
    total_slots,
)

hex_alphabet = "0123456789ABCDEF"

print(FORMAT_VERSION, MIN_LENGTH, MAX_LENGTH)   # 1 4 12 (int, int, int)
print(BASE_ALPHABET, TOTAL_SLOTS)               # 3457DFHJPRTaefhjnrty 4311578947360000 (str, int)
print(total_slots())                            # 4311578947360000 (int)
print(total_slots(hex_alphabet))                # 300239975153664 (int)
print(total_slots(min_length=2, max_length=4))  # 168400 (int)
print(total_slots(hex_alphabet, 2, 4))          # 69888 (int)

print(validate_seed("42"), validate_seed("   ")) # True False (bool, bool)
print(normalize(" 57DF\n"))                     # "57DF" (str)
plain_seed = generate_plain_seed()              # 32 个小写十六进制字符 (str)，不是密钥
print(len(plain_seed), plain_seed == plain_seed.lower()) # 32 True (int, bool)

h = HandyID("42")
print(h.seed)                 # "42" (str)
print(h.configured_alphabet)  # "3457DFHJPRTaefhjnrty" (str)
print(h.min_length, h.max_length)  # 4 12 (int, int)
print(h.alphabet())           # "n7RehD3arPTFt54fyHjJ" (str)
print(h.encode(1))            # "y4PR" (str)
print(h.decode("y4PR"))       # 1 (int)
print(h.validate(" y4PR ", trim=True))  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
print(h.valid("Hae3"))        # True (bool)
print(h.valid("no", trim=False)) # False (bool)

# 一次性函数
print(encode("42", 42))                     # "JaD3" (str)
print(decode("42", "JaD3"))                 # 42 (int)
print(validate("42", " y4PR ", trim=True))  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
print(valid("42", "Hae3"))                  # True (bool)
print(encode("42", 1, alphabet=hex_alphabet, min_length=2, max_length=4))  # "EC" (str)
print(decode("42", "EC", alphabet=hex_alphabet, min_length=2, max_length=4)) # 1 (int)
print(validate("42", " 4R ", trim=True, min_length=2, max_length=4)) # ValidationResult(code='4R', slot=1) (ValidationResult)
print(valid("42", "4R", min_length=2, max_length=4)) # True (bool)

# 每种错误类（都是带 .code 的 HandyIDError 子类）
for call, error_type in [
    (lambda: HandyID("   "), InvalidSeedError),
    (lambda: HandyID("42", alphabet="aab"), InvalidAlphabetError),
    (lambda: HandyID("42", min_length=5, max_length=3), InvalidLengthError),
    (lambda: HandyID("42").encode(0), ExhaustedError),
    (lambda: HandyID("42").decode("579d"), InvalidCodeError),
]:
    try:
        call()
    except error_type as exc:
        print(type(exc).__name__, exc.code)
# 无法加载原生共享库时会抛出 LibraryError。
```

## 链接

- 仓库与完整文档：https://github.com/FachengG/handyid
- 格式设计与保证：https://github.com/FachengG/handyid/blob/main/DESIGN.md
- 跨语言绑定指南：https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md
- 问题反馈：https://github.com/FachengG/handyid/issues
- 其他语言指南：[总览](https://github.com/FachengG/handyid/blob/main/bindings/README.zh-CN.md)、[C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.zh-CN.md)、[C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.zh-CN.md)、[Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.zh-CN.md)、[JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.zh-CN.md)、[Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.zh-CN.md)、[C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.zh-CN.md)、[CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.zh-CN.md)、[WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.zh-CN.md)

## 许可证

MIT 许可证。版权所有 (c) 2026 Facheng Guo。
