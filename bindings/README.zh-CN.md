[English](README.md) | 简体中文

# handyID 跨语言绑定与产物

`handyid` 是一套便于人工识别的确定性标识符系统——为人类而非仅为机器设计的标识符。
权威实现是仓库根目录下零依赖的 Go 包。本目录中的所有绑定都消费由同一份 Go 源码生成
的产物，因此每种语言共享同一套冻结的格式 v1 行为，并都经过
[`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json) 验证。
额外的 Enhanced/功能一致性数据发布在
[`testdata/format_v1_feature_vectors.json`](../testdata/format_v1_feature_vectors.json)
（供 Go 功能向量测试使用；JS 轻量校验器以同一份冻结的 checksum/Enhanced 校验规则在
无需 WASM 的情况下实现对应校验）。

各语言指南：[C](c/README.zh-CN.md)、[C++](cpp/README.zh-CN.md)、
[Python](python/README.zh-CN.md)、[JavaScript/TypeScript](js/README.zh-CN.md)、
[Java](java/README.zh-CN.md)、[C#](csharp/README.zh-CN.md)、
[CLI](cli/README.zh-CN.md)、[WASI](wasi/README.zh-CN.md)。英文版：
[English overview](README.md)。Go API 指南：[GO-API.md](../docs/GO-API.md)；
功能配置、Structured Seed 格式、签名、容量与安全说明：
[FEATURES.zh-CN.md](../docs/FEATURES.zh-CN.md)。

**设计理念。** 物联网设备开局配置、农场记录、外卖柜台，以及户外配送、巡检和维修工作，
往往仍然依赖人工手写标识符。`handyid` 的存在就是为了降低这些环节中人工转录错误的
概率：编码简短、使用不含易混淆字形且区分大小写的字母表、将顺序槽位打散分布（在默认
功能集下这主要是视觉辅助，并非安全保证；需要密钥化不可预测性时请开启 Cryptographic
模式），并且无需数据库即可确定性地映射回槽位。非法编码错误会列出允许的字母表，作为
手工录入时的核对手段，让看错的字形或错误的大小写更容易被发现。

所有示例均使用文档中的种子 `"42"`；`lastSlot = 4311578947360000` 是默认 Basic 4–12
格式的最后一个槽位：

<table align="center">
  <thead>
    <tr>
      <th align="center">操作</th>
      <th align="center">结果</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 1)</code></td>
      <td align="center"><code>y4PR</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 2)</code></td>
      <td align="center"><code>Hae3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 3)</code></td>
      <td align="center"><code>hr4t</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42)</code></td>
      <td align="center"><code>JaD3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, lastSlot)</code></td>
      <td align="center"><code>TtaTfDy5eejP</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;)</code></td>
      <td align="center"><code>n7RehD3arPTFt54fyHjJ</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;y4PR&quot;)</code></td>
      <td align="center"><code>1</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>3137</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>46213DCBA87590EF</code></td>
    </tr>
    <tr>
      <td align="center"><code>normalize(&quot; 57DF\n&quot;)</code></td>
      <td align="center"><code>57DF</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;579d&quot;)</code></td>
      <td align="center"><code>invalid_code</code> 错误，并列出允许的字符 <code>3457DFHJPRTaefhjnrty</code></td>
    </tr>
  </tbody>
</table>

格式 v1 默认值（除算法外均可配置）：`BaseAlphabet = "3457DFHJPRTaefhjnrty"`（20 个
字符：数字 `3`、`4`、`5`、`7` 加上视觉上区分度高的混合大小写字母）、
`MinLength = 4`、`MaxLength = 12`（默认值；可以在所有绑定中修改字母表，并通过 Go 的
`Options` 或 CLI 的 `-min-length`/`-max-length` 修改长度范围）、`FormatVersion = 1`、
`TotalSlots = 4311578947360000`（`sum(20^4..20^12)`，同时也导出为编译期常量
`BasicTotalSlots`）。默认的 `TotalSlots` 在包初始化时由 `BaseAlphabet` 和长度范围通过
遍历长度区间计算得出（没有各宽度常量列表），测试会强制校验
`BasicTotalSlots == TotalSlots`，自定义字母表的容量也由同一循环计算。格式合法的示例请
使用 `57DF`（字母表中包含数字 `3`、`4`、`5`、`7`；不包含 `9`）。非法示例为 `57dF` 或
`579d`。

自定义字母表只替换字符集；容量变为 `sum(base^MinLength..base^MaxLength)`，且必须能
放入 `int64`（最大基数 37；基数 38 会返回 `invalid_alphabet`）。空字母表或 `NULL`
会选择 `BaseAlphabet`。种子与自定义字母表同属部署格式，必须一起持久化。关于人工
转录错误的动机、跨 Seed 行为与缓解措施以及三层校验的说明，参见根目录
[README](../README.zh-CN.md) 和 [DESIGN](../DESIGN.md)。

**非法编码错误是一种人工转录校验。** 默认字母表排除了易混淆字形（`0/O/o`、
`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、`S/s`、`U/u`、`V/v` 以及 `K/k`
字母对），并且区分大小写。Go 和 WASM/JS 绑定会报告原因、出错字符/位置、允许的
字母表、长度范围以及 `case-sensitive` 提示。只接收状态码的 C ABI 封装会在其
`invalid_code` 消息中包含允许的字母表（或将其暴露出来作为提示）。对于手工录入而言，
这是可用性行为，而不是安全控制。

## 短 ID 布局

相同的种子和选项在所有语言中生成相同的 ID。下表中每一行都使用种子 `"42"`、槽位 `1`
和默认字母表。规范演示生产者密钥为 base64url `AAECAwQFBgcICQoLDA0ODw`（hex
`000102030405060708090a0b0c0d0e0f`）；CLI 的 `-producer-key` 请始终传入 base64url
形式（CLI 会优先尝试 base64url，再尝试 hex）。短生产者签名布局由 Go API
（`SignSlot` / `VerifySignedID`）和 CLI 提供；JS 封装以及 C、Python、Java、C#、C++ 绑定
提供 checksum 和 Enhanced，但不提供短生产者签名标签。

Seed 映射是命名空间绑定，不是经过认证的绑定：使用另一个 Seed 生成的格式合法编码会
确定性地解码为另一个槽位而不会失败，格式/checksum 校验不能证明 Seed 来源。若需拒绝
来自其他组件/Seed 的编码，请用每个 Seed/组件独立的生产者密钥校验可选短生产者签名
（错误密钥或被篡改的 tag 会以 `id_signature_verification_failed` 失败）；不提供该 API
的封装可通过 Go 库或 CLI 完成签发与校验。Checksum 与 Seed 无关，多个 Seed 共用同一
密钥时错误 Seed 的编码仍会验签成功并解码为另一个槽位，请按组件隔离或派生密钥。
Structured Seed 来源请使用由可信公钥验证的 Ed25519 签名。4 位 tag（base 20 下约
17.3 bit）是轻量级在线检查；离线验证需要至少 128 bit tag 熵（base 20 下为 30 位）或
Ed25519。参见[根 README](../README.zh-CN.md#错误-seed-的编码与如何拒绝)。

<table align="center">
  <thead>
    <tr>
      <th align="center">布局</th>
      <th align="center">选项（种子 <code>&quot;42&quot;</code>，槽位 <code>1</code>）</th>
      <th align="center">输出</th>
      <th align="center">长度</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">基础</td>
      <td align="center">默认（4–12）</td>
      <td align="center"><code>y4PR</code></td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">Checksum（默认范围）</td>
      <td align="center"><code>checksum</code>（总长度 4–12）</td>
      <td align="center"><code>43Ra</code>（<code>43R</code> + checksum <code>a</code>）</td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">Checksum 对齐</td>
      <td align="center"><code>checksum</code>，min 5 / max 13</td>
      <td align="center"><code>y4PRf</code>（<code>y4PR</code> + checksum <code>f</code>）</td>
      <td align="center">5</td>
    </tr>
    <tr>
      <td align="center">Enhanced</td>
      <td align="center"><code>enhanced: true</code>（checksum + 不允许相邻相同字符，总长度 4–16）</td>
      <td align="center"><code>r4JF</code>（3 位数据 + checksum <code>F</code>）</td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">生产者签名</td>
      <td align="center">生产者密钥，默认标签长度 4</td>
      <td align="center"><code>y4PRT3TD</code>（<code>y4PR</code> + 标签 <code>T3TD</code>）</td>
      <td align="center">8</td>
    </tr>
    <tr>
      <td align="center">Checksum + 签名</td>
      <td align="center"><code>checksum</code>，min 5 / max 13，<code>after_checksum</code>（默认）</td>
      <td align="center"><code>y4PRfT3TD</code>（<code>y4PR</code> + <code>f</code> + <code>T3TD</code>）</td>
      <td align="center">9</td>
    </tr>
    <tr>
      <td align="center">签名 + checksum</td>
      <td align="center"><code>checksum</code>，min 5 / max 13，<code>before_checksum</code></td>
      <td align="center"><code>y4PRT3TDf</code>（<code>y4PR</code> + <code>T3TD</code> + <code>f</code>）</td>
      <td align="center">9</td>
    </tr>
    <tr>
      <td align="center">Enhanced + 签名</td>
      <td align="center"><code>enhanced: true</code> + 生产者密钥</td>
      <td align="center"><code>r4JFHnh3</code>（<code>r4JF</code> + 标签 <code>Hnh3</code>）</td>
      <td align="center">8</td>
    </tr>
  </tbody>
</table>

**为什么默认范围下的 checksum 是 `43Ra` 而不是 `y4PRf`？** `min_length` 和 `max_length`
统计的是**总** ID 长度（包含 checksum 字符）。在默认 4–12 范围下，槽位 1 使用 3 个字符的
数据部分（`43R`）加 checksum `a` = `43Ra`。设置 min 5 / max 13 后为 4 个字符的数据部分
留出空间，因此同一槽位 1 为 `y4PR` + checksum `f` = `y4PRf`。checksum 和 Enhanced 也会
降低每个长度的容量（checksum 占用总长度中的一个字符，而禁止相邻相同字符会缩小每个长度
段的合法数量），因此每个长度段会更快填满；请使用支持功能的容量 API（例如 JS 的
`capacityForOptions` 或 C 的 `handyid_capacity_for_options`），而不是基础的
`totalSlots()` / `handyid_total_slots()`。

## 为什么需要 handyID

标识符经常需要经过人工环节：标签、订单小票、设备铭牌与巡检记录需要抄写、口述和重新录入。一个字符看错或写反，就可能导致人员访问错误的设备、订单或记录。

### 为什么需要它

- **现场转录错误。** 物联网设备标签、农场设备、外卖小票、服装标签以及户外配送/巡检单
  仍然由人工书写、口述和重新录入。过长的随机 ID 和易混淆字形（`0/O`、`1/I/l`、
  `2/Z`、`6/G`、`8/B`、`9/g` 以及 `K/k` 等大小写字母对）会在软件看到数据之前就引发
  错误。
- **录入现场没有数据库。** 手持终端、嵌入式设备以及离线的配送或农场工具往往无法查询
  编码对应什么。
- **跨语言行为不一致。** 每一层各自重新实现 ID 方案时，一种语言生成的编码可能在另一种
  语言中无法通过校验。
- **缺少安全的定制方式。** 团队需要使用自己的字母表或长度范围，同时不能破坏已存储的
  ID，也不能为每种语言分别重新编译。

### 需求场景

- 简短（默认 4 个字符）、无歧义、区分大小写的字母表，适合手写、打印和口述。
- 确定性、无冲突、可逆的编码 ↔ 槽位映射，无需数据库，也不引入运行时随机性。
- 由 Go、Python、JavaScript/TypeScript、Java、C#、C、C++、CLI 和 WASI 共享的一套
  冻结格式，并用同一份黄金测试向量验证。
- 可配置的种子、字母表和长度范围，并与存储的 ID 一起持久化。
- 校验错误会给出允许的字母表和长度范围，便于手工录入时核对。

### 实践建议

- **每个组件选择稳定的种子**（设备、订单、地块、巡检），并与字母表和长度范围一起
  持久化；已存储 ID 的配置永远不要更改。
- **创建时编码，录入时校验：** 打印或传输短编码；当人工输入或扫描时，先去除首尾空白，
  再调用 `validate`/`decode` 校验辅助函数；失败时展示错误中返回的允许字母表。
- **选择适合部署形态的产物：** 嵌入式或桌面应用使用原生 C 库/C++ 封装，数据工具使用
  Python wheel，浏览器/Node 使用 WASM，企业服务使用 Java/C# 封装，脚本或现场设备使用
  静态 CLI 二进制。
- **所有语言保持相同的种子和配置**，这样后端打印的编码可以由手持 CLI、浏览器 WASM
  页面或 Python 脚本校验。

跨语言实践流程：

```bash
# 1. 后端为订单槽位 42 生成标签编码并打印。
handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

# 2. 工作人员从标签上抄写编码；去除首尾空白并校验。
handyid validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}

# 3. 打错字会被拒绝，并给出允许的字母表，方便工作人员更正。
handyid validate -seed 42 -code JaD3x
# stdout 包含允许的字符 3457DFHJPRTaefhjnrty 以及长度范围 4..12
```

## 可选功能

可选功能：checksum、Readability、候选纠错、本地 Profile、Structured Seed、两个 int64 拼装容量（128-bit 上限）、可选 Ed25519 Structured Seed 签名，以及可选 Cryptographic 模式（FF1/AES-256 + Cycle Walking，覆盖完整合法 ID 排名域，要求高熵 Structured Seed）。这些功能默认关闭；未显式开启时行为不变。开启 Cryptographic 模式且域足够大时，ID 具备密码学不可预测性，可在应用自行实现授权、过期/撤销与密钥轮换的前提下用作令牌类不透明标识符；具体接口见各语言指南，配置/格式/签名状态/容量/安全说明见 [可选功能文档](../docs/FEATURES.zh-CN.md)。

## Go API 新增内容（v1.0.9）

根包 `handyid` 新增了 plain seed 辅助函数、种子分类、无种子与归一化校验、结构化
`CodeError`、宽度/容量辅助函数，以及更严格的 Structured Seed 验证/签名辅助函数；JS
轻量校验器新增对应的归一化辅助函数/常量，CLI `seed inspect` 会报告扩展后的种子元数据。
完整参考与可运行示例见 [GO-API.md](../docs/GO-API.md)。

### 种子辅助函数与分类

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">行为</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>IsStructuredSeed(value string) bool</code></td>
      <td align="center">仅做形状判断：点分隔字段的第二个字段以 <code>HIDSEED</code> 开头；<code>HIDSEED1ABC</code> 属于 plain seed（没有点分隔的 structured 形状）。</td>
    </tr>
    <tr>
      <td align="center"><code>ParseSeed(value string) (ParseResult, error)</code></td>
      <td align="center">分类并解析合法种子：成功时返回 <code>Kind</code> 为 legacy（plain）或 structured，且 err 为 nil。空白或格式错误的输入返回错误（例如 <code>handyid: seed is required</code>；非 structured 字段数会报告 <code>handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got 3</code>，并同时匹配 <code>ErrNotStructuredSeed</code> 与 <code>ErrInvalidStructuredSeed</code>）；<code>SeedKindInvalid</code> 由 <code>InspectSeed</code> 报告，<code>ParseSeed</code> 不会返回它。</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateSeed(seed string) error</code></td>
      <td align="center">检查种子是否合法：按原样使用的非空白普通种子或合法 Structured Seed；畸形 Structured Seed 形状返回错误。</td>
    </tr>
    <tr>
      <td align="center"><code>ValidatePlainSeed(seed string) error</code></td>
      <td align="center">仅面向 plain seed 的严格检查：structured 形状包装 <code>ErrPlainSeedRequired</code> 并附带提示（<code>handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed</code>）；空白返回 <code>ErrInvalidSeed</code>；首尾空白包装 <code>ErrSeedWhitespace</code> 并附带提示（<code>handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended</code>）；内部空格与 <code>HIDSEED1ABC</code> 允许；种子按原样使用。<code>errors.Is</code> 仍匹配原哨兵错误；<code>NewPlainChecked</code> 原样传播这些提示。</td>
    </tr>
    <tr>
      <td align="center"><code>ParseStructuredSeed(value string) (*StructuredSeed, error)</code></td>
      <td align="center">只解析 Structured Seed。非 structured 输入返回 <code>handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got N</code>（例如 <code>"42"</code> 为 <code>got 1</code>），且 <code>errors.Is</code> 同时匹配 <code>ErrNotStructuredSeed</code> 与 <code>ErrInvalidStructuredSeed</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>InspectSeed</code> 错误行为</td>
      <td align="center">空白输入报告 <code>Kind == SeedKindInvalid</code>、<code>Valid == false</code> 及错误；格式错误的 Structured Seed 报告 structured 元数据、<code>Valid == false</code> 及解析错误。</td>
    </tr>
    <tr>
      <td align="center"><code>NewPlainChecked(seed string) (*Generator, error)</code></td>
      <td align="center">通过 <code>ValidatePlainSeed</code> 校验并构造 Basic 默认生成器；拒绝 structured 形状的种子。</td>
    </tr>
    <tr>
      <td align="center"><code>NormalizeSeed(seed string) string</code></td>
      <td align="center">仅执行 <code>TrimSpace</code>：不校验、不折叠大小写。</td>
    </tr>
    <tr>
      <td align="center"><code>GeneratePlainSeed() (string, error)</code></td>
      <td align="center">16 个 <code>crypto/rand</code> 字节 → 32 个小写十六进制字符；非确定性；不是密钥（仅用于 Basic 命名空间/置换随机化；Cryptographic 模式仍要求 Structured Seed）。</td>
    </tr>
    <tr>
      <td align="center"><code>InspectSeed(value string) (SeedInfo, error)</code></td>
      <td align="center">诊断元数据：<code>Kind</code>、<code>Valid</code>、<code>PlainReady</code>、<code>Profile</code>、<code>Alphabet</code>、<code>MinLength</code>、<code>MaxLength</code>、<code>Structured</code>、<code>HasEd25519Signature</code>、<code>SignatureKeyID</code>、<code>Cryptographic</code>、<code>ProducerSignature</code>、<code>NeedsTrim</code>、<code>Checksum</code>、<code>Readability</code>、<code>Enhanced</code>、<code>TotalSlots</code>、<code>TotalSlotsText</code> 和 <code>TotalSlotsOverflowsInt64</code>。<code>Valid</code> 表示可分类的合法 legacy/structured 条目：带首尾空白的 plain seed 仍为 <code>Valid</code> 且 <code>NeedsTrim</code> 为真，因此严格检查 <code>NewPlainChecked</code> 可用性请使用 <code>PlainReady</code>（当且仅当 <code>Kind == SeedKindLegacy</code>、<code>Valid</code> 且 <code>!NeedsTrim</code> 时为真）。容量超出 <code>int64</code> 时 <code>TotalSlots</code> 为 <code>0</code>；请使用 <code>TotalSlotsText</code>/<code>TotalSlotsOverflowsInt64</code>。<code>HasEd25519Signature</code> 仅报告存在结构合法的签名块：<code>InspectSeed</code> 不验证 Ed25519 签名，因此被篡改的签名块仍可能报告 <code>Valid == true</code> 与 <code>HasEd25519Signature == true</code>；来源校验请使用 <code>ParseVerifiedStructuredSeed</code> 或 <code>VerifySignature(...).RequireValid()</code>。</td>
    </tr>
  </tbody>
</table>

常量与错误：编译期常量 `BasicMinLength`（4）、`BasicMaxLength`（12）、
`BasicTotalSlots`（`int64`，4311578947360000）、`EnhancedMinLength`（4）、
`EnhancedMaxLength`（16）、`SeedKindInvalid`（"invalid"）；哨兵错误
`ErrPlainSeedRequired`、`ErrSeedWhitespace`、`ErrEmptySignatureKeyID` 与
`ErrNotStructuredSeed`。

```go
g, err := handyid.NewPlainChecked("42")
// err == nil；槽位 1 → "y4PR" (string)，解码 "y4PR" → 1 (int64)
code, _ := g.EncodeSlot(1) // "y4PR" (string)
plain, _ := handyid.GeneratePlainSeed() // 32 个小写十六进制字符 (string)；每次调用随机，不是密钥
err = handyid.ValidatePlainSeed("abc.HIDSEED1.x")
// handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed
// errors.Is(err, handyid.ErrPlainSeedRequired) == true (bool)
err = handyid.ValidatePlainSeed(" 42 ")
// handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended
// errors.Is(err, handyid.ErrSeedWhitespace) == true (bool)
err = handyid.ValidatePlainSeed("HIDSEED1ABC") // nil：plain seed，没有点分隔的 structured 形状

info, err := handyid.InspectSeed(" 42 ")
// err == nil；info.Kind == handyid.SeedKindLegacy ("legacy") (SeedKind)
// info.Valid == true (bool)；info.PlainReady == false (bool)；info.NeedsTrim == true (bool)
// info.Profile == "basic"、info.Alphabet == "3457DFHJPRTaefhjnrty" (string)
// info.MinLength == 4、info.MaxLength == 12 (int)
// info.TotalSlots == 4311578947360000 (int64)；info.TotalSlotsText == "4311578947360000" (string)
// info.TotalSlotsOverflowsInt64 == false (bool)；info.Checksum/Readability/Enhanced == false (bool)

ready, err := handyid.InspectSeed("42")
// err == nil；ready.Valid == true (bool)；ready.PlainReady == true (bool)；ready.NeedsTrim == false (bool)
```

Plain seed 按原样使用，因此 `" 42 "` 和 `"42"` 会产生不同的编码。迁移说明：
`NewWithOptions` 仍按原样接受带首尾空白的 plain seed，而 `NewPlainChecked`（经由
`ValidatePlainSeed`）会以匹配 `ErrSeedWhitespace` 的错误及上述裁剪提示拒绝它；如果需要去除
首尾空白，请先调用 `NormalizeSeed`。请使用 `errors.Is` 匹配哨兵错误，而不是匹配错误文本。
`BasicOptions()` 是零值 `Options`，只匹配 Basic profile 的种子（不同于 `NewWithOptions`
的零选项自动路径）。CLI `handyid seed inspect` 会以 JSON 暴露相同的扩展字段：
`needs_trim`、`plain_ready`、`profile`、`min_length`、`max_length`、`checksum`、
`readability`、`enhanced`、`total_slots`、`total_slots_text` 和
`total_slots_overflows_int64`，以及原有的 Structured Seed 元数据；`valid`/
`signature_present` 并不验证 Ed25519 签名（请使用 `seed verify -public-key` 或
`ParseVerifiedStructuredSeed`）。已验证的输出参见 [CLI 指南](cli/README.zh-CN.md)。

### 无种子校验与 `CodeError`

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">行为</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>ValidateEnhancedCode(code string) (FormatValidation, error)</code></td>
      <td align="center">等价于 <code>ValidateCode(code, EnhancedOptions())</code>；无需种子即可校验格式/功能。不裁剪空白；原始用户输入请使用 <code>ValidateEnhancedCodeNormalized</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>ValidEnhancedCode(code string) bool</code></td>
      <td align="center"><code>ValidateEnhancedCode</code> 的布尔形式；不裁剪空白。</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateEnhancedCodeNormalized(code string) (FormatValidation, error)</code> / <code>ValidEnhancedCodeNormalized(code string) bool</code></td>
      <td align="center">通过 <code>Normalize</code> 裁剪首尾空白（保留大小写），再按固定 Enhanced profile 校验。</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateCodeNormalized(code string, options Options) (FormatValidation, error)</code> / <code>ValidCodeNormalized(code string, options Options) bool</code></td>
      <td align="center">通过 <code>Normalize</code> 裁剪首尾空白（保留大小写），再调用 <code>ValidateCode</code>。原始用户输入请使用这些函数；<code>ValidateCode</code>/<code>ValidCode</code> 不裁剪。</td>
    </tr>
    <tr>
      <td align="center">包级 <code>ValidateCode</code> / <code>ValidCode</code></td>
      <td align="center">无种子格式/功能校验。<code>handyid.ValidCode</code> 只检查 Basic 默认格式（4–12、默认字母表）；功能格式请使用带 options 的 <code>ValidateCode</code> 或 <code>ValidEnhancedCode</code>。</td>
    </tr>
  </tbody>
</table>

校验按固定顺序执行并在首个失败处停止：长度、字符、checksum（启用时）、readability
（启用时）。Basic 格式 v1 为长度后字符。`CodeError` 保留旧版 `Error()` 文本和
`errors.Is` 哨兵行为，同时暴露结构化字段：
`Kind`（`CodeErrorKindLength` = "length"、`CodeErrorKindCharacter` = "character"、
`CodeErrorKindChecksum` = "checksum"、`CodeErrorKindReadability` = "readability"、
`CodeErrorKindExhausted` = "exhausted"）、`Position`（字符错误与 readability 错误为从 1
开始的字节位置，其余为 0）、`Character`（字符错误与 readability 错误的出错字节，其余为
0）、`CharacterRune`（`Position` 处有效的 UTF-8 解码 rune；ASCII 等于 `Character`；
例如 `"éabc"` 报告 `Position` 1、`Character` `0xC3`、`CharacterRune` `'é'`；不可用或
无效时为 0）、
`AllowedAlphabet`、`MinLength`、`MaxLength` 与 `ChecksumVersion`。
`Unwrap()` 和 `Is()` 保留 `ErrInvalidCode` 以及具体类型的哨兵错误
（`ErrInvalidLength`、`ErrInvalidCharacter`、`ErrChecksumMismatch`、
`ErrReadabilityViolation` 或 `ErrExhausted`）。编码路径（`EncodeSlot`、
`EncodeSlotBig`、范围外的 `SignSlot`、`Encode`/`EncodeWithOptions` 耗尽）同样返回
`*CodeError` 且 `Kind == CodeErrorKindExhausted`，文本保持
`handyid: identifier slot space exhausted` 不变；这些编码路径错误匹配
`ErrExhausted`，但刻意不匹配 `ErrInvalidCode`。解码路径的耗尽错误仍同时匹配两者。

```go
validation, err := handyid.ValidateEnhancedCode("r4JF")
// err == nil；validation.Valid == true (bool)、validation.Data == "r4J" (string)、
// validation.Checksum == "F" (string)、validation.ChecksumVersion == 1 (int)
ok := handyid.ValidEnhancedCode("3337") // false (bool)
_, err = handyid.ValidateEnhancedCode("3337")
// handyid: readability constraint violated: character '3' repeats more than 1 times consecutively

var codeErr *handyid.CodeError
if errors.As(err, &codeErr) {
    // codeErr.Kind == handyid.CodeErrorKindReadability ("readability") (string)
    // codeErr.Position == 2 (int)；codeErr.Character == '3' (byte)；codeErr.CharacterRune == '3' (rune)
    // codeErr.MinLength == 4、codeErr.MaxLength == 16 (int)
}
_, err = handyid.ValidateCode("éabc", handyid.BasicOptions())
if errors.As(err, &codeErr) {
    // handyid: invalid character: character 'Ã' at position 1 is not in the allowed alphabet 3457DFHJPRTaefhjnrty (error)
    // codeErr.Kind == handyid.CodeErrorKindCharacter ("character") (string)
    // codeErr.Position == 1 (int)；codeErr.Character == 0xC3 (byte)；codeErr.CharacterRune == 'é' (rune)
}
_, err = handyid.New("42").DecodeSlot("579d")
if errors.As(err, &codeErr) {
    // codeErr.Kind == handyid.CodeErrorKindCharacter ("character") (string)
    // codeErr.Position == 3 (int)；codeErr.Character == '9' (byte)；codeErr.CharacterRune == '9' (rune)
    // codeErr.AllowedAlphabet == "3457DFHJPRTaefhjnrty" (string)
    // codeErr.MinLength == 4、codeErr.MaxLength == 12 (int)
}
// errors.Is(err, handyid.ErrInvalidCode) == true；errors.Is(err, handyid.ErrInvalidCharacter) == true
_, err = handyid.New("42").EncodeSlot(0)
// err.Error() == "handyid: identifier slot space exhausted" (string)
// errors.As(err, &codeErr) == true (bool)；codeErr.Kind == handyid.CodeErrorKindExhausted ("exhausted") (string)
// errors.Is(err, handyid.ErrExhausted) == true (bool)；errors.Is(err, handyid.ErrInvalidCode) == false (bool)
```

### 宽度、`Format` 与容量辅助函数

当容量超出 `int64` 时，为向后兼容，`Format.TotalSlots`（以及 `Generator.TotalSlots`）仍
保持为 `0`；请使用 `TotalSlotsOverflowsInt64()`、`TotalSlotsBig()` 以及精确十进制文本
`TotalSlotsText`（Enhanced 4–16 为 `"16024522975128986079"`）。Basic 格式始终精确放入
`TotalSlots`，且 `BasicTotalSlots` 是 `int64` 编译期常量（`4311578947360000`）。
`Generator` 新增 `TotalSlotsOverflowsInt64()`、`MaxInt64Slot()`（容量与 `math.MaxInt64`
中的较小值；Enhanced 返回 `9223372036854775807`）以及
`SlotFitsInt64(slot *big.Int) bool`（为正、不超过容量且可表示为 `int64`）。

`WidthSegment` 包含 `Width int`、`Capacity *big.Int`、`FirstSlot *big.Int` 和
`LastSlot *big.Int`（从 1 开始、包含端点的累计槽位边界），并提供 nil 安全的 `int64`
访问器 `CapacityInt64() (int64, bool)`、`FirstSlotInt64() (int64, bool)` 与
`LastSlotInt64() (int64, bool)`：当接收者为 nil、值为 nil/溢出，或为 Cryptographic 模式下的
`nil` 槽位边界时返回 `(0, false)`。包级函数有 `WidthSegments(options)` 和
`CapacityAtWidth(options, width)`；`Generator` 提供 `WidthSegments()`、
`CapacityAtWidth(width)`、`FirstSlotForWidth(width)`、`SlotWidth(slot)`、
`SlotWidthBig(slot *big.Int) (int, error)`（用于超过 `math.MaxInt64` 的槽位；
`SlotWidth` 委托给它）以及 `WidthRange(width) (firstSlot, lastSlot int64, ok bool)`
（包含端点的 1 起始累计范围；nil generator、超出配置范围、Cryptographic 模式或
`int64` 溢出时 `ok` 为 false）。`CapacityAtWidthInt64(options, width) (int64, error)`
是带 `int64` 检查的包级辅助函数，宽度容量超过 `int64` 时返回包装
`ErrCapacityOverflow` 的错误。`Width` 是配置的**总** ID 长度：启用 checksum 时包含校验
字符，不包含 producer 签名标签（该标签在核心编码后附加固定字符）。Cryptographic 模式下
`Capacity` 为精确值，但 `FirstSlot`/`LastSlot` 为 `nil`，且
`FirstSlotForWidth`/`SlotWidth`/`SlotWidthBig` 返回 `ErrSequentialSlotOrderUnavailable`。
宽度超出配置范围时返回包装了 `ErrInvalidLength` 的错误。`WidthSegments()` 每次调用都会
重新计算新的 `big.Int` 值；热点路径请缓存返回的分段。

`EnhancedOptions()` 返回一个 profile 标记：设置 `Enhanced = true`，并将 `Checksum` 与
`Readability` 留为 `nil`；不要原地修改其子字段，需要自定义功能设置时请构造显式的
`Options` 值。

<table align="center">
  <thead>
    <tr>
      <th align="center">配置 / 宽度</th>
      <th align="center">容量</th>
      <th align="center">槽位范围</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Enhanced 宽度 4</td>
      <td align="center"><code>6840</code></td>
      <td align="center"><code>1..6840</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 宽度 5</td>
      <td align="center"><code>130321</code></td>
      <td align="center"><code>6841..137161</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 宽度 6</td>
      <td align="center"><code>2476440</code></td>
      <td align="center"><code>137162..2613601</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–12 合计</td>
      <td align="center"><code>122961936936618</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–16 合计</td>
      <td align="center"><code>16024522975128986079</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Basic 宽度 4 / 宽度 5</td>
      <td align="center"><code>160000</code> / <code>3200000</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Checksum 宽度 4</td>
      <td align="center"><code>8000</code></td>
      <td align="center">—</td>
    </tr>
  </tbody>
</table>

```go
g, err := handyid.NewWithOptions("42", handyid.EnhancedOptions())
// err == nil
first, _ := g.FirstSlotForWidth(5) // 6841 (*big.Int)
width, _ := g.SlotWidth(6840)      // 4 (int)
width, _ = g.SlotWidth(6841)       // 5 (int)
lo, hi, ok := g.WidthRange(5)      // 6841 (int64)、137161 (int64)、true (bool)
width, _ = g.SlotWidthBig(big.NewInt(6840)) // 4 (int)
cap5, _ := handyid.CapacityAtWidthInt64(handyid.EnhancedOptions(), 5) // 130321 (int64)
segments := g.WidthSegments()
segCap, segCapOK := segments[0].CapacityInt64()     // 6840 (int64)、true (bool)
segFirst, segFirstOK := segments[0].FirstSlotInt64() // 1 (int64)、true (bool)
segLast, segLastOK := segments[0].LastSlotInt64()   // 6840 (int64)、true (bool)
format := g.Format()
// format.TotalSlots == 0 (int64，向后兼容占位值)
// format.TotalSlotsText == "16024522975128986079" (string)
// format.TotalSlotsOverflowsInt64() == true (bool)
total, _ := format.TotalSlotsBig() // 16024522975128986079 (*big.Int)
```

### Structured Seed 验证与签名辅助函数

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">行为</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>SignatureVerification.OK() bool</code></td>
      <td align="center">仅当 <code>State == "valid"</code> <strong>且</strong> <code>Verified == true</code>（在所提供的受信任公钥下验证通过）时为 true。</td>
    </tr>
    <tr>
      <td align="center"><code>SignatureVerification.RequireValid() error</code></td>
      <td align="center">无签名 → 包装 <code>ErrSignatureNotPresent</code>；已签名但未验证/无效 → 包装 <code>ErrSignatureVerificationFailed</code>；消息中包含 state/reason。</td>
    </tr>
    <tr>
      <td align="center"><code>ParseVerifiedStructuredSeed(value string, publicKey ed25519.PublicKey, expectedKeyID ...string) (*StructuredSeed, error)</code></td>
      <td align="center">严格解析 + 验证：要求存在有效签名；无签名返回 <code>ErrSignatureNotPresent</code>；多个 <code>expectedKeyID</code> 参数按任意一个匹配（支持密钥轮换）；省略则不检查 Key ID，显式传入 <code>""</code> 只匹配空的已签名 Key ID。不匹配时包装 <code>ErrSignatureKeyIDMismatch</code>，消息为 <code>handyid: structured seed signature key ID mismatch: got "&lt;got&gt;" want one of ["a", "b"]</code>。nil 公钥返回 <code>ErrTrustedPublicKeyRequired</code>；畸形公钥返回 <code>ErrInvalidPublicKey</code>；错误密钥/无效签名保留 <code>ErrSignatureVerificationFailed</code>，并通过 <code>RequireValid</code> 包含 state/reason。非 structured 输入同时包装 <code>ErrNotStructuredSeed</code> 与 <code>ErrInvalidStructuredSeed</code>。<code>err == nil</code> 表示已验证（且期望的 key ID 已匹配）。</td>
    </tr>
    <tr>
      <td align="center"><code>ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error)</code></td>
      <td align="center">对无签名种子返回 err == nil 且 <code>State == "unsigned"</code>。建议检查 <code>verification.OK()</code>/<code>RequireValid()</code> 或使用严格辅助函数。</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).SignEd25519WithKeyPair(privateKey ed25519.PrivateKey) (*StructuredSeed, string, error)</code></td>
      <td align="center">签名并自动派生 key ID（来自 <code>Ed25519KeyFingerprint(publicKey)</code>，格式为 <code>ed25519:&lt;base64url(sha256(pub))&gt;</code>）。现有 <code>SignEd25519(privateKey, keyID)</code> 不变，且为兼容性仍接受空 key ID；建议使用非空 key ID 或该辅助函数。</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeed(options Options) (*StructuredSeed, ed25519.PrivateKey, ed25519.PublicKey, string, error)</code></td>
      <td align="center">生成 Structured Seed、密钥对和自动 key ID 签名，并返回私钥/公钥与 key ID。返回的私钥是调用方持有的秘密材料：不再需要后请清零（例如 <code>clear(private)</code> 或显式字节循环）。key ID 即公钥指纹，可作为 <code>expectedKeyID</code> 传给 <code>ParseVerifiedStructuredSeed</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error)</code></td>
      <td align="center">面向“仅保存公钥并丢弃私钥”流程的一次性签发辅助函数：生成种子和密钥对，用指纹 key ID 签名，编码公钥，并在返回前清零临时私钥。</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeedWithKey(options Options, privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error)</code></td>
      <td align="center">使用已有私钥和非空 key ID 为新的 Structured Seed 签名；空 key ID 返回包装 <code>ErrEmptySignatureKeyID</code> 的错误。</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).MatchesOptions(options Options) bool</code> / <code>ValidateOptions(options Options) error</code> / <code>(*StructuredSeed).DiffOptions(options Options) []string</code></td>
      <td align="center">规范配置比较（包含迁移 legacy 语义）。<code>ValidateOptions</code> 不匹配时返回 <code>*OptionsConflictError</code>，包含 <code>SeedProfile</code>、<code>OptionsProfile</code> 与字段级 <code>Differences</code>（<code>DiffOptions</code> 返回相同的差异字符串），并包装 <code>ErrStructuredSeedOptionsConflict</code>。<code>BasicOptions()</code> 只匹配 Basic profile 的种子。</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).GeneratorForOptions(options Options) (*Generator, error)</code></td>
      <td align="center">先校验 options 与种子配置一致，再调用 <code>Generator()</code>（会对存储载荷重新执行 <code>Verify()</code>），不重新解析序列化字符串。优先使用 <code>parsed.Generator()</code> 或此方法，而不是 <code>NewWithOptions(parsed.String(), Options{})</code>；已通过 <code>ParseVerifiedStructuredSeed</code> 解析或已验证摘要/签名时，可直接调用 <code>Generator()</code>。本辅助函数不验证可选的 Ed25519 签名；来源校验请使用 <code>ParseVerifiedStructuredSeed</code> 或 <code>VerifySignature</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>StructuredSeedFeatures.CryptographicEnabled() bool</code> / <code>ProducerSignatureEnabled() bool</code>（以及 <code>StructuredSeedConfig</code> 上的同名方法）</td>
      <td align="center">nil 安全的访问器。Ed25519 种子来源签名（<code>HasSignature</code>、<code>SignatureKeyID</code>、<code>VerifySignature</code>）与 producer ID 标签（<code>Features.Signature</code> / <code>ProducerSignatureEnabled</code>）是不同概念。</td>
    </tr>
  </tbody>
</table>

推荐流程：

```go
parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(seedText, trustedPublicKey)
// 对无签名种子 err 也为 nil；verification.State == "unsigned"。
if err == nil && verification.RequireValid() == nil {
    g, err := parsed.GeneratorForOptions(handyid.EnhancedOptions())
    if err == nil {
        validator := g.Validator() // 该 Structured Seed 的 *handyid.Validator
        _ = validator
    }
}
```

或使用严格验证：`parsed, err := handyid.ParseVerifiedStructuredSeed(seedText,
trustedPublicKey, expectedKeyID)`；密钥轮换时可传入多个 key ID
（`expectedKeyID, previousKeyID`），任意一个匹配即可。若不想接触私钥，可使用：

```go
structured, encodedPublicKey, keyID, err := handyid.GenerateSignedStructuredSeedString(handyid.EnhancedOptions())
// err == nil；保存 structured + encodedPublicKey + keyID（临时私钥已在函数内部清零）
// 之后从带外可信来源加载 trustedPublicKey（例如对已保存公钥调用
// handyid.ParseEd25519PublicKey(encodedPublicKey)）。
trustedPublicKey, err := handyid.ParseEd25519PublicKey(encodedPublicKey)
parsed, err := handyid.ParseVerifiedStructuredSeed(structured, trustedPublicKey, keyID)
// err == nil 表示签名已在 trustedPublicKey 下验证通过，且绑定的 key ID 匹配
```

选项检查示例：

```go
masterSeed := "000102030405060708090a0b0c0d0e0f"
parsed, _ := handyid.StructureSeed(masterSeed, handyid.EnhancedOptions())
matchesEnhanced := parsed.MatchesOptions(handyid.EnhancedOptions()) // true (bool)
matchesBasic := parsed.MatchesOptions(handyid.BasicOptions())       // false (bool)
enhancedMin6 := handyid.EnhancedOptions()
enhancedMin6.MinLength = 6
diff := parsed.DiffOptions(enhancedMin6) // []string{"min_length: seed 4, options 6"} ([]string)
err := parsed.ValidateOptions(enhancedMin6)
var conflict *handyid.OptionsConflictError
// errors.As(err, &conflict) == true (bool)；conflict.SeedProfile == "enhanced" (string)
// conflict.OptionsProfile == "enhanced" (string)；conflict.Differences == diff ([]string)
// err.Error() == `handyid: explicit options conflict with structured seed configuration: seed profile "enhanced", options profile "enhanced", differences: min_length: seed 4, options 6` (string)
// errors.Is(err, handyid.ErrStructuredSeedOptionsConflict) == true (bool)
```

**信任锚说明（威胁模型）：** 如果公钥与种子存放在同一个数据库中，且攻击者能同时替换
两者，本地验证就无法发现替换。签名可以防意外损坏，并在受信任公钥通过带外方式（配置、
代码或独立存储）提供时有效；在需要防替换的场景中请使用独立的信任锚。详见
[SECURITY.md](../SECURITY.md)。

## 产物矩阵

运行 `./scripts/build-dist.sh`（或 `make dist`）可生成 `dist/`。`dist/` 已被 gitignore，
本地构建的产物**不会**提交；GitHub Actions 负责构建并上传各平台产物。当前 CI 与
发布工作流运行以下任务：

- **CI `lint` 任务**（`ubuntu-24.04`）：golangci-lint；
- **CI `test` 任务**（`ubuntu-24.04`）：Go vet 与竞态测试、构建分发产物（所有目标的
  CLI 二进制、JS/WASM 和 WASI 模块、宿主 C 共享库、在 JDK 22+ 可用时构建 Java jar）、
  通过 `gcc-aarch64-linux-gnu` 交叉构建 Linux arm64 C 共享库、跨语言绑定测试以及短时
  模糊测试；
- **CI `go-compat` 任务**（`ubuntu-22.04`）：在 Go 1.18 至 1.27.x 及最新稳定版上运行
  `go vet` 和 `go test`；
- **Release `verify` 任务**（`ubuntu-24.04`）：golangci-lint、Go vet/竞态测试、短时
  模糊测试、构建分发产物与 Linux arm64 C 共享库、跨语言绑定测试、npm 包以及 Linux
  Python wheel；
- **Release `macos` 任务**（`macos-latest`）：C 共享库（在 `clang -arch x86_64` 可用时
  包含 Intel `darwin-amd64` 切片）、CLI 二进制、WASM 以及 macOS Python wheel；
- **Release `windows-shared` 任务**：用 MSYS2 MinGW-w64 构建 Windows C 共享库
  （`handyid.dll`）以及 Windows Python wheel。

原生 CLI 二进制为 darwin、linux 和 windows 的 amd64（Intel）与 arm64（Apple Silicon
和 ARM 服务器）交叉编译。发布的 `package` 任务负责组装各语言的 zip 包；release 任务
创建 GitHub Release 并发布 Go 模块。

<table align="center">
  <thead>
    <tr>
      <th align="center">产物</th>
      <th align="center">路径 / 源码</th>
      <th align="center">语言 / 运行时</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go 库源码</td>
      <td align="center">模块根目录</td>
      <td align="center">Go 1.18 – 1.27+（从 1.18 到最新版本，CI 中测试每个次版本）</td>
    </tr>
    <tr>
      <td align="center">C ABI 共享库</td>
      <td align="center">CI 产物 <code>dist/c/&lt;os&gt;-&lt;arch&gt;/libhandyid.{dylib,so}</code> / <code>handyid.dll</code>；头文件 <code>bindings/c/handyid.h</code>（发布为 <code>dist/c/handyid.h</code>）</td>
      <td align="center">C、C++、Rust、Ruby FFI、LuaJIT、Python <code>ctypes</code> 及其他 FFI 调用方</td>
    </tr>
    <tr>
      <td align="center">C++ 仅头文件封装</td>
      <td align="center"><code>bindings/cpp/handyid.hpp</code></td>
      <td align="center">C++17</td>
    </tr>
    <tr>
      <td align="center">Python 绑定 / wheel</td>
      <td align="center"><code>bindings/python/handyid.py</code> + <code>bindings/python/test_handyid.py</code>；发布 wheel 通过 <code>scripts/build-python-wheel.sh</code> 打包原生库</td>
      <td align="center">Python 3.8+（仅使用标准库 <code>ctypes</code>）</td>
    </tr>
    <tr>
      <td align="center">JavaScript/TypeScript WASM 桥接</td>
      <td align="center"><code>dist/wasm/handyid-js.wasm</code> + <code>dist/wasm/wasm_exec.js</code> + <code>bindings/js/handyid.mjs</code> + <code>bindings/js/handyid.d.ts</code></td>
      <td align="center">Node.js 18+ ESM 及浏览器</td>
    </tr>
    <tr>
      <td align="center">TypeScript / npm 包</td>
      <td align="center"><code>bindings/js/package.json</code> + <code>handyid.mjs</code> + <code>handyid.d.ts</code> + <code>handyid-validate.mjs</code> + <code>handyid-validate.d.ts</code> + <code>README.md</code> + <code>README.zh-CN.md</code>；<code>scripts/package-js.sh</code> 暂存发布 tarball，并捆绑 <code>handyid-js.wasm</code> + <code>wasm_exec.js</code></td>
      <td align="center">Node.js 18+ 及 TypeScript 用户</td>
    </tr>
    <tr>
      <td align="center">WASI WebAssembly CLI</td>
      <td align="center"><code>dist/wasm/handyid-wasi.wasm</code></td>
      <td align="center">WASI preview 1 运行时（wasmtime、wazero、WasmEdge、Node <code>node:wasi</code>）</td>
    </tr>
    <tr>
      <td align="center">原生 CLI 二进制</td>
      <td align="center"><code>dist/cli/handyid-darwin-{arm64,amd64}</code>、<code>handyid-linux-{amd64,arm64}</code>、<code>handyid-windows-{amd64,arm64}.exe</code></td>
      <td align="center">任意语言通过子进程 + JSON 调用；支持 <code>-alphabet</code>、<code>-min-length</code>、<code>-max-length</code></td>
    </tr>
    <tr>
      <td align="center">Java 绑定</td>
      <td align="center"><code>bindings/java/src/handyid/HandyID.java</code> + CI 构建的 <code>dist/java/handyid.jar</code></td>
      <td align="center">JDK 22+（<code>java.lang.foreign</code>）</td>
    </tr>
    <tr>
      <td align="center">C# 绑定</td>
      <td align="center"><code>bindings/csharp/src/HandyID.cs</code>（+ <code>HandyId.csproj</code>）</td>
      <td align="center">.NET 6+（P/Invoke；测试使用 .NET 8 SDK）</td>
    </tr>
  </tbody>
</table>

每次构建都会写入 `dist/SHA256SUMS` 和 `dist/BUILD-INFO.txt`。

## 版本支持策略

每个 `handyid` 版本支持产物矩阵中列出的主要语言/运行时版本：Go 1.18–1.27+（测试
每个次版本）、Python 3.8+、Node.js 18+、.NET 6+、C++17，以及 Java 绑定所需的
JDK 22+。更旧的运行时版本未经测试，也不作保证；如果你需要它们，请从源码构建或自行
适配绑定。对更旧操作系统的二进制兼容性
也不作保证；每个平台 zip 都在相应的当前 GitHub Actions runner 上构建。

## 从源码构建

> 本地构建仅用于开发和测试。`dist/` 已被 gitignore，不会随发布提供；使用方应从
> GitHub Actions 获取产物（或在自己的环境中从源码构建）。

要求：

- Go 1.18 – 1.27+（从 1.18 到最新版本，CI 中测试每个次版本）用于构建和测试库；完整的
  `scripts/build-dist.sh` 需要 Go 1.21+（WASI `wasip1/wasm`）。建议使用最新的稳定版
  Go；
- 宿主平台的 C 编译器（macOS 用 `clang`，Linux 用 `gcc`，Windows 用 MinGW-w64 GCC）
  用于构建 C 共享库；
- 可选工具：`clang`（在 Apple Silicon 上生成 macOS x86_64/Intel 切片）、
  `javac`/`jar`（JDK 22+，用于 `dist/java/handyid.jar`）、Node.js、Python 3、
  C++17 编译器，以及用于绑定测试的 .NET 8 SDK。

```bash
./scripts/build-dist.sh
# 或者：
make dist
```

环境变量覆盖：

<table align="center">
  <thead>
    <tr>
      <th align="center">变量</th>
      <th align="center">默认值</th>
      <th align="center">含义</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>GO</code></td>
      <td align="center"><code>go</code></td>
      <td align="center">Go 工具链命令</td>
    </tr>
    <tr>
      <td align="center"><code>VERSION</code></td>
      <td align="center"><code>git describe --tags --always --dirty</code> 或 <code>dev</code></td>
      <td align="center">CLI/JAR 构建版本字符串</td>
    </tr>
    <tr>
      <td align="center"><code>CLI_TARGETS</code></td>
      <td align="center"><code>darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64</code></td>
      <td align="center">以空格分隔的 <code>GOOS/GOARCH</code> 目标</td>
    </tr>
  </tbody>
</table>

脚本执行以下步骤：

1. 为所有 `CLI_TARGETS` 交叉编译静态 CLI 二进制（`CGO_ENABLED=0`）；
2. 构建 `dist/wasm/handyid-js.wasm`（`GOOS=js GOARCH=wasm`），并从
   `$GOROOT/lib/wasm/` 复制 Go 的 `wasm_exec.js`；
3. 构建 `dist/wasm/handyid-wasi.wasm`（`GOOS=wasip1 GOARCH=wasm`）；
4. 构建宿主 C 共享库（`CGO_ENABLED=1 -buildmode=c-shared`），在 macOS 上设置
   `@rpath` 安装名，并将 `bindings/c/handyid.h` 复制到 `dist/c/handyid.h`；
5. 在 Apple Silicon 上尝试额外构建 `darwin-amd64`（Intel）dylib；
6. 当 `javac`/`jar` 支持 `--release 22` 时构建 `dist/java/handyid.jar`（否则跳过）；
7. 写入 `dist/BUILD-INFO.txt` 和 `dist/SHA256SUMS`。

在非 Linux 主机上构建 Linux `.so`，请使用 Linux 容器/虚拟机或 CI：

```bash
docker run --rm -v "$PWD":/src -w /src golang:latest \
  sh -c 'CGO_ENABLED=1 go build -buildmode=c-shared -o dist/c/linux-amd64/libhandyid.so ./cmd/cshared'
```

在 Windows 上，请在 MSYS2 MinGW64 shell 中运行脚本，使 `gcc` 位于 `PATH` 中；脚本会
生成 `dist/c/windows-<arch>/handyid.dll` 和 `dist/c/handyid.h`。

## C ABI

包含 `dist/c/handyid.h`（权威维护的头文件是
[`bindings/c/handyid.h`](c/handyid.h)）。所有输入字符串均为以 NUL 结尾的 UTF-8/ASCII；
种子不得包含内嵌的 NUL 字节。调用方提供所有输出缓冲区；库从不为调用方分配内存，也不会
在调用之间保留 Go 指针。每个函数都是无状态的，可安全地并发调用。

自定义字母表参数是可选的：`NULL` 或 `""` 选择默认字母表。自定义字母表必须至少包含
两个唯一的可打印 ASCII 字符（`0x21..0x7E`，不含空格），且容量必须能放入 `int64`；
非法字母表返回 `HANDYID_ERR_INVALID_ALPHABET`（`-6`）。所配置的字母表是原始字符集；
库会按种子对其洗牌。

头文件刻意**不定义 `HANDYID_TOTAL_SLOTS` 宏**。默认总数由字母表和长度范围计算得出，
写死的宏可能与实现产生偏差。查询默认字母表的容量请使用 `handyid_total_slots()`，查询
自定义字母表的容量请使用 `handyid_total_slots_for_alphabet()`。同样的原则也适用于
Go（`TotalSlots` 由 `BaseAlphabet` 和长度范围计算得出，编译期常量 `BasicTotalSlots`
经测试校验与其一致，另有 `CapacityForAlphabet`）、
Python（`TOTAL_SLOTS` 在导入时从原生核心读取）、C++（`kTotalSlots` 在编译期推导，
另有 `totalSlots`）以及 C#（`TotalSlots` 计算得出，另有 `TotalSlotsForAlphabet`）。

**两个 int64 拼装的容量。** `handyid_capacity_for_options(alphabet, min_length,
max_length, settings_json, &total_out)` 接收可选字母表（`NULL`/`""` 选择默认）、
`min_length`/`max_length`（总 ID 长度；`0` 选择默认值）和 JSON 设置字符串，写出一个
`long long` 容量；若值无法放入 `int64`，返回 `HANDYID_ERR_CAPACITY_OVERFLOW`。对于更大
的值，`handyid_capacity_for_options_128(alphabet, min_length, max_length, settings_json,
&high_out, &low_out)` 接收相同的输入，并写出两个有符号 `int64` 输出 `high_out` 和
`low_out`。这两个值以低 64 位的二进制补码位模式表示一个非负 128 位容量：

```text
value = High * 2^64 + uint64(Low)
```

`Low` 是有符号 `int64`，因此只要低 64 位的第 63 位被置位，即使 `High == 0`，`Low` 也会
是**负数**。请先将它转换为无符号 64 位位模式（例如 `(uint64_t)low_out`）再相加；不要把
负的 `Low` 当成错误。超过 `2^127 - 1` 返回 `HANDYID_ERR_CAPACITY_OVERFLOW`。当容量能放入
`int64` 时，`High == 0` 且 `Low >= 0`。具体数值如下：

<table align="center">
  <thead>
    <tr>
      <th align="center">配置</th>
      <th align="center"><code>high_out</code>（int64）</th>
      <th align="center"><code>low_out</code>（int64）</th>
      <th align="center">精确容量（十进制）</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">基础 4–12</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>4311578947360000</code></td>
      <td align="center"><code>4311578947360000</code></td>
    </tr>
    <tr>
      <td align="center">Checksum 4–12</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>215578947368000</code></td>
      <td align="center"><code>215578947368000</code></td>
    </tr>
    <tr>
      <td align="center">Checksum 4–16</td>
      <td align="center"><code>1</code></td>
      <td align="center"><code>-2400856568471735232</code></td>
      <td align="center"><code>34492631578947368000</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–16</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>-2422221098580565537</code></td>
      <td align="center"><code>16024522975128986079</code></td>
    </tr>
  </tbody>
</table>

例如，Enhanced 4–16 写出 `High = 0`、`Low = -2422221098580565537`；将 `Low` 解释为
`uint64_t` 得到 `16024522975128986079`，因此容量为
`0 * 2^64 + 16024522975128986079 = 16024522975128986079`。Checksum 4–16 写出
`High = 1`、`Low = -2400856568471735232`；`1 * 2^64 + uint64_t(-2400856568471735232) =
34492631578947368000`。C++/Java/C# 封装以 `capacityForOptions128` /
`CapacityForOptions128` 暴露同样的拆分；Go 的 `CapacityForOptions128` 返回
`Int128{High, Low}`，并提供 `Big()`、`FitsInt64()` 与 `Int64()` 辅助方法。完整容量表见
[可选功能文档](../docs/FEATURES.zh-CN.md)，Go 表示见 [GO-API.md](../docs/GO-API.md)。

### 状态码

<table align="center">
  <thead>
    <tr>
      <th align="center">宏</th>
      <th align="center">值</th>
      <th align="center">含义</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>HANDYID_OK</code></td>
      <td align="center"><code>0</code></td>
      <td align="center">成功</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_SEED</code></td>
      <td align="center"><code>-1</code></td>
      <td align="center">种子为 <code>NULL</code>、空字符串或仅含空白字符</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_EXHAUSTED</code></td>
      <td align="center"><code>-2</code></td>
      <td align="center">槽位超出所配置字母表的 <code>[1, total]</code> 范围</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_CODE</code></td>
      <td align="center"><code>-3</code></td>
      <td align="center">编码/输入的长度或字符非法；应将所配置的字母表返回给用户作为提示</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_BUFFER_TOO_SMALL</code></td>
      <td align="center"><code>-4</code></td>
      <td align="center">输出缓冲区为 <code>NULL</code> 或过短（需要 <code>length + 1</code>）</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INTERNAL</code></td>
      <td align="center"><code>-5</code></td>
      <td align="center">意外的内部错误</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_ALPHABET</code></td>
      <td align="center"><code>-6</code></td>
      <td align="center">自定义字母表非法</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_LENGTH</code></td>
      <td align="center"><code>-7</code></td>
      <td align="center">自定义长度范围非法，或其容量/轮运算导致 int64 溢出</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_CAPACITY_OVERFLOW</code></td>
      <td align="center"><code>-36</code></td>
      <td align="center">容量超过 <code>2^127 - 1</code>（两个 int64 表示的上限）</td>
    </tr>
  </tbody>
</table>

此表列出核心格式 v1 状态码以及容量溢出。可选功能、checksum、readability、Structured
Seed、Ed25519 签名、producer 签名与 Cryptographic 状态值一直延伸到
[`bindings/c/handyid.h`](c/handyid.h) 中声明的范围（例如
<code>HANDYID_ERR_CHECKSUM_MISMATCH</code> <code>-8</code>、
<code>HANDYID_ERR_INVALID_CHARACTER</code> <code>-9</code>、
<code>HANDYID_ERR_READABILITY_VIOLATION</code> <code>-17</code> 和
<code>HANDYID_ERR_CAPACITY_OVERFLOW</code> <code>-36</code>，直到 <code>-39</code>）；完整列表
见 [C 指南](c/README.zh-CN.md) 与头文件。

**错误提示说明：** C ABI 仅以状态码形式报告 `HANDYID_ERR_INVALID_CODE`，不携带详细
原因或字符位置。头文件说明调用方应将所配置的字母表展示给用户作为提示。可以使用
`handyid_base_alphabet`（默认值，`3457DFHJPRTaefhjnrty`）或
`handyid_shuffled_alphabet`（自定义），或者调用方自己配置的字母表来显示允许的字符。
Python、Java、C# 和 C++ 封装会在其 `invalid_code` 消息中包含所配置的字母表和长度
范围；Go API 和 WebAssembly 绑定还会包含完整原因以及出错字符/位置。

### 函数

<table align="center">
  <thead>
    <tr>
      <th align="center">函数</th>
      <th align="center">行为</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>int handyid_encode(const char* seed, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">使用默认字母表将 4–12 个字符的编码加 NUL 写入 <code>out</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_alphabet(const char* seed, const char* alphabet, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">同上，可选用自定义字母表（<code>NULL</code>/<code>&quot;&quot;</code> 表示默认）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">同上，可选用自定义字母表和自定义长度范围（<code>0</code> 选择默认值 4/12）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode(const char* seed, const char* code, long long* slot_out)</code></td>
      <td align="center">精确反向查找从 1 开始的槽位（不裁剪空白）。<code>slot_out</code> 可为 <code>NULL</code>，此时仅做校验。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_alphabet(const char* seed, const char* alphabet, const char* code, long long* slot_out)</code></td>
      <td align="center">同上，可选用自定义字母表。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* code, long long* slot_out)</code></td>
      <td align="center">同上，可选用自定义字母表和长度范围。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate(const char* seed, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">校验并反向查找。当 <code>trim</code> 非零时先去除首尾空白（保留大小写）。只要 <code>normalized_out</code> 非 NULL 且足够大，即使校验失败也会写入候选编码。<code>slot_out</code> 仅在成功时写入。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_alphabet(const char* seed, const char* alphabet, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">同上，可选用自定义字母表。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">同上，可选用自定义字母表和长度范围。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_normalize(const char* input, char* out, size_t out_len)</code></td>
      <td align="center">去除首尾空白并写入 <code>out</code>。不做校验。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_valid_code(const char* code)</code></td>
      <td align="center">按默认字母表进行格式级检查：有效返回 <code>1</code>，无效返回 <code>0</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_seed(const char* seed)</code></td>
      <td align="center">合法种子（按原样使用的非空白普通种子或合法 Structured Seed）返回 <code>1</code>；畸形 structured 形状返回 <code>0</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_alphabet(const char* seed, char* out, size_t out_len)</code></td>
      <td align="center">写出经种子洗牌的默认字母表（种子 <code>42</code> 时为 <code>n7RehD3arPTFt54fyHjJ</code>）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet(const char* seed, const char* alphabet, char* out, size_t out_len)</code></td>
      <td align="center">写出默认或自定义字母表经种子洗牌后的结果（种子 <code>42</code> 时为 <code>n7RehD3arPTFt54fyHjJ</code>；种子 <code>42</code> + <code>0123456789ABCDEF</code> 时为 <code>46213DCBA87590EF</code>）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet_with_options(const char* seed, const char* alphabet, int min_length, int max_length, char* out, size_t out_len)</code></td>
      <td align="center">同上，可选用自定义字母表和长度范围（两者都会校验）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_base_alphabet(char* out, size_t out_len)</code></td>
      <td align="center">写出共享的默认字母表 <code>3457DFHJPRTaefhjnrty</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>long long handyid_total_slots(void)</code></td>
      <td align="center">返回 <code>4311578947360000</code>（默认字母表的容量，由该字母表和长度范围计算得出）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_alphabet(const char* alphabet, long long* total_out)</code></td>
      <td align="center">计算可选自定义字母表的槽位容量（<code>NULL</code>/<code>&quot;&quot;</code> 表示默认）；返回 <code>HANDYID_OK</code> 或 <code>HANDYID_ERR_INVALID_ALPHABET</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_options(const char* alphabet, int min_length, int max_length, long long* total_out)</code></td>
      <td align="center">计算可选自定义字母表和长度范围的槽位容量（<code>0</code> 选择默认值）。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_format_version(void)</code></td>
      <td align="center">返回 <code>1</code>。</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_min_length(void)</code> / <code>int handyid_max_length(void)</code></td>
      <td align="center">返回 <code>4</code> / <code>12</code>。</td>
    </tr>
  </tbody>
</table>

推荐输出缓冲区大小：编码至少 `max_length + 1` 字节（默认 4..12 时 13 字节；最大允许
长度 32 时 33 字节；建议 64 字节）；字母表至少 `len(alphabet) + 1` 字节（默认字母表
为 21；94 字符的自定义字母表最多 95 字节——建议 128 字节）。`handyid_normalize` 的
输出最多可与输入等长再加 NUL。

### C 示例

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char code[32];
    char alphabet[64];
    char normalized[32];
    long long slot = 0;
    long long total = 0;

    handyid_encode("42", 1, code, sizeof(code));
    handyid_decode("42", code, &slot);
    handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    handyid_shuffled_alphabet("42", NULL, alphabet, sizeof(alphabet));
    handyid_total_slots_for_alphabet(NULL, &total);
    printf("%s -> %lld (%s), alphabet=%s, total=%lld\n",
           code, slot, normalized, alphabet, total);
    /* code "y4PR" (char[]), slot 1 (long long), normalized "y4PR" (char[]),
       alphabet "n7RehD3arPTFt54fyHjJ" (char[]), total 4311578947360000 (long long) */
    return 0;
}
```

通过 C 使用自定义字母表：

```c
char code[32];
long long hexTotal = 0;
const char* hexAlphabet = "0123456789ABCDEF";
handyid_encode_with_alphabet("42", hexAlphabet, 42, code, sizeof(code));
/* code == "3137" (char[]) */
handyid_total_slots_for_alphabet(hexAlphabet, &hexTotal);
/* hexTotal == 300239975153664 (long long) */
```

通过 C 使用可选功能（`_with_features` 函数接收 JSON 设置字符串；`min_length`/`max_length` 是包含 checksum 的总 ID 长度）：

```c
char featureCode[64];
long long featureSlot = 0;
const char* checksumSettings = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
const char* enhancedSettings = "{\"enhanced\":true}";
handyid_encode_with_features("42", NULL, 0, 0, checksumSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "43Ra" (char[]) */
handyid_encode_with_features("42", NULL, 5, 13, checksumSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "y4PRf" (char[]) */
handyid_encode_with_features("42", NULL, 0, 0, enhancedSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "r4JF" (char[]) */
handyid_decode_with_features("42", NULL, 5, 13, checksumSettings, "y4PRf", &featureSlot);
/* featureSlot == 1 (long long) */
```

短生产者签名布局由 Go API 和 CLI 提供，而不是由这个 C ABI 提供。

针对 C 共享库构建/运行 [`bindings/c/example.c`](c/example.c)（例如使用 CI 产物或本地
`dist/` 构建；请根据平台调整目录）：

```bash
cc bindings/c/example.c -Ibindings/c -Ldist/c/darwin-arm64 -lhandyid \
   -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-example
/tmp/handyid-example
```

其他语言可以通过各平台的 FFI 直接绑定这些函数（例如 Rust 的
`libloading`/`bindgen`、Ruby 的 `dlopen`，或 Python 的 `ctypes`）。例如在 Rust 中：
`extern "C" { fn handyid_encode_with_alphabet(seed: *const c_char, alphabet: *const c_char, slot: i64, out: *mut c_char, out_len: usize) -> c_int; }`。

## Python 绑定

[`bindings/python/handyid.py`](python/handyid.py) 是仅依赖标准库的 `ctypes` 封装。
它通过 `HANDYID_LIBRARY` 或 `dist/c/<os>-<arch>/libhandyid.{dylib,so}` 定位库（会回退
到 `dist/c/` 下的其他预构建目录）。

```python
from handyid import (
    HandyID,
    FeatureGenerator,
    InvalidCodeError,
    InvalidAlphabetError,
    encode,
    decode,
)

code = encode("42", 1)                    # "y4PR" (str)
slot = decode("42", code)                 # 1 (int)

validator = HandyID("42")
result = validator.validate("  y4PR\n", trim=True)
print(result.code, result.slot)           # y4PR 1 (str, int)
print(validator.valid("Hae3"))            # True (bool)
print(validator.alphabet())               # n7RehD3arPTFt54fyHjJ (str)
print(validator.configured_alphabet)      # 3457DFHJPRTaefhjnrty (str)

try:
    validator.decode("579d")
except InvalidCodeError as error:
    print(error)  # invalid identifier code: allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive) (str)

# 可选功能：checksum 和 Enhanced。
checksum_gen = FeatureGenerator("42", checksum=True)
aligned_gen = FeatureGenerator("42", min_length=5, max_length=13, checksum=True)
enhanced_gen = FeatureGenerator("42", enhanced=True)
print(checksum_gen.encode(1))             # 43Ra (str)
print(aligned_gen.encode(1))              # y4PRf (str)
print(enhanced_gen.encode(1))             # r4JF (str)
print(checksum_gen.decode("43Ra"))        # 1 (int)
print(aligned_gen.valid("y4PRf"))         # True (bool)
print(enhanced_gen.decode("r4JF"))        # 1 (int)

# 自定义字母表（容量根据字母表计算）。
hex_alphabet = "0123456789ABCDEF"
hex_validator = HandyID("42", alphabet=hex_alphabet)
hex_code = hex_validator.encode(42)       # "3137" (str)
print(hex_validator.alphabet())           # 46213DCBA87590EF (str)
print(hex_validator.decode(hex_code))     # 42 (int)
print(encode("42", 42, alphabet=hex_alphabet))  # "3137" (str)
print(hex_validator.configured_alphabet)  # 0123456789ABCDEF (str)

try:
    HandyID("42", alphabet="aab")
except InvalidAlphabetError:
    pass
```

`HandyID(seed, alphabet=None)` 不可变且线程安全。`encode`、`decode`、`validate` 和
`valid` 是接受 `alphabet=` 的一次性辅助函数；模块级还提供
`valid(seed, value, trim=False, alphabet=None)`。`validate` 返回命名字段元组
`ValidationResult(code, slot)`，失败时抛出 `InvalidCodeError`，其消息会列出所配置的
字母表以及所配置的长度范围/区分大小写的规则。长度或字符错误抛出 `InvalidCodeError`；非法自定义
字母表抛出 `InvalidAlphabetError`；`InvalidSeedError`、`ExhaustedError` 和
`LibraryError` 覆盖其他失败情况。模块常量 `FORMAT_VERSION`、`MIN_LENGTH`、
`MAX_LENGTH`、`TOTAL_SLOTS` 和 `BASE_ALPHABET` 反映所加载的库（`TOTAL_SLOTS` 是默认
字母表容量 `4311578947360000`）。

导出项：`HandyID`、`ValidationResult`、`FeatureGenerator`、`encode`、`decode`、
`validate`、`valid`、`normalize`、`validate_seed`、`total_slots`、
`generate_plain_seed`、`capacity_for_options`、`encode_with_features`、
`decode_with_features`，常量 `FORMAT_VERSION`、`MIN_LENGTH`、`MAX_LENGTH`、
`TOTAL_SLOTS`、`BASE_ALPHABET`、`CHECKSUM_DEFAULT_VERSION`、`CHECKSUM_WIDTH`，以及
错误类 `HandyIDError`、`LibraryError`、`InvalidSeedError`、`ExhaustedError`、
`InvalidCodeError`、`InvalidAlphabetError`、`InvalidLengthError`、
`ChecksumMismatchError`、`ChecksumNotEnabledError`、`InvalidCharacterError`、
`UnsupportedChecksumBaseError`、`UnsupportedChecksumVersionError`、
`ReadabilityViolationError`、`InvalidReadabilityError`、`ReadabilityCapacityError`，以及
Structured Seed/签名相关错误类。

`generate_plain_seed()` 返回随机的 32 个小写十六进制字符（来自 `secrets.token_hex` 的
16 字节），用于 Basic 命名空间/置换随机化；plain seed 不是密钥，Cryptographic 模式仍需
要 Structured Seed。Python 绑定还提供 `validate_code`、`valid_code`、
`validate_checksum`、`suggest_corrections`、`structure_seed`、`generate_seed`、
`migrate_legacy_seed`、`inspect_seed`、`seed_encode`/`seed_decode`/`seed_validate`、
`seed_keygen`/`seed_sign`/`seed_verify`/`seed_remove_signature` 以及 Ed25519 密钥辅助
函数。
`HandyID(seed, alphabet=None, min_length=None, max_length=None)` 和模块级辅助函数接受
自定义 `alphabet`、`min_length`、`max_length` 选项；
`total_slots(alphabet=None, min_length=None, max_length=None)` 可计算任意配置的容量。
`FeatureGenerator(seed, ..., checksum=False, enhanced=False)` 和
`encode_with_features(...)` 提供 checksum/Enhanced 编码；
`capacity_for_options(...)` 以 Python `int` 返回支持功能的容量。

针对黄金测试向量运行一致性测试（先构建 `dist/`，或让 `HANDYID_LIBRARY` 指向 CI 产物）：

```bash
python3 bindings/python/test_handyid.py
```

C 桥接是无状态的，因此每次 Python 调用都会在 Go 中重新推导种子状态（约一微秒）。
`HandyID` 对象不可变，可在线程间安全共享。

## JavaScript / TypeScript（js/wasm）

[`bindings/js/handyid.mjs`](js/handyid.mjs) 加载 `dist/wasm/handyid-js.wasm`（以及
`wasm_exec.js`），并提供异步加载器，返回同步 API。槽位以十进制字符串跨越边界，并以
`BigInt` 返回，因此大于 `Number.MAX_SAFE_INTEGER` 的 64 位槽位仍然精确。传入整数
`number` 时仅接受最大到 `Number.MAX_SAFE_INTEGER` 的值；更大的值必须使用 `BigInt`
或十进制字符串。

```js
import { loadHandyID, HandyIDError } from "./bindings/js/handyid.mjs";

const handyid = await loadHandyID();
const code = handyid.encode("42", 1);                     // "y4PR" (string)
const slot = handyid.decode("42", code);                  // 1n (bigint)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true } (object)
console.log(handyid.alphabet("42"));                      // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.valid("42", "Hae3"));                 // true (boolean)
console.log(handyid.normalize(" 57DF\n"));                // "57DF" (string)
const plainSeed = handyid.generatePlainSeed();            // 32 个小写十六进制字符 (string)，随机，不是密钥

// 可选功能：checksum 和 Enhanced。
const checksumCode = handyid.encodeWithFeatures(
  "42",
  1,
  undefined,
  { checksum: true },
);                                                        // "43Ra" (string)
const alignedOptions = { checksum: true, minLength: 5, maxLength: 13 };
const alignedCode = handyid.encodeWithFeatures("42", 1, undefined, alignedOptions); // "y4PRf" (string)
const enhancedCode = handyid.encodeWithFeatures(
  "42",
  1,
  undefined,
  { enhanced: true },
);                                                        // "r4JF" (string)
console.log(handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true })); // 1n (bigint)
console.log(handyid.decodeWithFeatures("42", alignedCode, undefined, alignedOptions)); // 1n (bigint)
console.log(handyid.decodeWithFeatures("42", enhancedCode, undefined, { enhanced: true })); // 1n (bigint)
console.log(handyid.validCode("r4JF", undefined, { enhanced: true })); // true (boolean)

// 自定义字母表：可选的 alphabet 参数或选项。
const hexAlphabet = "0123456789ABCDEF";
const hexCode = handyid.encode("42", 42, hexAlphabet);    // "3137" (string)
console.log(handyid.decode("42", hexCode, hexAlphabet));  // 42n (bigint)
console.log(handyid.valid("42", hexCode, { alphabet: hexAlphabet })); // true (boolean)
console.log(handyid.alphabet("42", hexAlphabet));         // "46213DCBA87590EF" (string)

// 大于 Number.MAX_SAFE_INTEGER 的槽位保持精确。
const lastSlot = 4311578947360000n;
console.log(handyid.encode("42", lastSlot));              // "TtaTfDy5eejP" (string)

try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.code, error.message);
  // error.code (string): "invalid_code"
  // error.message (string): handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
}
```

JS 封装支持基础、checksum 和 Enhanced 布局。4 字符生产者签名标签布局（`y4PRT3TD`、
`y4PRfT3TD`、`y4PRT3TDf`）由 Go API 和 CLI 提供，而不是由 JS 封装提供（它没有生产者
签名标签 API）。参见上方的[短 ID 布局](#短-id-布局)表。

API：

- `loadHandyID(options?)` —— 加载模块；返回按 ES 模块实例缓存的冻结对象。
  Node.js 默认查找 `dist/wasm/`（或捆绑文件），支持 `options.wasmURL`/`options.wasmExecURL`
  覆盖；浏览器必须传入 `options.wasmBytes`（`handyid-js.wasm` 的 `ArrayBuffer` 或视图）。
- `constants` —— `{ formatVersion: 1, minLength: 4, maxLength: 12, totalSlots: 4311578947360000, baseAlphabet: "3457DFHJPRTaefhjnrty", checksumDefaultVersion: 1, checksumWidth: 1 }`（`totalSlots` 是 `bigint`；其他值为 `number`/`string`）。
- `encode(seed, slot, alphabet?)`、`decode(seed, code, alphabet?)`、
  `alphabet(seed, alphabet?)`、`normalize(input)`。
- `validate(seed, input, { trim = false, alphabet } = {})` 返回
  `{ code, slot: bigint, valid: true }`；`valid(seed, input, { trim = false, alphabet } = {})`
  返回布尔值（`invalid_code` 时返回 `false`）。
- 功能辅助函数：`encodeWithFeatures(seed, slot, alphabet, options)`、
  `decodeWithFeatures(seed, code, alphabet, options)`、
  `alphabetWithFeatures(seed, alphabet, options)`、`validateCode(code, alphabet, options)` /
  `validCode(code, alphabet, options)`，以及 `capacityForOptions(alphabet, options)`
  （返回 `bigint`）。可选参数包括 `checksum`、`readability`、`enhanced`、
  `cryptographic`、`minLength`、`maxLength`、`maxConsecutiveSame`、`maxOccurrences`、
  `forbiddenPatterns` 和 `checkChecksumBoundary`。
- `generatePlainSeed()` —— 同步执行；通过 `globalThis.crypto.getRandomValues(16)` 从
  16 个随机字节返回 32 个小写十六进制字符。它是用于 Basic 命名空间随机化的 plain seed，
  **不是**密钥，也不能用于 Cryptographic 模式（该模式要求 Structured Seed）；缺少
  `crypto` 实现时抛出 `code` 为 `runtime_error` 的 `HandyIDError`。
- Structured Seed 辅助函数 `seedEncode(seed, slot)` / `seedDecode(seed, code)` 只接受
  Structured Seed；传入 legacy seed 会抛出 `code` 为 `invalid_structured_seed` 的
  `HandyIDError`。相反，`encodeWithFeatures(..., { cryptographic: true })` 传入 legacy
  seed 会抛出 `cryptographic_seed_required`。
- 出错时抛出 `HandyIDError`，其 `code` 为 `invalid_seed`、`invalid_alphabet`、
  `exhausted`、`invalid_code`、`invalid_slot`、`internal` 或 `runtime_error`；
  `error.message` 包含 Go 错误文本，其中包括详细的非法编码消息和允许的字母表。

**无依赖轻量校验器（`handyid/validate`）。** 包还导出一个独立子路径，可同步校验编码，
无需加载 WASM：

```js
import {
  validateCode,
  validCode,
  validateCodeNormalized,
  validCodeNormalized,
  validateEnhancedCode,
  validEnhancedCode,
  validateEnhancedCodeNormalized,
  validEnhancedCodeNormalized,
  normalizeCode,
  ValidationError,
  ALPHABET,
  CHECKSUM_VERSION,
  MIN_LENGTH,
  MAX_LENGTH,
  ENHANCED_MIN_LENGTH,
  ENHANCED_MAX_LENGTH,
  BASIC_MIN_LENGTH,
  BASIC_MAX_LENGTH,
} from "handyid/validate";

const okBasic = validCode("y4PR");                 // true (boolean)
const okEnhanced = validEnhancedCode("r4JF");      // true (boolean)
const badEnhanced = validEnhancedCode("3337");     // false (boolean)
const okTrimmed = validEnhancedCodeNormalized(" r4JF "); // true (boolean)
const badRaw = validEnhancedCode(" r4JF ");        // false (boolean)；validEnhancedCode 不裁剪空白
const aligned = validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 });
// { valid: true, code: "y4PRf", data: "y4PR", checksum: "f", checksumOk: true,
//   readabilityOk: true, length: 5, dataLength: 4, checksumVersion: 1 } (object)
const normalized = normalizeCode(" y4PR ");        // "y4PR" (string)
// ALPHABET === "3457DFHJPRTaefhjnrty" (string)；CHECKSUM_VERSION === 1 (number)
// MIN_LENGTH === BASIC_MIN_LENGTH === 4 (number)；MAX_LENGTH === BASIC_MAX_LENGTH === 12 (number)
// ENHANCED_MIN_LENGTH === 4 (number)；ENHANCED_MAX_LENGTH === 16 (number)
```

`handyid/validate` 是纯同步 ESM，不依赖 WASM 或其他包。它只支持默认 base-20 字母表，覆盖
Basic、checksum v1、可读性连续重复规则（`maxConsecutiveSame`；默认 2，0 选择 2，1 禁止
相邻相同字符）、Enhanced（checksum v1 + 不允许相邻相同字符，默认总长度 4–16）以及自定义
`minLength`/`maxLength`。不支持的选项会抛出 `code: "unsupported_lite_option"` 的
`ValidationError`：自定义字母表、Cryptographic 模式、producer 签名、
`maxTotalOccurrencesPerCharacter > 0`、非空 `forbiddenPatterns` 以及
`checkChecksumBoundary`。`validateCode` 返回与主导出相同的结果形状，并在编码无效时抛出
`ValidationError`（`code` 值包括 `invalid_length`、`invalid_character`、
`checksum_mismatch`、`readability_violation`）；`validCode` 只在编码校验失败时返回
`false`（配置错误与不支持的选项仍会抛出异常）。

导出的常量为 `ALPHABET`、`CHECKSUM_VERSION`（1）、`MIN_LENGTH`（4）、`MAX_LENGTH`（12）、
`BASIC_MIN_LENGTH`（4）、`BASIC_MAX_LENGTH`（12）、`ENHANCED_MIN_LENGTH`（4）与
`ENHANCED_MAX_LENGTH`（16）。归一化辅助函数
`validateCodeNormalized(code, options?)`、`validCodeNormalized(code, options?)`、
`validateEnhancedCodeNormalized(code)` 与 `validEnhancedCodeNormalized(code)` 会先用
`normalizeCode` 去除首尾空白（保留大小写）再校验；非归一化版本
`validateCode`/`validCode` 与 `validateEnhancedCode`/`validEnhancedCode` 不裁剪空白。
`validCode`、`validEnhancedCode` 与归一化 `valid*` 函数对非字符串输入（`null`、
`undefined`、数字、对象等）返回 `false` 而不是抛出异常；`validateCode`/
`validateEnhancedCode` 与 `normalizeCode` 对非字符串仍抛出 `TypeError`。
`ValidationError` 新增 `characterRune`（出错字节位置处的 Unicode 解码 rune，例如
`"éabc"` 报告 position `1`、character `"Ã"`、characterRune `"é"`，`"3337"` 报告
position `2`、character `"3"`）、`minLength`、`maxLength`（所有编码校验错误都会提供）
以及 `checksumVersion`（checksum 错误提供）；原有原始字节 `character` 字段保留，且所有
字段同样存在于冻结的 `.details` 对象中。注意裁剪语义差异：`normalizeCode` 遵循 Go
`strings.TrimSpace`（会裁剪 U+0085，不裁剪 U+FEFF），而 JavaScript
`String.prototype.trim()` 会裁剪 U+FEFF，不裁剪 U+0085。

最小 ESM/浏览器示例及适用于任意前端值的封装：

```js
import { ALPHABET, normalizeCode, validEnhancedCode } from "handyid/validate";

const isValidUNID = (value) =>
  validEnhancedCode(typeof value === "string" ? value : String(value ?? ""));
// 或者先裁剪：validEnhancedCodeNormalized(String(value ?? ""))
```

运行时说明：

- **Node.js：** 封装动态导入 `wasm_exec.js`，并使用 `node:fs/promises` 读取 wasm
  文件；没有 npm 依赖。
- **浏览器：** 封装不会发起网络请求。用你应用的资源管线（或自己请求）加载
  `handyid-js.wasm`，并传入字节：`await loadHandyID({ wasmBytes })`。可以用
  `<script>` 标签预加载 `wasm_exec.js`，也可以让封装从包内导入，或传入
  `wasmExecURL`。每个 ES 模块实例只缓存一个已初始化实例。
- **TypeScript：** `bindings/js/handyid.d.ts` 提供类型声明（已包含在 npm 包布局中）。
- **最小权限：** JS 封装不发起网络请求，Python 加载器避免 `platform`/shell 风格探测，
  C# 加载器避免反射/动态原生库解析，从而减小漏洞面并避免依赖扫描器的能力告警。
  详见 `SECURITY.md`。

运行一致性测试：

```bash
node bindings/js/test_handyid.mjs
node bindings/js/test_validate_lite.mjs
```

更简短的 JavaScript 专用指南参见
[`bindings/js/README.zh-CN.md`](js/README.zh-CN.md)。

## TypeScript 与 npm 包

[`bindings/js/package.json`](js/package.json) 描述了一个名为 `handyid` 的 ESM 包，
版本为 `1.0.9`，带 `handyid.d.ts` 类型且无 npm 依赖：

```json
{
  "name": "handyid",
  "version": "1.0.9",
  "type": "module",
  "main": "./handyid.mjs",
  "types": "./handyid.d.ts",
  "exports": {
    ".": { "types": "./handyid.d.ts", "import": "./handyid.mjs", "default": "./handyid.mjs" },
    "./validate": {
      "types": "./handyid-validate.d.ts",
      "import": "./handyid-validate.mjs",
      "default": "./handyid-validate.mjs"
    }
  },
  "files": [
    "handyid.mjs",
    "handyid.d.ts",
    "handyid-validate.mjs",
    "handyid-validate.d.ts",
    "README.md",
    "README.zh-CN.md"
  ],
  "engines": { "node": ">=18" }
}
```

```ts
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code: string = handyid.encode("42", 1);            // "y4PR" (string)
const slot: bigint = handyid.decode("42", code);         // 1n (bigint)
const alphabet: string = handyid.alphabet("42");         // "n7RehD3arPTFt54fyHjJ" (string)
const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // { code: "y4PR", slot: 1n, valid: true } (object)
const ok: boolean = handyid.valid("42", "Hae3");         // true (boolean)
```

仓库中的 `bindings/js/package.json` 描述源码包的元数据；`scripts/package-js.sh` 会
暂存发布用的 npm tarball，并将 `handyid-js.wasm` 和 `wasm_exec.js` 与 `handyid.mjs`
捆绑在一起（封装优先解析捆绑文件，在仓库内则回退到 `../../dist/wasm/`）。你也可以
在浏览器中需显式传入 wasm 字节 `wasmBytes`（可选 `wasmExecURL`）；Node.js 也可用
`wasmURL`/`wasmExecURL` 覆盖。类型检查：

```bash
npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
node bindings/js/example.ts   # 需要 Node 22.18+ 原生 TypeScript 支持
```

[`bindings/js/example.ts`](js/example.ts) 演示了种子 `42`、辅助函数、最后一个槽位
（`TtaTfDy5eejP`）以及非法编码处理；当工具链可用时，
`scripts/test-bindings.sh` 会同时运行类型检查和该示例。

## Java 绑定

[`bindings/java/src/handyid/HandyID.java`](java/src/handyid/HandyID.java) 使用标准的
`java.lang.foreign`（Foreign Function & Memory）API 调用 C 共享库。需要
**JDK 22+**；运行时加上 `--enable-native-access=ALL-UNNAMED` 可避免原生访问警告。无需
JNA 等第三方依赖。

所有方法都是静态、无状态且线程安全的：每次调用使用独立的受限 arena，且不会在调用结束
后留下原生内存分配。原生库的查找顺序为 `-Dhandyid.library=/path`、
`HANDYID_LIBRARY` 环境变量、`-Dhandyid.root`，或相对于工作目录或类所在位置父目录的
`dist/c/<os>-<arch>/libhandyid.{dylib,so}`（或 `handyid.dll`）。当
`javac --release 22` 可用时，`scripts/build-dist.sh`（以及 CI）会把编译后的类打包为
`dist/java/handyid.jar`；该 jar 在运行时仍需要 C 共享库。

```java
import handyid.HandyID;

String code = HandyID.encode("42", 1);                       // "y4PR" (String)
long slot = HandyID.decode("42", code);                      // 1 (long)
HandyID.ValidationResult result =
        HandyID.validate("42", "  y4PR\n", true);            // code "y4PR" (String), slot 1 (long) (HandyID.ValidationResult)
System.out.println(HandyID.alphabet("42"));                  // n7RehD3arPTFt54fyHjJ (String)
System.out.println(HandyID.valid("42", "Hae3"));             // true (boolean)
System.out.println(HandyID.normalize(" 57DF\n"));            // 57DF (String)

// 可选功能：checksum 和 Enhanced。
String checksumCode = HandyID.encodeWithFeatures(
        "42", 1, null, 0, 0, HandyID.CHECKSUM_SETTINGS);     // "43Ra" (String)
String alignedChecksumCode = HandyID.encodeWithFeatures(
        "42", 1, null, 5, 13, HandyID.CHECKSUM_SETTINGS);    // "y4PRf" (String)
String enhancedCode = HandyID.encodeWithFeatures(
        "42", 1, null, 0, 0, HandyID.ENHANCED_SETTINGS);     // "r4JF" (String)
System.out.println(HandyID.decodeWithFeatures(
        "42", alignedChecksumCode, null, 5, 13, HandyID.CHECKSUM_SETTINGS)); // 1 (long)

// 自定义字母表重载。
String hexAlphabet = "0123456789ABCDEF";
String hexCode = HandyID.encode("42", 42, hexAlphabet);      // "3137" (String)
long hexSlot = HandyID.decode("42", hexCode, hexAlphabet);   // 42 (long)
HandyID.ValidationResult hexChecked =
        HandyID.validate("42", " " + hexCode + " ", true, hexAlphabet);
// code "3137" (String), slot 42 (long) (HandyID.ValidationResult)
boolean hexValid = HandyID.valid("42", hexCode, false, hexAlphabet); // true (boolean)
System.out.println(HandyID.alphabet("42", hexAlphabet));     // 46213DCBA87590EF (String)

// 非法编码：
try {
    HandyID.decode("42", "579d");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_code" (String)
}
// 非法自定义字母表：
try {
    HandyID.encode("42", 1, "aab");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_alphabet" (String)
}
```

API 概览：常量 `FORMAT_VERSION`、`MIN_LENGTH`、`MAX_LENGTH`、`TOTAL_SLOTS`、
`BASE_ALPHABET`；记录 `ValidationResult(String code, long slot)`；异常
`HandyIDException`，带 `errorCode()`（`invalid_seed`、`exhausted`、`invalid_code`、
`invalid_alphabet`、`invalid_length`、`buffer_too_small`、`library_not_found`、
`internal`）；方法通过以下重载接受可选的自定义字母表和长度范围：
`encode(seed, slot[, alphabet[, minLength, maxLength]])`、
`decode(seed, code[, alphabet[, minLength, maxLength]])`、
`validate(seed, input[, trim[, alphabet[, minLength, maxLength]]])`、
`valid(...)`、`alphabet(seed[, customAlphabet[, minLength, maxLength]])`、
`totalSlots(alphabet[, minLength, maxLength])`，以及 `normalize(input)`、
`validateSeed(seed)`、`validCode(code)`。可选功能方法：
`encodeWithFeatures(seed, slot, alphabet, minLength, maxLength, settingsJson)`、
`decodeWithFeatures(seed, code, alphabet, minLength, maxLength, settingsJson)`、
`alphabetWithFeatures(...)`、`validateCodeWithFeatures` / `validCodeWithFeatures`、
`capacityForOptions(...)` 和 `capacityForOptions128(...)`，设置常量
`CHECKSUM_SETTINGS` 和 `ENHANCED_SETTINGS`。只有显式传入时 `trim` 才为 `true`；默认执行
精确校验。非法编码错误会包含所配置的字母表和长度范围，作为面向用户的提示。

运行一致性测试（通过 `scripts/test-bindings.sh`，或在 JDK 22+ 上针对 C 共享库手动
运行）：

```bash
./scripts/test-bindings.sh
# 或者手动：
mkdir -p /tmp/handyid-java
javac --release 22 -d /tmp/handyid-java \
  bindings/java/src/handyid/HandyID.java bindings/java/test/HandyIDTest.java
HANDYID_LIBRARY="$PWD/dist/c/darwin-arm64/libhandyid.dylib" \
  java --enable-native-access=ALL-UNNAMED -cp /tmp/handyid-java handyid.HandyIDTest
```

## C# 绑定

[`bindings/csharp/src/HandyID.cs`](csharp/src/HandyID.cs) 通过 P/Invoke 调用 C 共享库，
支持 **.NET 6+**（`HandyId.csproj` 目标框架为 `net6.0`；测试项目在 .NET 8 上运行）。
静态类 `HandyId.Generator` 上的所有方法都是无状态且线程安全的。P/Invoke 使用标准
平台库查找：将 `libhandyid.{dylib,so}` / `handyid.dll` 放在应用同目录或系统库加载路径
（macOS 的 `DYLD_LIBRARY_PATH`、Linux 的 `LD_LIBRARY_PATH`、Windows 的 `PATH`）。
开发构建可从 `dist/c/<os>-<arch>/` 复制。

```csharp
using HandyId;

string code = Generator.Encode("42", 1);              // "y4PR" (string)
long slot = Generator.Decode("42", code);             // 1 (long)
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true);
// code "y4PR" (string), slot 1 (long) (ValidationResult)
Console.WriteLine(Generator.Alphabet("42"));          // n7RehD3arPTFt54fyHjJ (string)
Console.WriteLine(Generator.Valid("42", "Hae3"));     // True (bool)
Console.WriteLine(Generator.Normalize(" 57DF\n"));    // 57DF (string)
Console.WriteLine(Generator.TotalSlots);              // 4311578947360000 (long)

// 可选功能：checksum 和 Enhanced。
string checksumCode = Generator.EncodeWithFeatures(
    "42", 1, settingsJson: Generator.ChecksumSettings); // "43Ra" (string)
string alignedChecksumCode = Generator.EncodeWithFeatures(
    "42", 1, minLength: 5, maxLength: 13,
    settingsJson: Generator.ChecksumSettings); // "y4PRf" (string)
string enhancedCode = Generator.EncodeWithFeatures(
    "42", 1, settingsJson: Generator.EnhancedSettings); // "r4JF" (string)
Console.WriteLine(Generator.DecodeWithFeatures(
    "42", alignedChecksumCode, minLength: 5, maxLength: 13,
    settingsJson: Generator.ChecksumSettings)); // 1 (long)

// 自定义字母表（末尾可选参数；null 或 "" 选择默认值）。
string hexAlphabet = "0123456789ABCDEF";
string hexCode = Generator.Encode("42", 42, hexAlphabet);       // "3137" (string)
long hexSlot = Generator.Decode("42", hexCode, hexAlphabet);    // 42 (long)
Console.WriteLine(Generator.TotalSlotsForAlphabet(hexAlphabet)); // 300239975153664 (long)
Console.WriteLine(Generator.TotalSlotsForAlphabet("01"));        // 8176 (long)
ValidationResult hexChecked = Generator.Validate(
    "42", " " + hexCode + " ", trim: true, alphabet: hexAlphabet);
// code "3137" (string), slot 42 (long) (ValidationResult)
bool hexValid = Generator.Valid("42", hexCode, alphabet: hexAlphabet); // True (bool)
Console.WriteLine(Generator.Alphabet("42", hexAlphabet));       // 46213DCBA87590EF (string)

try
{
    Generator.Decode("42", "579d");
}
catch (HandyIdException error)
{
    // error.ErrorCode (string): "invalid_code"; 消息中包含允许的字符 (string)。
}

try
{
    Generator.Encode("42", 1, "aab");
}
catch (HandyIdException error)
{
    // error.ErrorCode (string): "invalid_alphabet".
}
```

API 概览：常量 `FormatVersion`、`MinLength`、`MaxLength`、`BaseAlphabet`；
`public static readonly long TotalSlots`，由 `BaseAlphabet` 和长度范围计算得出；
`ValidationResult(string Code, long Slot)`；`HandyIdException` 带 `ErrorCode`
（`invalid_seed`、`exhausted`、`invalid_code`、`invalid_alphabet`、`invalid_length`、
`buffer_too_small`、`library_not_found`、`internal`）；方法
`Encode(seed, slot, string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`Decode(seed, code, string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`Validate(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`Valid(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`Alphabet(seed, string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`TotalSlotsForAlphabet(string? alphabet = null)`、
`TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)`、
`Normalize(input)`、`ValidateSeed(seed)`、`ValidCode(code)`。可选功能方法：
`EncodeWithFeatures` / `DecodeWithFeatures`（接受 `settingsJson` 和总长度范围）、
`AlphabetWithFeatures`、`ValidateCodeWithFeatures` / `ValidCodeWithFeatures`、
`ValidateChecksum`、`CapacityForOptions` 和 `CapacityForOptions128`，设置常量
`ChecksumSettings` 和 `EnhancedSettings`。对于 `invalid_code`，
`HandyIdException` 的消息中包含允许的字母表，与人工转录校验行为一致。

C# 绑定直接从源码构建（`dist/` 中不包含预编译的 .NET 包）；运行时仍需要 C 共享库。
安装 .NET 8 SDK 后可运行其一致性测试（库本身面向 .NET 6+）：

```bash
dotnet build bindings/csharp/tests/HandyId.Tests.csproj -c Release -o /tmp/handyid-csharp
cp dist/c/darwin-arm64/libhandyid.dylib /tmp/handyid-csharp/
dotnet /tmp/handyid-csharp/HandyId.Tests.dll
```

该测试验证黄金测试向量、种子 `42` 示例、`TotalSlotsForAlphabet`、自定义字母表往返、
非法字母表以及并发调用。

## C++ 绑定

[`bindings/cpp/handyid.hpp`](cpp/handyid.hpp) 是围绕 C ABI 的仅头文件 C++17 封装。
它包含 `../c/handyid.h`，并链接共享库。每个操作都接受可选的自定义字母表（空字符串
选择 `kBaseAlphabet`）和可选的 `minLength`/`maxLength`（0 选择默认值 4/12）。

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    handyid::Generator generator("42");
    std::string code = generator.encode(1);              // "y4PR" (std::string)
    std::int64_t slot = generator.decode(code);          // 1 (std::int64_t)
    handyid::ValidationResult checked = generator.validate("  y4PR\n", true);
    // checked.code == "y4PR" (std::string), checked.slot == 1 (std::int64_t)
    std::cout << generator.alphabet() << "\n";           // n7RehD3arPTFt54fyHjJ (std::string)
    std::cout << handyid::totalSlots() << "\n";          // 4311578947360000 (std::int64_t)
    std::cout << handyid::totalSlots("01") << "\n";      // 8176 (std::int64_t)

    // 可选功能：checksum 和 Enhanced。
    const std::string checksumSettings = R"({"checksum":{"enabled":true,"version":1}})";
    const std::string enhancedSettings = R"({"enhanced":true})";
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 0, 0, checksumSettings) << "\n"; // 43Ra (std::string)
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 5, 13, checksumSettings) << "\n"; // y4PRf (std::string)
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 0, 0, enhancedSettings) << "\n"; // r4JF (std::string)
    handyid::FeatureGenerator aligned("42", {}, 5, 13, checksumSettings);
    std::cout << aligned.decode("y4PRf") << "\n";        // 1 (std::int64_t)

    // 自定义字母表构造函数和自由函数。
    const std::string hexAlphabet = "0123456789ABCDEF";
    handyid::Generator hex("42", hexAlphabet);
    std::string hexCode = hex.encode(42);                // "3137" (std::string)
    std::cout << hex.decode(hexCode) << "\n";            // 42 (std::int64_t)
    std::cout << hex.alphabet() << "\n";                 // 46213DCBA87590EF (std::string)
    std::cout << handyid::encode("42", 42, hexAlphabet) << "\n"; // 3137 (std::string)
    std::cout << handyid::alphabet("42", hexAlphabet) << "\n";  // 46213DCBA87590EF (std::string)

    try {
        (void)generator.decode("579d");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_code" (bool); error.what() 列出允许的字母表 (const char*)。
    }
    try {
        handyid::Generator bad("42", "aab");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_alphabet" (bool); error.status() == HANDYID_ERR_INVALID_ALPHABET (bool)。
    }
    return 0;
}
```

API 概览：常量 `kFormatVersion`、`kMinLength`、`kMaxLength`、`kBaseAlphabet`，以及
在编译期由 `kBaseAlphabet` 和长度范围推导的 `kTotalSlots`；`Error`（`status()`、
`code()`、`what()`）；`ValidationResult { code, slot }`；
`Generator(seed, alphabet = {}, minLength = 0, maxLength = 0)`、`seed()`、`alphabet()`、
`encode(slot)`、`decode(code)`、`validate(input, trim = false)`、
`valid(input, trim = false)`；自由函数
`encode(seed, slot, alphabet = {}, minLength = 0, maxLength = 0)`、
`decode(seed, code, alphabet = {}, minLength = 0, maxLength = 0)`、
`validate(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`、
`valid(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`、
`alphabet(seed, customAlphabet = {}, minLength = 0, maxLength = 0)`、
`totalSlots(alphabet = {}, minLength = 0, maxLength = 0)`、`normalize(input)`、
`validateSeed(seed)`、`validCode(code)`。可选功能 API：
`FeatureGenerator(seed, customAlphabet, minLength, maxLength, settingsJson)`
（带 `.encode()`、`.decode()`、`.validate()`、`.valid()`、`.alphabet()`、
`.totalSlots()`）、`encodeWithFeatures`、`decodeWithFeatures`、
`validCodeWithFeatures`、`validateChecksum`、`capacityForOptions`、
`capacityForOptions128` 和 `suggestCorrectionsJson`。自定义字母表在构造 `Generator` 时校验，非法时
抛出 code 为 `invalid_alphabet` 的 `Error`。非法编码错误会列出允许的字符。

构建与测试（与 `scripts/test-bindings.sh` 一致）：

```bash
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/test_vectors.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-test
/tmp/handyid-cpp-test
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/example.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-example
/tmp/handyid-cpp-example
```

`test_vectors.cpp` 加载黄金测试向量，并检查计算出的容量和自定义字母表；
`example.cpp` 演示种子 `42`，并打印编码、槽位和洗牌后的字母表。

## WASI WebAssembly CLI（`wasip1/wasm`）

`dist/wasm/handyid-wasi.wasm` 是针对 WASI preview 1 编译的 CLI，与原生二进制功能
相同。它接受相同的参数（包括 `-alphabet`），并输出相同的 JSON：

```bash
# 使用 wasmtime 等 WASI 运行时：
producer_key=AAECAwQFBgcICQoLDA0ODw
hex_alphabet=0123456789ABCDEF

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1
# -> {"code":"y4PR","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum
# -> {"code":"43Ra","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# -> {"code":"y4PRf","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -enhanced
# -> {"code":"r4JF","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -producer-key "$producer_key"
# -> {"code":"y4PRT3TD","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# -> {"code":"y4PRfT3TD","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# -> {"code":"y4PRT3TDf","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -enhanced -producer-key "$producer_key"
# -> {"code":"r4JFHnh3","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PR
# -> {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code 43Ra -checksum
# -> {"code":"43Ra","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# -> {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code r4JF -enhanced
# -> {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRT3TD -producer-key "$producer_key"
# -> {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# -> {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# -> {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code r4JFHnh3 -enhanced -producer-key "$producer_key"
# -> {"code":"r4JFHnh3","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet "$hex_alphabet"
# -> {"code":"3137","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm seed generate-plain
# -> {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
# 代表性输出：来自 16 个随机字节的 32 个小写十六进制字符；每次调用随机变化

wasmtime dist/wasm/handyid-wasi.wasm seed inspect -seed 42
# -> {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}

last_slot=4311578947360000
wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot "$last_slot"
# -> {"code":"TtaTfDy5eejP","ok":true}

# 使用 node:wasi 的 Node.js 冒烟测试：
node bindings/js/test_wasi.mjs
```

请以 base64url 形式将规范演示生产者密钥传给 `-producer-key`
（`AAECAwQFBgcICQoLDA0ODw`；hex `000102030405060708090a0b0c0d0e0f`；CLI 会优先尝试
base64url，再尝试 hex）。`-min-length`/`-max-length` 统计包含 checksum 的总 ID 长度，
`-producer-signature-placement` 接受 `after_checksum`（默认）或 `before_checksum`。

**校验 producer 签名：** 传入 `-producer-key` 时，`validate` 也会校验 producer 签名 ID。
有效的签名响应包含 `valid`、`code`、`slot`、`slot_text`、`format_version`、`checksum_ok`、
`readability_ok`、`checksum`、`length`、`data_length`、`checksum_version`、`signature_ok`
和 `tag`（若配置来自 Structured Seed，还包含 `structured_seed: true`）；错误密钥、被篡改
的标签或期望签名却无签名的编码会向 stdout 输出 `valid: false` JSON（退出码 1），错误值
为 `id_signature_verification_failed`（或编码错误）；对于已启用签名的 Structured Seed，
缺少密钥会向 stderr 报告 `id_signature_key_required`（退出码 1）。完整且已验证的示例
（包括 Structured 签名种子）见 [CLI 指南](cli/README.zh-CN.md)。

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(wasmtime dist/wasm/handyid-wasi.wasm seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

wasmtime dist/wasm/handyid-wasi.wasm validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# -> {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

wasmtime dist/wasm/handyid-wasi.wasm validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# -> {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# -> {"code":"4fy4nff3","ok":true}
wasmtime dist/wasm/handyid-wasi.wasm validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# -> {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}
```

**Structured Seed：** 使用 `-structured-seed`（或 structured 形状的 `-seed`）时，字母表、
长度范围、功能设置以及 producer 签名布局都已嵌入 Structured Seed。CLI 会把与
Structured Seed 组合的**所有**显式功能/字母表/长度标志都视为用法错误（退出码 `2`）并
拒绝：`-seed`、`-alphabet`、`-min-length`、`-max-length`、`-checksum`、
`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、
`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、
`-check-checksum-boundary`、`-candidate-correction`、`-profile-file`、`-key-id`、
`-producer-signature-length` 和 `-producer-signature-placement`。确切的错误消息为
`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`；
对于 structured 形状的 `-seed`，则为
`a structured -seed cannot be combined with explicit feature/alphabet/length flags`。
`-producer-key` 与签名验证策略标志（`-signature-public-key`、
`-allow-unverified-signature`）仍然允许。`encode`、`decode` 与 `validate` 的预检会在标志
依赖检查之前判断此冲突，因此单独带 `-checksum-version`、`-producer-signature-length` 或
`-producer-signature-placement` 搭配 Structured Seed 时也会报告同一冲突消息。
`suggest-corrections` 没有 `-seed` 标志，使用较短消息
`-structured-seed cannot be combined with explicit feature/alphabet/length flags`（不含
`-seed or`）；在该命令中，缺少 `-checksum` 的 `-checksum-version` 会先报告
`-checksum-version requires -checksum`。在 `encode`/`decode`/`validate` 中，
`-producer-key` 不能与 `-profile-file` 组合（用法错误
`-producer-key is not supported with -profile-file`，退出码 2）；`suggest-corrections`
不拒绝该组合，也不校验 producer 签名。WASI 模块除 WASI preview 1 外没有外部导入。

## 原生 CLI 二进制

每个二进制接受子命令，并在每次调用时输出一个 JSON 对象（`help` 输出用法文本）：

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid suggest-corrections -code CODE [...]
handyid seed generate -seed MASTER [feature flags]
handyid seed generate-plain
handyid seed migrate -seed LEGACY [feature flags]
handyid seed inspect -seed SEED_OR_STRUCTURED [-public-key KEY]
handyid seed keygen
handyid seed sign -seed STRUCTURED -private-key KEY [-key-id ID]
handyid seed verify -seed STRUCTURED [-public-key KEY]
handyid seed remove-signature -seed STRUCTURED
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help
```

示例（规范演示生产者密钥为 base64url `AAECAwQFBgcICQoLDA0ODw`；请始终将该形式传给
`-producer-key`，因为 CLI 会优先尝试 base64url，再尝试 hex）：

```bash
producer_key=AAECAwQFBgcICQoLDA0ODw
hex_alphabet=0123456789ABCDEF

handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid seed generate-plain
# {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
# 代表性输出：来自 16 个随机字节的 32 个小写十六进制字符；每次调用随机变化。

handyid seed inspect -seed 42
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}

handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

handyid encode -seed 42 -slot 1 -producer-key "$producer_key"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# {"code":"y4PRfT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced -producer-key "$producer_key"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code 43Ra -checksum
# {"code":"43Ra","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code r4JF -enhanced
# {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRT3TD -producer-key "$producer_key"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

handyid encode -seed 42 -slot 42 -alphabet "$hex_alphabet"
# {"code":"3137","ok":true}

last_slot=4311578947360000
handyid encode -seed 42 -slot "$last_slot"
# {"code":"TtaTfDy5eejP","ok":true}

handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit status: 1

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

**校验 producer 签名：** `validate` 也能校验 producer 签名 ID，并同时完成解码：传入
`-producer-key`（建议使用 base64url）。有效的签名响应包含 `valid`、`code`、`slot`、
`slot_text`、`format_version`、`checksum_ok`、`readability_ok`、`checksum`、`length`、
`data_length`、`checksum_version`、`signature_ok` 和 `tag`（若配置来自 Structured Seed，
还包含 `structured_seed: true`）。错误密钥、被篡改的标签或期望签名却无签名的编码会向
stdout 输出 `valid: false` JSON（退出码 1），错误值为 `id_signature_verification_failed`
（或编码错误）；对于已启用签名的 Structured Seed，缺少密钥会向 stderr 报告
`id_signature_key_required`（退出码 1）。完整且已验证的示例（包括 Structured 签名种子）
见 [CLI 指南](cli/README.zh-CN.md)。

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(handyid seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

handyid validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

handyid validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

handyid encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# {"code":"4fy4nff3","ok":true}
handyid validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}
```

**Structured Seed：** 使用 `-structured-seed`（或 structured 形状的 `-seed`）时，字母表、
长度范围、功能设置以及 producer 签名布局都已嵌入 Structured Seed。CLI 会把与
Structured Seed 组合的**所有**显式功能/字母表/长度标志都视为用法错误（退出码 `2`）并
拒绝：`-seed`、`-alphabet`、`-min-length`、`-max-length`、`-checksum`、
`-checksum-version`、`-enhanced`、`-cryptographic`、`-readability`、
`-max-consecutive-same`、`-max-occurrences`、`-forbidden-pattern`、
`-check-checksum-boundary`、`-candidate-correction`、`-profile-file`、`-key-id`、
`-producer-signature-length` 和 `-producer-signature-placement`。确切的错误消息为
`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`；
对于 structured 形状的 `-seed`，则为
`a structured -seed cannot be combined with explicit feature/alphabet/length flags`。
`-producer-key` 与签名验证策略标志（`-signature-public-key`、
`-allow-unverified-signature`）仍然允许。`encode`、`decode` 与 `validate` 的预检会在标志
依赖检查之前判断此冲突，因此单独带 `-checksum-version`、`-producer-signature-length` 或
`-producer-signature-placement` 搭配 Structured Seed 时也会报告同一冲突消息。
`suggest-corrections` 没有 `-seed` 标志，使用较短消息
`-structured-seed cannot be combined with explicit feature/alphabet/length flags`（不含
`-seed or`）；在该命令中，缺少 `-checksum` 的 `-checksum-version` 会先报告
`-checksum-version requires -checksum`。在 `encode`/`decode`/`validate` 中，
`-producer-key` 不能与 `-profile-file` 组合（用法错误
`-producer-key is not supported with -profile-file`，退出码 2）；`suggest-corrections`
不拒绝该组合，也不校验 producer 签名。相同规则同样适用于 WASI 模块。

退出码与错误：

- `0` —— 成功（包括对合法编码执行 `validate`，以及 `version`/`help`）。
- `1` —— 库/校验失败。`validate` 遇到 `invalid_code` 时会向 stdout 输出
  `{"code":"579d","error":"invalid_code","message":"handyid: ...","valid":false}`；其他
  错误向 stderr 输出 `{"ok":false,"error":"...","message":"..."}`。
- `2` —— 用法错误（未知命令、错误的标志、多余的位置参数），向 stderr 输出 JSON。

错误值包括 `invalid_seed`、`invalid_alphabet`、`invalid_length`、`exhausted`、
`invalid_code`、`invalid_character`、`checksum_mismatch`、`checksum_not_enabled`、
`unsupported_checksum_base`、`unsupported_checksum_version`、`readability_violation`、
`invalid_readability`、`readability_capacity`、`invalid_structured_seed`、
`structured_seed_options_conflict`、`cryptographic_seed_required`、`signature_not_enabled`、
`id_signature_key_required`、`id_signature_verification_failed`、
`invalid_id_signature_key`、`invalid_id_signature_length`、
`invalid_id_signature_placement`、`capacity_overflow`、`usage` 和通用兜底 `error`，以及
Structured Seed/profile/Ed25519 辅助命令的 `invalid_master_seed`、
`trusted_public_key_required`、`signature_verification_failed`、`invalid_private_key`、
`invalid_public_key`、`profile_required`、`unknown_key_id`、`invalid_profile` 等。
`decode` 和 `validate` 同时输出 `slot`（JSON 数字）和 `slot_text`（十进制
字符串）。对于大于 `2^53` 的槽位，JavaScript 调用方应使用 `slot_text`；JSON 数字则
方便 Go、Python、shell 和 `jq` 用户使用。`version` 输出 `name`、`format_version`、
`go_version` 和 `build_version`。

## 验证全部内容

```bash
go test -race -cover ./...
./scripts/build-dist.sh
./scripts/test-bindings.sh
```

`scripts/test-bindings.sh` 使用 `dist/c/<os>-<arch>/` 中宿主 C 共享库运行可用的测试
（先通过 `scripts/build-dist.sh` 生成 `dist/`，或从 CI 准备宿主产物）：

- Python 一致性测试（`python3 bindings/python/test_handyid.py`）；
- JavaScript/WASM 一致性测试（`node bindings/js/test_handyid.mjs`）与轻量校验器测试
  （`node bindings/js/test_validate_lite.mjs`）；
- WASI CLI 冒烟测试（`node bindings/js/test_wasi.mjs`）；
- TypeScript 类型检查（`npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json`）
  以及 `node bindings/js/example.ts`（直接执行 TypeScript 需要 Node 22.18+）；
- C 示例（`bindings/c/example.c`）；
- C++ 向量测试与示例（`bindings/cpp/test_vectors.cpp`、
  `bindings/cpp/example.cpp`）；
- Java 测试（`bindings/java/test/HandyIDTest.java`，JDK 22+）；
- C# 测试（`bindings/csharp/tests/HandyId.Tests.csproj`，.NET 8 SDK）。

任何失败的测试都会以非零状态退出。每个黄金向量一致性
测试都会加载同一份
[`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json)（其中 64 位槽位
为十进制字符串，以避免 JavaScript 精度损失），因此任何语言出现不匹配都会违反冻结的
格式 v1 约定。Enhanced 固定种子向量（种子 `42`、`handyid-example-a`、`ai18n`）、
Enhanced 各宽度容量以及校验用例（Basic/checksum/Enhanced 合法与非法及错误类型）记录在
[`testdata/format_v1_feature_vectors.json`](../testdata/format_v1_feature_vectors.json)；
这些数据由 Go 功能向量测试使用，JS 轻量校验器以内嵌的同一份冻结 checksum v1 表实现对应的
校验规则（并非所有绑定都加载该功能向量文件）。

## 关于重新构建与发布的说明

- 产物由 `scripts/build-dist.sh` 从本仓库的 Go 源码构建，并由 GitHub Actions 发布；
  仓库是唯一事实来源。`dist/` 已被 gitignore，本地构建的二进制不会提交或随发布分发。
- `.github/workflows/ci.yml` 在 Linux 上运行 Go vet/测试、短时模糊测试、构建分发产物
  以及完整的跨语言绑定测试套件（Python、JavaScript/WASI、TypeScript、C、C++、Java、
  C#），并运行覆盖 Go 1.18 到 Go 1.27 每个次版本及最新稳定版的 Go 兼容性矩阵。
- `.github/workflows/release.yml` 在 `v*` 标签（或手动触发；`dry_run: true` 只运行
  测试和构建而不发布）时运行。它会运行 Go 测试、竞态测试、模糊测试以及跨语言绑定
  测试，然后将 GitHub Release 产物发布为**按语言/平台清晰命名的 zip 包**：
  - `handyid-cli-<version>-<os>-<arch>.zip`（二进制 + 中英文 README；darwin/linux/windows × amd64/arm64）
  - `handyid-c-<version>-<os>-<arch>.zip`（共享库 + 头文件 + 中英文 README；Linux
    amd64/arm64、macOS arm64/amd64、Windows amd64）
  - `handyid-cpp-<version>.zip`（C++ 头文件封装 + C 头文件 + 示例 + 中英文 README）
  - `handyid-csharp-<version>.zip`（C# 源码 + 测试 + 中英文 README）
  - `handyid-python-<version>-<wheel-platform>.zip`（包含 `.whl` + 中英文 README）
  - `handyid-java-<version>.zip`（包含 `handyid.jar` + 中英文 README）
  - `handyid-js-wasm-<version>.zip`（可 npm 安装的 JS/TS/WASM 包）
  - `handyid-wasi-<version>.zip`（包含 WASI 模块 + 中英文 README）
  - `handyid-npm-<version>.zip`（包含 npm tarball）
  - 以及 `SHA256SUMS` 和 `BUILD-INFO.txt`。
  自动发布到 PyPI/npm 使用原始 `.whl` wheel 和 npm 包/tarball（原生包格式要求），而
  不是发布 zip 包；npm 发布需要配置 `NPM_TOKEN`，PyPI 发布优先使用 `PYPI_API_TOKEN`，
  未设置时回退到 PyPI Trusted Publisher（OIDC）。
- 本地构建允许用于开发/测试，但提交前必须清理 `dist/` 及其他生成产物。
- 如需支持新平台，可将目标加入 `CLI_TARGETS`（纯 Go），或在该平台上用
  `CGO_ENABLED=1 go build -buildmode=c-shared -o ... ./cmd/cshared` 构建 C 共享库。
- 只有在 `javac --release 22` 可用时才会构建 Java jar；C# 由使用方的 .NET SDK 从源码
  构建。两者在运行时仍需要对应的 C 共享库。

