[English](README.md) | 简体中文

# handyID 跨语言绑定与产物

`handyid` 是一套便于人工识别的确定性标识符系统——为人类而非仅为机器设计的标识符。
权威实现是仓库根目录下零依赖的 Go 包。本目录中的所有绑定都消费由同一份 Go 源码生成
的产物，因此每种语言共享同一套冻结的格式 v1 行为，并都经过
[`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json) 验证。

各语言指南：[C](c/README.zh-CN.md)、[C++](cpp/README.zh-CN.md)、
[Python](python/README.zh-CN.md)、[JavaScript/TypeScript](js/README.zh-CN.md)、
[Java](java/README.zh-CN.md)、[C#](csharp/README.zh-CN.md)、
[CLI](cli/README.zh-CN.md)、[WASI](wasi/README.zh-CN.md)。英文版：
[English overview](README.md)。

**设计理念。** 物联网设备开局配置、农场记录、外卖柜台，以及户外配送、巡检和维修工作，
往往仍然依赖人工手写标识符。`handyid` 的存在就是为了降低这些环节中人工转录错误的
概率：编码简短、使用不含易混淆字形且区分大小写的字母表、将顺序槽位打散分布（在默认
功能集下这主要是视觉辅助，并非安全保证；需要密钥化不可预测性时请开启 Cryptographic
模式），并且无需数据库即可确定性地映射回槽位。非法编码错误会列出允许的字母表，作为
手工录入时的核对手段，让看错的字形或错误的大小写更容易被发现。

所有示例均使用文档中的种子 `"42"`：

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
      <td align="center"><code>encode(&quot;42&quot;, 4311578947360000)</code></td>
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
`TotalSlots = 4311578947360000`（`sum(20^4..20^12)`）。默认的 `TotalSlots` 由
`BaseAlphabet` 和长度范围通过遍历长度区间推导得出（没有手工维护的总数或各宽度常量
列表），自定义字母表的容量也由同一循环计算。格式合法的示例请使用 `57DF`（字母表中
包含数字 `3`、`4`、`5`、`7`；不包含 `9`）。非法示例为 `57dF` 或 `579d`。

自定义字母表只替换字符集；容量变为 `sum(base^MinLength..base^MaxLength)`，且必须能
放入 `int64`（最大基数 37；基数 38 会返回 `invalid_alphabet`）。空字母表或 `NULL`
会选择 `BaseAlphabet`。种子与自定义字母表同属部署格式，必须一起持久化。关于人工
转录错误的动机、错误种子警告以及三层校验的说明，参见根目录
[README](../README.zh-CN.md) 和 [DESIGN](../DESIGN.md)。

**非法编码错误是一种人工转录校验。** 默认字母表排除了易混淆字形（`0/O/o`、
`1/I/i/L/l`、`2/Z/z`、`6/G/b`、`8/B`、`9/g`、`S/s`、`U/u`、`V/v` 以及 `K/k`
字母对），并且区分大小写。Go 和 WASM/JS 绑定会报告原因、出错字符/位置、允许的
字母表、长度范围以及 `case-sensitive` 提示。只接收状态码的 C ABI 封装会在其
`invalid_code` 消息中包含允许的字母表（或将其暴露出来作为提示）。对于手工录入而言，
这是可用性行为，而不是安全控制。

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
      <td align="center"><code>bindings/js/package.json</code> + <code>handyid.mjs</code> + <code>handyid.d.ts</code> + <code>README.md</code> + <code>README.zh-CN.md</code>；<code>scripts/package-js.sh</code> 暂存发布 tarball，并捆绑 <code>handyid-js.wasm</code> + <code>wasm_exec.js</code></td>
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
Go（`TotalSlots` 由 `BaseAlphabet` 和长度范围推导，另有 `CapacityForAlphabet`）、
Python（`TOTAL_SLOTS` 在导入时从原生核心读取）、C++（`kTotalSlots` 在编译期推导，
另有 `totalSlots`）以及 C#（`TotalSlots` 计算得出，另有 `TotalSlotsForAlphabet`）。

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
  </tbody>
</table>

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
      <td align="center">若种子包含非空白字符则返回 <code>1</code>，否则返回 <code>0</code>。</td>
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
    /* y4PR -> 1 (y4PR), alphabet=n7RehD3arPTFt54fyHjJ, total=4311578947360000 */
    return 0;
}
```

通过 C 使用自定义字母表：

```c
char code[32];
long long hexTotal = 0;
handyid_encode_with_alphabet("42", "0123456789ABCDEF", 42, code, sizeof(code));
/* code == "3137" */
handyid_total_slots_for_alphabet("0123456789ABCDEF", &hexTotal);
/* hexTotal == 300239975153664 */
```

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
from handyid import HandyID, InvalidCodeError, InvalidAlphabetError, encode, decode

code = encode("42", 1)                    # "y4PR"
slot = decode("42", code)                 # 1

validator = HandyID("42")
result = validator.validate("  y4PR\n", trim=True)
print(result.code, result.slot)           # y4PR 1
print(validator.valid("Hae3"))            # True
print(validator.alphabet())               # n7RehD3arPTFt54fyHjJ
print(validator.configured_alphabet)      # 3457DFHJPRTaefhjnrty

try:
    validator.decode("579d")
except InvalidCodeError as error:
    print(error)  # invalid identifier code: allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)

# 自定义字母表（容量根据字母表计算）。
hex_validator = HandyID("42", alphabet="0123456789ABCDEF")
hex_code = hex_validator.encode(42)       # "3137"
print(hex_validator.alphabet())           # 46213DCBA87590EF
print(hex_validator.decode(hex_code))     # 42
print(encode("42", 42, alphabet="0123456789ABCDEF"))  # "3137"
print(hex_validator.configured_alphabet)  # 0123456789ABCDEF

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

导出项：`HandyID`、`ValidationResult`、`encode`、`decode`、`validate`、`valid`、
`normalize`、`validate_seed`、`total_slots`，常量 `FORMAT_VERSION`、`MIN_LENGTH`、
`MAX_LENGTH`、`TOTAL_SLOTS`、`BASE_ALPHABET`，以及错误类 `HandyIDError`、
`LibraryError`、`InvalidSeedError`、`ExhaustedError`、`InvalidCodeError`、
`InvalidAlphabetError`、`InvalidLengthError`。
`HandyID(seed, alphabet=None, min_length=None, max_length=None)` 和模块级辅助函数接受
自定义 `alphabet`、`min_length`、`max_length` 选项；
`total_slots(alphabet=None, min_length=None, max_length=None)` 可计算任意配置的容量。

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
const code = handyid.encode("42", 1);                     // "y4PR"
const slot = handyid.decode("42", code);                  // 1n (BigInt)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true }
console.log(handyid.alphabet("42"));                      // n7RehD3arPTFt54fyHjJ
console.log(handyid.valid("42", "Hae3"));                 // true
console.log(handyid.normalize(" 57DF\n"));                // "57DF"

// 自定义字母表：可选的 alphabet 参数或选项。
const hexCode = handyid.encode("42", 42, "0123456789ABCDEF"); // "3137"
console.log(handyid.decode("42", hexCode, "0123456789ABCDEF")); // 42n
console.log(handyid.valid("42", hexCode, { alphabet: "0123456789ABCDEF" })); // true
console.log(handyid.alphabet("42", "0123456789ABCDEF"));  // 46213DCBA87590EF

// 大于 Number.MAX_SAFE_INTEGER 的槽位保持精确。
console.log(handyid.encode("42", 4311578947360000n));     // "TtaTfDy5eejP"

try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.code, error.message);
  // invalid_code handyid: invalid identifier code: character '9' at position 3 is not in the alphabet;
  // allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
}
```

API：

- `loadHandyID(options?)` —— 加载模块；返回按 ES 模块实例缓存的冻结对象。
  Node.js 默认查找 `dist/wasm/`（或捆绑文件），支持 `options.wasmURL`/`options.wasmExecURL`
  覆盖；浏览器必须传入 `options.wasmBytes`（`handyid-js.wasm` 的 `ArrayBuffer` 或视图）。
- `constants` —— `{ formatVersion: 1, minLength: 4, maxLength: 12, totalSlots: 4311578947360000n, baseAlphabet: "3457DFHJPRTaefhjnrty" }`。
- `encode(seed, slot, alphabet?)`、`decode(seed, code, alphabet?)`、
  `alphabet(seed, alphabet?)`、`normalize(input)`。
- `validate(seed, input, { trim = false, alphabet } = {})` 返回
  `{ code, slot: bigint, valid: true }`；`valid(seed, input, { trim = false, alphabet } = {})`
  返回布尔值（`invalid_code` 时返回 `false`）。
- 出错时抛出 `HandyIDError`，其 `code` 为 `invalid_seed`、`invalid_alphabet`、
  `exhausted`、`invalid_code`、`invalid_slot`、`internal` 或 `runtime_error`；
  `error.message` 包含 Go 错误文本，其中包括详细的非法编码消息和允许的字母表。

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
```

更简短的 JavaScript 专用指南参见
[`bindings/js/README.zh-CN.md`](js/README.zh-CN.md)。

## TypeScript 与 npm 包

[`bindings/js/package.json`](js/package.json) 描述了一个名为 `handyid` 的 ESM 包，
版本为 `1.0.0`，带 `handyid.d.ts` 类型且无 npm 依赖：

```json
{
  "name": "handyid",
  "version": "1.0.0",
  "type": "module",
  "main": "./handyid.mjs",
  "types": "./handyid.d.ts",
  "exports": {
    ".": { "types": "./handyid.d.ts", "import": "./handyid.mjs", "default": "./handyid.mjs" }
  },
  "files": ["handyid.mjs", "handyid.d.ts", "README.md", "README.zh-CN.md"],
  "engines": { "node": ">=18" }
}
```

```ts
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code: string = handyid.encode("42", 1);            // "y4PR"
const slot: bigint = handyid.decode("42", code);         // 1n
const alphabet: string = handyid.alphabet("42");         // n7RehD3arPTFt54fyHjJ
const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // code y4PR, slot 1n
const ok: boolean = handyid.valid("42", "Hae3");         // true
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

String code = HandyID.encode("42", 1);                       // "y4PR"
long slot = HandyID.decode("42", code);                      // 1
HandyID.ValidationResult result =
        HandyID.validate("42", "  y4PR\n", true);            // ("y4PR", 1)
System.out.println(HandyID.alphabet("42"));                  // n7RehD3arPTFt54fyHjJ
System.out.println(HandyID.valid("42", "Hae3"));             // true
System.out.println(HandyID.normalize(" 57DF\n"));            // 57DF

// 自定义字母表重载。
String hexCode = HandyID.encode("42", 42, "0123456789ABCDEF"); // "3137"
long hexSlot = HandyID.decode("42", hexCode, "0123456789ABCDEF"); // 42
HandyID.ValidationResult hexChecked =
        HandyID.validate("42", " " + hexCode + " ", true, "0123456789ABCDEF");
boolean hexValid = HandyID.valid("42", hexCode, false, "0123456789ABCDEF"); // true
System.out.println(HandyID.alphabet("42", "0123456789ABCDEF")); // 46213DCBA87590EF

// 非法编码：
try {
    HandyID.decode("42", "579d");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_code"
}
// 非法自定义字母表：
try {
    HandyID.encode("42", 1, "aab");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_alphabet"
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
`validateSeed(seed)`、`validCode(code)`。只有显式传入时 `trim` 才为 `true`；默认执行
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

string code = Generator.Encode("42", 1);              // "y4PR"
long slot = Generator.Decode("42", code);             // 1
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true); // ("y4PR", 1)
Console.WriteLine(Generator.Alphabet("42"));          // n7RehD3arPTFt54fyHjJ
Console.WriteLine(Generator.Valid("42", "Hae3"));     // True
Console.WriteLine(Generator.Normalize(" 57DF\n"));    // 57DF
Console.WriteLine(Generator.TotalSlots);              // 4311578947360000
Console.WriteLine(Generator.TotalSlotsForAlphabet("0123456789ABCDEF")); // 300239975153664
Console.WriteLine(Generator.TotalSlotsForAlphabet("01"));               // 8176

// 自定义字母表（末尾可选参数；null 或 "" 选择默认值）。
string hexCode = Generator.Encode("42", 42, "0123456789ABCDEF");       // "3137"
long hexSlot = Generator.Decode("42", hexCode, "0123456789ABCDEF");   // 42
ValidationResult hexChecked = Generator.Validate(
    "42", " " + hexCode + " ", trim: true, alphabet: "0123456789ABCDEF");
bool hexValid = Generator.Valid("42", hexCode, alphabet: "0123456789ABCDEF"); // True
Console.WriteLine(Generator.Alphabet("42", "0123456789ABCDEF"));      // 46213DCBA87590EF

try
{
    Generator.Decode("42", "579d");
}
catch (HandyIdException error)
{
    // error.ErrorCode == "invalid_code"; 消息中包含允许的字符。
}

try
{
    Generator.Encode("42", 1, "aab");
}
catch (HandyIdException error)
{
    // error.ErrorCode == "invalid_alphabet".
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
`Normalize(input)`、`ValidateSeed(seed)`、`ValidCode(code)`。对于 `invalid_code`，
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
    std::string code = generator.encode(1);              // "y4PR"
    std::int64_t slot = generator.decode(code);          // 1
    handyid::ValidationResult checked = generator.validate("  y4PR\n", true);
    // checked.code == "y4PR", checked.slot == 1
    std::cout << generator.alphabet() << "\n";           // n7RehD3arPTFt54fyHjJ
    std::cout << handyid::totalSlots() << "\n";          // 4311578947360000
    std::cout << handyid::totalSlots("01") << "\n";      // 8176

    // 自定义字母表构造函数和自由函数。
    handyid::Generator hex("42", "0123456789ABCDEF");
    std::string hexCode = hex.encode(42);                // "3137"
    std::cout << hex.decode(hexCode) << "\n";            // 42
    std::cout << hex.alphabet() << "\n";                 // 46213DCBA87590EF
    std::cout << handyid::encode("42", 42, "0123456789ABCDEF") << "\n"; // 3137
    std::cout << handyid::alphabet("42", "0123456789ABCDEF") << "\n";  // 46213DCBA87590EF

    try {
        (void)generator.decode("579d");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_code"; error.what() 列出允许的字母表。
    }
    try {
        handyid::Generator bad("42", "aab");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_alphabet"; error.status() == HANDYID_ERR_INVALID_ALPHABET.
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
`validateSeed(seed)`、`validCode(code)`。自定义字母表在构造 `Generator` 时校验，非法时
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
wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1
# -> {"code":"y4PR","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PR
# -> {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# -> {"code":"3137","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 4311578947360000
# -> {"code":"TtaTfDy5eejP","ok":true}

# 使用 node:wasi 的 Node.js 冒烟测试：
node bindings/js/test_wasi.mjs
```

WASI 模块约 4.8 MB（Go 标准 WASI 运行时）；除 WASI preview 1 外没有外部导入。

## 原生 CLI 二进制

每个二进制接受子命令，并在每次调用时输出一个 JSON 对象（`help` 输出用法文本）：

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help
```

示例：

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 4311578947360000
# {"code":"TtaTfDy5eejP","ok":true}

handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit status: 1

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

退出码与错误：

- `0` —— 成功（包括对合法编码执行 `validate`，以及 `version`/`help`）。
- `1` —— 库/校验失败。`validate` 遇到 `invalid_code` 时会向 stdout 输出
  `{"valid":false,"error":"invalid_code","code":...,"message":...}`；其他错误向 stderr
  输出 `{"ok":false,"error":"...","message":"..."}`。
- `2` —— 用法错误（未知命令、错误的标志、多余的位置参数），向 stderr 输出 JSON。

错误值：`invalid_seed`、`exhausted`、`invalid_code`、`invalid_alphabet`、
`invalid_length`、`usage`、`error`。`decode` 和 `validate` 同时输出 `slot`（JSON 数字）和 `slot_text`（十进制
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
- JavaScript/WASM 一致性测试（`node bindings/js/test_handyid.mjs`）；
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
格式 v1 约定。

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

