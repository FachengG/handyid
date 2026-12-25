[English](README.md) | 简体中文

<h1 align="center">handyid</h1>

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

> 许多标识符本是为机器设计的，却仍然要经过人之手：**现场贴标的物联网（IoT）设备**
> 是主要应用场景，此外还有农田地块与设备、外卖及餐饮配送订单小票、服装标签，以及
> 需要手抄的户外配送、维护和巡检记录等。最终总有人要阅读、书写、口述或重新录入
> 这些 ID。**handyid 致力于减少这些环节中的人工转录错误。**

`handyid` 是一套确定性、可逆的标识符系统——**为人类设计，而不仅仅是为机器设计的
标识符**。编码默认从 4 个字符开始，使用专为清晰书写和口述而挑选的、无易混淆字形的
字母表，并且无需数据库即可还原为原始槽位。字母表和长度范围都只是默认值，你可以自行
定制。

<table align="center">
  <thead>
    <tr>
      <th align="center">顺序计数器</th>
      <th align="center">随机大小写可能出现的例子</th>
      <th align="center">handyid（种子 42）</th>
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
默认的 handyid 字母表经过挑选，确保这些**永远不会出现**。

## 为什么选择 handyid

- **简短**——默认 4 个字符，只有在某个长度段用满后才会增长。
- **无歧义**——默认的 20 字符字母表排除了易混淆字形和容易混淆的大小写字母对。
- **看似随机，但只是副作用**——避免顺序计数器带来的视觉疲劳；它并不用于安全或混淆
  目的。
- **确定且可逆**——相同的种子 + 槽位始终得到相同的编码；解码无需数据库即可还原
  槽位。
- **无冲突**——每个宽度段内都是数学双射，无需重试。

其首要目标是降低**人工转录错误率**。当有人手工输入或抄写编码时，非法输入会被拒绝
并列出完整的合法字母表，便于他们发现看错的字符；再结合实体查询即可形成第二道校验。

## 痛点、需求与实践

你抄写过唯一 ID 吗？它们好读吗？是不是太长了？容易抄错/读错？

### 痛点

- **现场手写和转抄的 ID 容易出错。** 顺序计数器和 UUID 难以口述、手写和重新录入。
  易混淆字形（`0/O`、`1/I/l`、`2/Z`、`6/G`、`8/B`、`9/g`）以及大小写字母对
  （`K/k`）在标签、小票和巡检单上极易看错，在光线昏暗、戴手套或恶劣天气下更是如此。
- **错误发生在软件看到之前。** 看错一个字符后得到的编码往往看起来仍然合法；如果
  没有即时反馈，操作员往往要等到包裹、设备或记录对不上时才发现问题。
- **离线与嵌入式环境。** 现场设备、手持终端，以及离线的配送或农场工具无法总是联网
  查询 ID 的含义。
- **多语言技术栈容易产生偏差。** Web、移动端、后端和命令行组件各自重新实现 ID 方案
  时容易不一致，一个组件生成的编码无法被另一个组件校验。

### 需求

- 短编码（初始 4 个字符），使用无易混淆字形、区分大小写的字母表，便于打印、口述和
  安全抄录。
- 无需数据库即可**确定性地精确还原**编码到槽位，并且同一宽度内无冲突。
- 可配置的格式（种子、字母表、长度范围），与存储的 ID 一起持久化，并在所有语言中
  表现一致。
- 校验错误要列出允许的字母表和长度范围，让手工录入错误能被立即发现。
- 不依赖部署环境可能缺少的工具链；核心由 Go 编译而成（原生库、WASM 或静态 CLI）。

### 实践

- **贴标与开局：** 创建记录时用组件专属种子对槽位编码，打印编码，并将槽位、编码、
  种子、字母表和长度范围一起持久化保存。
- **手工录入：** 规范和校验用户输入（`trim`/`-trim`）；输入非法时，从错误信息中展示
  允许的字母表和长度范围，而不是只给出笼统的失败提示。
- **路由与稳定性：** 不同组件（设备、订单、地块、巡检）使用各自独立的稳定种子。
  用错种子的编码不会被拒绝——而是会解码为另一个槽位——因此要谨慎选择种子，且一旦
  存储了 ID 就永远不要更改。
- **跨语言协作：** 服务端生成、标签打印，再用手持终端或浏览器中的另一个绑定校验；
  所有绑定共享同一套冻结的黄金测试向量。

典型的 Go 往返流程：

```go
g := handyid.New("42")              // 组件种子，保持稳定
code, _ := g.EncodeSlot(1)          // "y4PR" —— 打印到标签上
// 之后手工录入时：
v, _ := handyid.NewValidator("42")
normalized, slot, err := v.ValidateInput("  y4PR\n")
if err != nil { // 错误文本会列出允许的字母表和长度范围
	fmt.Println(err)
} else {
	fmt.Println(normalized, slot)   // y4PR 1
}
```

## 安装与快速开始

```bash
go get github.com/FachengG/handyid
```

```go
package main

import (
	"fmt"

	"github.com/FachengG/handyid"
)

func main() {
	g := handyid.New("42")
	code, _ := g.EncodeSlot(1)      // "y4PR"
	slot, _ := g.DecodeSlot("y4PR") // 1
	fmt.Println(code, slot)

	v, _ := handyid.NewValidator("42")
	fmt.Println(v.ValidateInput("  y4PR\n")) // y4PR 1 <nil>
}
```

其他语言可使用预编译库、WebAssembly 或命令行工具——参见
[bindings/README.zh-CN.md](bindings/README.zh-CN.md)。

## 自定义默认值

只有算法和调用方必须提供的种子是固定的；字母表和长度范围都只是默认值：

<table align="center">
  <thead>
    <tr>
      <th align="center">组成部分</th>
      <th align="center">默认值</th>
      <th align="center">修改方式</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">种子</td>
      <td align="center">无（必填）</td>
      <td align="center">由调用方按组件自行选择；一旦持久化就应保持不变</td>
    </tr>
    <tr>
      <td align="center">字母表</td>
      <td align="center"><code>3457DFHJPRTaefhjnrty</code>（20 个字符）</td>
      <td align="center">在<strong>所有</strong>绑定中使用自定义字母表，CLI 使用 <code>-alphabet</code></td>
    </tr>
    <tr>
      <td align="center">长度范围</td>
      <td align="center"><code>4..12</code></td>
      <td align="center">Go 的 <code>Options{MinLength, MaxLength}</code>、CLI 的 <code>-min-length</code>/<code>-max-length</code>，以及各绑定的选项/参数（1..32，int64 安全）</td>
    </tr>
  </tbody>
</table>

容量始终根据所配置的字母表和长度范围计算。种子、字母表和长度范围共同构成部署格式；
应将它们与存储的 ID 一起持久化保存。示例和规则参见
[docs/GO-API.md](docs/GO-API.md#customization-alphabet-and-length-bounds)。

## 语言支持

<table align="center">
  <thead>
    <tr>
      <th align="center">语言 / 运行时</th>
      <th align="center">要求</th>
      <th align="center">分发方式</th>
      <th align="center">指南</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go</td>
      <td align="center">Go 1.18 至 1.27+（CI 中测试每个次版本）</td>
      <td align="center">Go 模块源码</td>
      <td align="center"><a href="docs/GO-API.md">docs/GO-API.md</a></td>
    </tr>
    <tr>
      <td align="center">C / C++</td>
      <td align="center">C 编译器；C++17 封装</td>
      <td align="center">C 共享库 + 头文件；按平台的 zip 包</td>
      <td align="center"><a href="bindings/c/README.zh-CN.md">bindings/c/README.zh-CN.md</a>, <a href="bindings/cpp/README.zh-CN.md">bindings/cpp/README.zh-CN.md</a></td>
    </tr>
    <tr>
      <td align="center">Python</td>
      <td align="center">Python 3.8+</td>
      <td align="center">仅用标准库 <code>ctypes</code> 的绑定；平台 wheel 包</td>
      <td align="center"><a href="bindings/python/README.zh-CN.md">bindings/python/README.zh-CN.md</a></td>
    </tr>
    <tr>
      <td align="center">JavaScript / TypeScript</td>
      <td align="center">Node 18+ 或浏览器</td>
      <td align="center">WASM + ESM 封装 + TypeScript 类型；npm 包</td>
      <td align="center"><a href="bindings/js/README.zh-CN.md">bindings/js/README.zh-CN.md</a></td>
    </tr>
    <tr>
      <td align="center">Java</td>
      <td align="center">JDK 22+（<code>java.lang.foreign</code>）</td>
      <td align="center"><code>handyid.jar</code> + C 共享库</td>
      <td align="center"><a href="bindings/java/README.zh-CN.md">bindings/java/README.zh-CN.md</a></td>
    </tr>
    <tr>
      <td align="center">C#</td>
      <td align="center">.NET 6+</td>
      <td align="center">P/Invoke 源码 + C 共享库</td>
      <td align="center"><a href="bindings/csharp/README.zh-CN.md">bindings/csharp/README.zh-CN.md</a></td>
    </tr>
    <tr>
      <td align="center">CLI / WASI</td>
      <td align="center">原生操作系统或 WASI preview 1</td>
      <td align="center">按平台的二进制文件；WASI 模块</td>
      <td align="center"><a href="bindings/cli/README.zh-CN.md">bindings/cli/README.zh-CN.md</a>, <a href="bindings/wasi/README.zh-CN.md">bindings/wasi/README.zh-CN.md</a></td>
    </tr>
  </tbody>
</table>

### 版本支持策略

每个 handyid 版本支持下列主要语言/运行时版本（并在可用时于 CI 中测试）：

- **Go 1.18 至 1.27+**（CI 中测试每个次版本）
- **Python 3.8+**（为当前各 3.x 版本提供 wheel 包）
- **Node.js 18+**
- **.NET 6+**
- **C++17**
- **Java JDK 22+**（该绑定使用标准 `java.lang.foreign` FFM API；更早的 JDK 不在
  预构建绑定的支持范围内）

低于这些最低版本的运行时未经测试，也不作保证。如果你需要更旧的运行时版本，可以
从源码构建或自行适配绑定——格式和黄金测试向量已在 [DESIGN.md](DESIGN.md) 和
[testdata/format_v1_vectors.json](testdata/format_v1_vectors.json) 中说明。

## 发布

GitHub Actions 会在发布前运行完整测试套件（Go、竞态检测、模糊测试以及所有语言的
绑定）。GitHub Release 的产物按清晰命名的 zip 分组——每种语言/平台一个，例如：

- `handyid-cli-<version>-<os>-<arch>.zip`
- `handyid-c-<version>-<os>-<arch>.zip`
- `handyid-cpp-<version>.zip`
- `handyid-csharp-<version>.zip`
- `handyid-python-<version>-<platform>.zip`（包含 wheel 包）
- `handyid-java-<version>.zip`
- `handyid-js-wasm-<version>.zip`
- `handyid-wasi-<version>.zip`
- `handyid-npm-<version>.zip`（包含 npm tarball）

**Go 库同样自动发布：** 发布工作流创建的 `vX.Y.Z` git 标签就是 Go 模块版本
（`go get github.com/FachengG/handyid@vX.Y.Z`），工作流还会预热 `proxy.golang.org`
以便 pkg.go.dev 收录——Go 发布无需任何密钥。

自动发布到 **PyPI/npm 时使用原始包格式**——PyPI 使用 Python wheel（`.whl`），npm 使用
npm 包/tarball——因为 PyPI 和 npm 要求其原生格式；zip 包仅用于 GitHub Release 下载。
PyPI 发布优先使用 `PYPI_API_TOKEN`，未设置时回退到 PyPI Trusted Publisher（OIDC），
工作流文件名为 `release.yml`；npm 发布使用 `NPM_TOKEN`（工作流始终发布到官方
`https://registry.npmjs.org` 仓库，不受本地 npm 镜像影响）。

## 文档

<table align="center">
  <thead>
    <tr>
      <th align="center">阅读</th>
      <th align="center">内容</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><a href="docs/GO-API.md">docs/GO-API.md</a></td>
      <td align="center">Go API 参考、自定义细节、校验层级、错误种子警告、限制与安全说明</td>
    </tr>
    <tr>
      <td align="center"><a href="DESIGN.md">DESIGN.md</a></td>
      <td align="center">格式 v1 算法、Feistel 构造、证明、溢出审计、人因设计</td>
    </tr>
    <tr>
      <td align="center"><a href="bindings/README.zh-CN.md">bindings/README.zh-CN.md</a></td>
      <td align="center">C ABI、Python、JavaScript/TypeScript、Java、C#、C++、CLI、WASI API 与示例</td>
    </tr>
    <tr>
      <td align="center"><a href="bindings/js/README.zh-CN.md">bindings/js/README.zh-CN.md</a></td>
      <td align="center">JavaScript/TypeScript WASM 包详情</td>
    </tr>
    <tr>
      <td align="center"><a href="SECURITY.md">SECURITY.md</a></td>
      <td align="center">安全模型、漏洞报告与范围</td>
    </tr>
    <tr>
      <td align="center"><a href="CONTRIBUTING.md">CONTRIBUTING.md</a></td>
      <td align="center">开发、测试与贡献规则</td>
    </tr>
    <tr>
      <td align="center"><a href="CHANGELOG.md">CHANGELOG.md</a></td>
      <td align="center">发布历史</td>
    </tr>
    <tr>
      <td align="center"><a href="testdata/format_v1_vectors.json">testdata/format_v1_vectors.json</a></td>
      <td align="center">跨语言冻结黄金测试向量</td>
    </tr>
  </tbody>
</table>

## 许可证

MIT 许可证。参见 [LICENSE](LICENSE)。版权所有 (c) 2026 Facheng Guo。

## 联系方式

由 **Facheng Guo** 创建并维护。

- LinkedIn：[linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 问题反馈与功能请求：[GitHub Issues](https://github.com/FachengG/handyid/issues)
