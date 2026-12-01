# Extension Host 参考手册

本文档汇总 `ext` 独立宿主与嵌入模式的运行方式、插件包结构、Lua Host API、HTTP 路由、生命周期和存储约定。产品概览见 [README](../README.md)。

## 构建

```sh
GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/ext ./cmd/ext
```

或：

```sh
make build
```

`make build` 通过 `-ldflags` 注入版本、提交和构建时间，`ext version` 与 `ext --version` 输出构建信息。

## 快速开始

```sh
make examples
./bin/ext --data-dir ./ext-data
```

打开 <http://127.0.0.1:5001/host/>，安装 `dist/com.example.hello-0.1.0.zip`，然后点击「启用」。插件页面会通过原生 `fetch` 调用 Lua，通过 WebSocket 接收事件，并把访问次数写入自己的 SQLite。

也可以直接运行源码目录或 ZIP：

```sh
./bin/ext run ./examples/hello --data-dir ./ext-data
./bin/ext run ./dist/com.example.hello-0.1.0.zip --data-dir ./ext-data
```

`run` 会安装、启用并启动指定插件，然后提供管理页。若同一 ID 已安装，会先卸载再重新安装：业务数据默认保留，插件配置恢复为 Manifest 默认值。

## 开发宿主

在仓库根目录运行 `make dev`，启动宿主后端及内嵌的管理前端，然后访问 <http://127.0.0.1:5001/host/>。按 Ctrl+C 停止。可通过 `make dev DEV_LISTEN=127.0.0.1:5002 DEV_DATA_DIR=./ext-data` 调整监听地址和数据目录。

管理前端由 Go 嵌入，没有独立的前端开发服务器；修改 Go 或 `web/` 文件后需要重启 `make dev`，再刷新浏览器。

## 开发一个插件

安装已发布版本时，将下面的 `<版本标签>` 换成包含这些命令的标签。开发当前源码时，可在本仓库运行 `GOWORK=off CGO_ENABLED=0 go install ./cmd/ext`。确保 Go 的二进制安装目录在 `PATH` 中。

```sh
CGO_ENABLED=0 go install github.com/EziosWJ/Extension-Host/cmd/ext@<版本标签>
```

```sh
ext init  # 插件名称填写 my-plugin
cd my-plugin
ext dev
```

`init` 提供「网页 + Lua」「只有网页」「只有 Lua」「网页 + 原生后端」「只有原生后端」五种模板。原生模板附带 Go 后端源码、`go.mod` 和 `Makefile`，先运行 `make build`（或 `make dev`）生成 `native/plugin`，再运行 `ext dev` 或 `ext pkg`。`backend/`、`go.mod` 和 `Makefile` 不会进入 ZIP。填写插件名称和标识后，工具会在当前目录下创建以插件名称命名的文件夹。生成的 `README.md` 说明各文件的用途和验证方法。

打开 `dev` 输出的地址，插件会自动安装并启用。访问 `/` 时，有网页就打开插件，否则打开 `/host/`。保存网页资源后浏览器自动刷新。Lua、`native/` 下的运行产物、`manifest.json` 或其中声明的 `icon` 文件变动后，宿主检查文件并重启插件。更新失败会在终端显示原因，之前能运行的版本会继续提供服务或被重新启动。修改插件标识后重新运行 `dev`。

开发用的设置、业务数据和日志保存在项目的 `.ext/`。它们在重新运行 `dev` 后仍可使用，日志位于 `.ext/logs/by-plugin/`。普通运行时，可在 `/host/` 的「宿主首页」中选择已启用的网页插件。宿主重启后会保留选择，插件暂时不可用时访问 `/` 会打开管理页。

在项目根目录另开终端打包：

```sh
ext pkg
```

ZIP 位于 `dist/<插件标识>-<版本>.zip`，内容来自项目根目录的 `manifest.json`、`web/` 和 `lua/`，若 `manifest.json` 声明了 `icon`（`.svg`/`.png`/`.webp`，`<= 256 KiB`），`ext pkg` 也会自动收集该图标文件（`ext dev` 同样监听其变动）。原生插件收集 `native/`，ZIP 名附加目标平台，详见 [原生可执行插件首版契约](native-plugins.md)。在 GoDesk 的「扩展」或独立宿主的 `/host/` 中安装同一个 ZIP，启用后验证插件。

## 命令

| 命令 | 行为 |
| --- | --- |
| `ext` / `ext serve` | 启动宿主和管理页。参数：`--listen`、`--data-dir`。 |
| `ext run <dir\|zip>` | 安装、启用并运行一个插件，然后启动宿主。参数同上。 |
| `ext version` / `ext --version` | 查看 Extension Host 构建版本。 |
| `ext validate [--strict] <dir\|zip>` | 校验 Manifest、入口、Host API 兼容性和包路径。传入 `--strict` 时执行市场准入校验（如可发布的三段式 `kebab-case` ID、必填元数据、`icon` 文件存在性与大小、英文 `camelCase` 配置键等）；选项可放在路径前后。 |
| `ext pack <dir> [-o file]` | 校验后打包。默认输出 `dist/<id>-<version>.zip`。 |
| `ext init` | 选择模板，并在当前目录下创建以插件名称命名的项目文件夹。 |
| `ext dev` | 自动安装并启用当前目录的插件，保存文件后更新。支持 `--listen`。 |
| `ext pkg` | 校验当前项目并把运行文件打包到 `dist/<id>-<version>.zip`。 |
| `ext logs [plugin-id]` | 查看插件日志。支持 `--data-dir <dir>`、`-n` / `--lines <N>`（默认 100 行，`0` 显示全部）和 `-f` / `--follow`（持续显示新增日志，按 Ctrl+C 退出）。 |
| `sudo ext setup-sudo` | 由运行 `ext` 的普通账号通过 `sudo` 发起，安装托管规则 `/etc/sudoers.d/extension-host`，授予该账号免密 root。同账号幂等；规则已授权其他账号或存在同名手工规则时失败。 |
| `ext check-sudo` | 以当前账号无副作用探测免密 root 是否可用，并单独报告托管规则的归属状态。退出码只由探测结果决定。 |
| `sudo ext remove-sudo` | 由规则所属账号通过 `sudo` 发起（或 root 直接执行），移除托管规则；规则不存在时幂等成功，不触碰其他 sudoers 文件。 |

参数可以放在位置参数前后。`serve` 和 `run` 默认使用 `./ext-data`，`dev` 使用项目的 `.ext/`。

`ext logs` 严格从数据目录的 `logs/by-plugin/<id>/<version>.log` 读取。当前目录有 `manifest.json` 和 `.ext/logs/` 时默认使用 `.ext/`，其余情况默认使用 `./ext-data`。省略插件 ID 时优先使用当前目录 Manifest 中的 ID；无法推断且存在多个日志文件时须显式指定。

```sh
ext logs -f
ext logs com.example.hello --data-dir ./ext-data --lines 50
```

## 插件包

ZIP 根目录必须包含 `manifest.json`。入口路径相对于包根目录，且至少声明一个入口。

可选的 `contributes.desktopActions` 按声明顺序列出 `{id, label, locations}`。动作 ID 在插件内唯一，标签与位置不可为空，声明动作须提供 `entry.web`。支持的位置为 `files.context`、`files.more`、`terminal.menu` 和 `terminalSessions.row`。安装与 `ext validate` 均校验该字段，管理 API 的列表和详情会返回声明。桌面菜单和 iframe 通信由 GoDesk 实现。

```text
manifest.json
web/index.html
web/assets/...
lua/init.lua
lua/proxies.lua
```

```json
{
  "schemaVersion": 1,
  "id": "com.example.mihomo",
  "name": "Mihomo",
  "version": "0.1.0",
  "hostApi": { "min": 1, "max": 1 },
  "entry": { "web": "web/index.html", "lua": "lua/init.lua" },
  "config": {
    "controller": { "type": "string", "required": true },
    "secret": { "type": "string", "secret": true }
  }
}
```

| 字段 | 说明 |
| --- | --- |
| `schemaVersion` | Manifest 格式版本，当前为 `1`。 |
| `id` | 点分隔的小写稳定标识，同时用作目录名和 URL 路径。 |
| `version` | 语义化版本。 |
| `hostApi` | 兼容的 Host API 闭区间；当前宿主为 `1`。 |
| `entry.web` | 可选。构建好的 HTML 入口。 |
| `entry.lua` | 可选。Lua 启动脚本。 |
| `entry.native` | 可选。`native/` 下的 Linux ELF 可执行入口。 |
| `native` | 原生插件的目标平台、公开方法和网页 API 声明。 |
| `minHostVersion` | 最低 Extension Host 版本，原生插件必填。 |
| `config` | 可选。配置字段类型为 `string`、`number`、`boolean`；`secret` 只用于字符串。支持可选 `label` 和 `description` 字段作为英文展示标题与帮助说明。 |
| `description` | 可选（`--strict` 必填）。一句话英文简介，不超过 160 字符且不含换行。 |
| `author` | 可选（`--strict` 下 `author.name` 必填）。作者信息 `{ "name", "url"?, "email"? }`。 |
| `license` | 可选（`--strict` 必填）。SPDX 许可证标识，如 `"MIT"`、`"Apache-2.0"`。 |
| `homepage` | 可选。项目主页 URL（`--strict` 要求 `https://`）。 |
| `repository` | 可选。源码仓库 URL（`--strict` 要求 `https://`）。 |
| `icon` | 可选。包内相对路径图标文件，仅限 `.svg`、`.png`、`.webp`，强制 `<= 256 KiB`。 |
| `categories` | 可选。1–3 个分类枚举：`database`、`proxy`、`container`、`ops`、`monitoring`、`networking`、`security`、`utility`。 |
| `keywords` | 可选。最多 8 个小写 `kebab-case` 关键词。 |
| `requirements` | 可选。环境前置提示 `{ "os"?, "commands"?, "systemd"? }`；遵循 [ADR-0001](adr/0001-trusted-plugins-use-host-account-permissions.md)，仅作展示和安装前提示，不强制拦截或声明权限。 |
| `locales` | 可选。按语言标签索引的本地化覆盖（如 `locales["zh-CN"]`），可覆盖 `name`、`description` 和 `config.<key>.label`/`description`。 |

主展示字段（`name`、`description`、`config[*].label`/`description`）约定采用英文基准，中文等本地化文本通过 `locales["zh-CN"]` 提供；`config` 键名在 `--strict` 模式下须为英文 `camelCase`。详见 [插件命名规范与市场化准备 Spec](plugin-naming-and-marketplace-spec.md)。

数字配置可声明 `min`、`max` 和 `format: "integer"`。非密钥字符串可声明 `format: "writable-directory"`，填写时须为宿主机绝对路径。保存配置时，宿主会创建缺失的目录并创建、试写和移除临时文件。校验通过后才保存配置。

包内路径必须留在包根目录内。ZIP 中的绝对路径、`..`、反斜杠、符号链接和重复路径都会被拒绝。当前限制为单文件 64 MiB、总计 256 MiB、最多 4096 个文件。

## Lua 运行时

每个运行实例拥有独立的 GopherLua `LState` 和一个专属 goroutine。Lua 代码在该 goroutine 上串行执行。HTTP 处理器在可挂起的调用位置使用 `host.process.exec` 或 `host.http.request` 时，等待期间会挂起当前 HTTP 协程，其他请求和回调可以继续运行。操作完成后处理器从调用处恢复。生命周期钩子、其他回调以及 `pcall` 等无法挂起的调用位置会同步等待。停止插件会取消当前 Lua 执行并释放订阅。

### `host.app`

```lua
host.app.route("GET", "/hello/{name}", function(request)
  return {
    status = 200,
    headers = { ["content-type"] = "application/json; charset=utf-8" },
    body = host.json.encode({ name = request.params.name }),
  }
end)

host.app.on("start", function() print("started") end)
host.app.on("stop", function() print("stopping") end)
host.app.on("subscribers", function(count) print("subscribers:", count) end)
host.app.emit("visit", { count = 3 })
local activeClients = host.app.subscriberCount()
```

- `route(method, path, handler)` 注册相对于 `/extensions/{id}/api/` 的路由。路径参数 `{param}` 占据一整个非空路径段，例如 `/hello/{name}`。精确路径优先于参数路由。重复路由、无效方法或路径会在加载时失败。
- `on(event, handler)`：支持 `start`、`stop` 和 `subscribers`（浏览器 WebSocket 订阅数变化时在 Lua 主循环串行回调最新数量）。
- `emit(event, data)`：向当前插件的所有浏览器订阅发送 `{"event": ..., "data": ...}`。没有订阅者时丢弃。
- `subscriberCount()`：返回当前插件活跃的浏览器 WebSocket 订阅数量。

请求表字段：

| 字段 | 内容 |
| --- | --- |
| `method` | 大写 HTTP 方法。 |
| `path` | API 前缀之后的路径，以 `/` 开头。 |
| `params` | 路径参数表，键为参数名，值为 URL 解码后的字符串。精确路径对应空表。 |
| `query` | 查询参数表，每个键取第一个值。 |
| `headers` | 请求头表，键为小写。 |
| `body` | 请求体字符串。 |
| `remoteAddr` | 客户端地址。 |

响应表字段：`status`（默认 200）、`headers`（字符串或字符串数组）、`body`（字符串）。

### `host.process`

```lua
local pid, err = host.process.start("pg_dump", {"--format=custom", "--file", host.dataDir .. "/backup.dump"}, function(result)
  print(result.exitCode, result.stderr)
end)
```

- `start(program, args, onExit[, env])` 按独立参数启动命令，继承宿主账号和环境，立即返回子进程 PID。可选的 `env` 表用字符串设置环境变量，用 `false` 移除继承的变量。修改仅对这个子进程生效。启动失败时返回 `nil, error`。
- 完成回调和 HTTP 处理器在同一个 Lua 实例中串行运行。结果包含 `pid`、`exitCode`、`stderr`，等待出错时还包含 `error`。标准输出默认丢弃，标准错误最多保留开头 64 KiB，截断时提供 `stderrTruncated`。
- 停止插件会终止其子进程组。退出后由插件在下次启动时恢复自己的业务状态。

```lua
local result, err = host.process.exec("sort", {}, {
  cwd = host.dataDir,
  env = { LC_ALL = "C" },
  stdin = "pear\napple\n",
  timeoutMs = 2000,
  maxOutputBytes = 262144,
})
if result and result.exitCode == 0 then
  print(result.stdout)
end
```

- `exec(program, args[, options])` 以宿主账号执行命令，逐项传入字符串参数，等待命令退出后返回。在可挂起的 HTTP 处理器中，等待期间同一插件可以处理其他请求和回调。
- `options.cwd` 设置工作目录；`options.env` 按与 `start` 相同的规则覆盖或移除环境变量；`options.stdin` 为送入标准输入的字符串，省略时子进程读取到 EOF；`options.timeoutMs` 为正整数毫秒数，默认 30000；`options.maxOutputBytes` 为每路输出上限字节数（`1` 到 `4194304`，默认 `65536`）。超时或停止插件会取消正在执行的命令进程组。插件进入停止流程后，`exec` 返回启动失败，包括在停止钩子里发起的调用。
- 结果表包含 `exitCode`、`stdout`、`stderr`、`stdoutTruncated`、`stderrTruncated` 和 `timedOut`。命令以非零状态退出时仍返回结果表，因信号终止时 `exitCode` 为 `-1`。
- 启动失败返回 `nil, error`，等待或读取输出失败时在结果表中提供 `error`。参数类型或取值无效时抛出 Lua 参数错误。
- `lookPath(name)` 按宿主进程的可执行文件查找规则解析命令，例如 `host.process.lookPath("sh")`。找到时返回绝对路径，查找失败返回 `nil, error`。

```lua
local handle, err = host.process.spawn("sh", {"-c", "echo line1; echo line2"}, {
  cwd = host.dataDir,
  timeoutMs = 10000,
  onStdout = function(chunk) host.app.emit("log", { chunk = chunk }) end,
  onStderr = function(chunk) host.app.emit("log", { stream = "stderr", chunk = chunk }) end,
  onExit = function(result) print(result.pid, result.exitCode, result.stopped, result.timedOut) end,
})
-- handle:pid(), handle:running(), handle:stop([graceMs])
```

- `spawn(program, args[, options])` 启动可控的流式异步子进程，返回进程句柄（`pid()`、`running()`、`stop([graceMs])`）。
- `options` 可选提供 `cwd`、`env`、`stdin`、`timeoutMs`、`onStdout`、`onStderr` 和 `onExit`。每路输出缓冲上限为 256 KiB，按 50ms / 16 KiB 合批交付，不阻塞子进程写管道；退出回调前会排空全部缓冲分块，结果表包含 `pid`、`exitCode`、`timedOut`、`stopped`、`stdoutDroppedBytes`、`stderrDroppedBytes` 和可选 `error`。
- `handle:stop([graceMs])` 幂等终止进程组（默认先发 `SIGTERM`，`graceMs` 毫秒后升级 `SIGKILL`；`graceMs = 0` 立即强杀），不阻塞 Lua 主循环。停止插件会自动清理全部受管进程组。

### `host.fs`

```lua
host.fs.mkdirAll(host.dataDir .. "/stacks/demo", "0700")
host.fs.writeFile(host.dataDir .. "/stacks/demo/.env", "KEY=value\n", { mode = "0600", atomic = true })
local info = host.fs.stat(host.dataDir .. "/stacks/demo/.env")
local contents = assert(host.fs.readFile(host.dataDir .. "/stacks/demo/.env", { maxBytes = 4096 }))
local entries = host.fs.listDir(host.dataDir .. "/stacks/demo")
host.fs.removeAll(host.dataDir .. "/stacks/demo")
```

- 提供 `stat(path)`、`listDir(path)`、`mkdirAll(path[, mode])`、`removeAll(path)`、`writeFile(path, data[, options])` 和 `readFile(path[, options])`。
- 遵循宿主账号系统权限；文件系统错误返回 `nil, err`，参数非法抛出 Lua 参数错误。`listDir` 空目录返回 JSON 数组表 `[]`；`writeFile` 默认 `atomic = true`（同目录临时文件原子替换），支持 `mode`（整数或八进制字符串）与 `mkdir`（自动建父目录）。
- `readFile` 将完整内容作为 Lua 字符串返回，支持二进制文件。`options.maxBytes` 默认为 1 MiB，允许 1 字节至 8 MiB 的整数。超限返回 `nil, err`。

### `host.http`

```lua
local response, err = host.http.request({
  url = "https://example.com/api",
  method = "POST",
  headers = { ["content-type"] = "application/json" },
  body = host.json.encode({ name = "demo" }),
  timeoutMs = 3000,
})
```

- `request(options)` 要求绝对 HTTP 或 HTTPS `url`。`method` 默认 `GET`，`headers` 的键和值为字符串，`body` 为可选字符串。默认跟随重定向，可设置 `followRedirects = false`。默认验证 TLS 证书，可设置 `insecureSkipVerify = true` 跳过验证。
- `timeoutMs` 默认为 15000，允许 1 至 120000 的整数。`maxResponseBytes` 默认为 1 MiB，允许 1 字节至 8 MiB 的整数。
- 返回表包含 `status`（HTTP 状态码）、`headers`（小写键，同名值以逗号和空格连接）、`body`（响应内容）、`bodyTruncated`（是否超限截断）和 `latencyMs`（请求至响应体读取完成的耗时，单位为毫秒）。HTTP 错误状态也返回响应表。网络或超时错误返回 `nil, err`，非法参数抛出 Lua 参数错误。
- 在可挂起的 HTTP 处理器中，等待出站请求期间同一插件可以处理其他请求和回调。

### `host.schedule`

```lua
local ok, err = host.schedule.register("nightly-backup", "0 3 * * *", function()
  host.process.start("pg_dump", {"--format=custom", "--file", host.dataDir .. "/backup.dump"}, function(result)
    print(result.exitCode, result.stderr)
  end)
end)

host.schedule.unregister("nightly-backup")  -- 已移除时为 true，否则为 false
```

- `register(name, expression, fn)` 注册或替换同名任务，成功返回 `true`；名称留空、参数类型错误或表达式无效时返回 `nil, error`，不会抛出错误。名称按插件实例隔离，同名注册会替换旧任务。
- `expression` 使用标准 5 段 cron（分 时 日 月 周）或 `@every <duration>`（例如 `@every 30m`），按宿主进程的本地时区解释。
- 回调在插件实例的串行 Lua goroutine 上执行，与 HTTP 处理器、生命周期钩子和进程回调不会并发。回调必须尽快返回；耗时工作应在 `host.process` 中启动。
- 同一任务上一次调用仍在排队或运行时，新的触发会被跳过并写入警告日志。
- 回调出错时写入错误日志，不重试。
- `unregister(name)` 移除任务，存在并移除时返回 `true`，否则返回 `false`。
- `validate(expression)` 检查表达式，返回 `true` 或 `nil, error`。
- `next(name)` 返回任务下次触发的 UTC RFC 3339 时间。没有下次触发时间时返回 `nil`。
- 注册只在插件实例运行期间有效。宿主重启后 Lua 状态会重建，插件需要在启动钩子中按自己持久化的设置重新注册；宿主停止期间错过的执行不会补跑。

### `host.storage`

```lua
host.storage.set("visits", "3")
local visits = host.storage.get("visits")          -- string 或 nil
host.storage.delete("visits")

local rows = host.storage.query("SELECT key, value FROM kv ORDER BY key")
local affected = host.storage.exec("DELETE FROM kv WHERE key = ?", {"old"})
```

- `set` 接受字符串、数字和布尔值；`get` 返回字符串或 `nil`。
- `query` 返回行数组，每行是以列名为键的表。参数是数组。
- `exec` 返回受影响行数。
- 数据存放在插件自己的 SQLite 中，插件也可以直接建表。

### `host.config` 与 `host.json`

```lua
local controller = host.config.get("controller")
local all = host.config.all()

local payload = host.json.decode(request.body)
local text = host.json.encode(payload)
local items = host.json.array()
local emptyJSON = host.json.encode(items)  -- "[]"
```

配置值来自管理页保存的配置与 Manifest 默认值。插件后端可以读取 `secret` 字段的原始值；管理 API 和宿主日志不会输出这些值。

`host.json.array([table])` 创建可编码为 JSON 数组的 Lua 表。省略参数时创建空数组，传入表时复制从 1 开始且连续的整数键对应的元素。

### 其他字段与模块

| 名称 | 说明 |
| --- | --- |
| `host.dataDir` | 当前插件的数据目录，用于放置自有文件。 |
| `host.apiVersion` | 当前宿主 API 版本，值为 `1`。 |
| `host.user` | 只读的宿主进程环境信息，包含 `os`、`arch`、`uid`、`gid`、`homeDir` 和 `username`。无法获取主目录或用户名时对应字段为空字符串。 |
| `host.ws.subscribe` | 尚未实现，调用返回 `host.ws.subscribe is not implemented`。 |
| `host.services.list/get/start/stop/restart/logs` | 访问 systemd 服务。详见 [systemd 服务](#systemd-服务)。 |
| `host.schedule.register/unregister` | 注册和移除实例内的定时任务；详见上文 `host.schedule` 一节。 |

### 标准库和 `require`

两种宿主默认提供 GopherLua 的 `os` 和 `io`，文件访问和子进程使用宿主运行账号。`os.execute` 同步等待命令完成，插件在等待期间暂停处理其余 Lua 请求。`io.popen` 提供进程管道，`os.setenv` 修改宿主进程环境。`os.exit([code])` 停止当前插件实例，保留启用设置，并记录退出码。已注册的停止钩子随实例清理执行。`print` 写入插件日志。

`require("name")` 先查找入口脚本所在目录，再查找包根目录：

```text
<dir>/name.lua
<dir>/name/init.lua
```

模块名形如 `a.b` 时解析为 `a/b.lua` 或 `a/b/init.lua`。加载结果缓存，循环依赖会报错。

## systemd 服务

已启用的插件可以通过 `host.services` 管理 systemd 服务。查询与日志读取以宿主运行账号执行。启停和重启默认也使用该账号，传入 `{ sudo = true }` 时，非 root 宿主直接通过非交互 sudo 执行，由系统的 sudoers 授权决定能否执行。

```lua
local items = host.services.list()
local detail = host.services.get("caddy.service")
host.services.start("caddy.service", { sudo = true })
local logs = host.services.logs("caddy.service", 50)
```

- `list()` 返回服务数组，包含名称、说明、状态和可用动作。
- `get(unit)` 返回单元详情，包括进程 ID、内存和 CPU 用量、启动时间及 unit 文件路径。
- `start(unit[, options])`、`stop(unit[, options])` 和 `restart(unit[, options])` 成功时返回 `true`。
- `logs(unit[, lines])` 返回最近的 journal 日志行。默认 200 行，接受 1 到 2000 之间的整数。
- 单元名必须是合法的 `.service` 名称。调用错误保留机器可读错误码，例如 `invalid_unit`、`not_found`、`permission` 和 `logs_unavailable`。

独立宿主用 `sudo ext setup-sudo` 配置托管 sudoers 规则，用 `ext check-sudo` 核对生效状态，用 `sudo ext remove-sudo` 撤销。规则写入 `/etc/sudoers.d/extension-host`，语义、冲突处理与回滚见[主机权限契约](privileges.md)。规则授予 `NOPASSWD: ALL`：宿主账号（含全部已启用插件）可无密码取得 root，只能安装在受信任的主机上，也不应把未加访问控制的管理页暴露到公网。读取 unit 的 journal 日志还要求宿主账号加入 `systemd-journal` 组，这与 sudoers 规则相互独立。

试用服务示例时，运行 `./bin/ext run ./examples/services --data-dir ./ext-data`。

## HTTP 路由

| 路径 | 用途 |
| --- | --- |
| `GET /api/v1/extensions` | 插件列表。 |
| `POST /api/v1/extensions` | 安装 ZIP。支持 `multipart/form-data` 的 `package`/`file` 字段，或原始 ZIP 请求体。 |
| `GET /api/v1/extensions/{id}` | 插件详情。 |
| `GET /api/v1/extensions/{id}/logs?lines=200` | 读取当前版本日志的末尾，返回 `{"lines":["..."]}`。默认 200 行，允许 1 到 1000 行；日志不存在或为空时返回 `{"lines":[]}`。 |
| `POST /api/v1/extensions/{id}/upgrade` | 使用与安装相同的 ZIP 上传方式替换同 ID 插件。提交后返回 `200` 和插件详情。 |
| `POST /api/v1/extensions/{id}/enable` | 持久化启用意图并启动。 |
| `POST /api/v1/extensions/{id}/start` | 启动已启用插件。 |
| `POST /api/v1/extensions/{id}/stop` | 停止实例，保留启用意图。 |
| `POST /api/v1/extensions/{id}/disable` | 清除启用意图并停止。 |
| `PUT /api/v1/extensions/{id}/config` | 合并并校验配置。 |
| `DELETE /api/v1/extensions/{id}[?purge=true]` | 卸载；`purge=true` 同时删除业务数据。 |
| `GET /extensions/{id}/icon` | 已安装插件在 `manifest.json` 中声明的图标文件（`.svg`/`.png`/`.webp`）。 |
| `GET /extensions/{id}/web/` | 插件 Web 入口和资源。 |
| `/extensions/{id}/api/{path}` | Lua 业务路由或已声明 `native.webApi` 的原生后端。 |
| `GET /extensions/{id}/events` | Lua 浏览器事件 WebSocket。 |

插件启用并启动后，Web、API 和事件路由才可用；停止、禁用或启动失败时返回 `409`。管理 API 始终可用；已安装插件声明 `icon` 后，`GET /extensions/{id}/icon` 即可访问（即使插件处于停止/禁用状态或未声明 `entry.web`）。

错误响应统一为 `{"code": "...", "message": "..."}`。重复安装返回 `409 already_installed`，另含 `pluginId`，可用于确认后提交升级。日志参数无效时返回 `400 invalid_lines`。请求的日志内容或编码后的响应超过 2 MiB 时返回 `413 log_tail_too_large`。无效的 ZIP 或 Manifest 返回 `400 invalid_package`，不兼容的包返回 `400 incompatible_package`，升级包 ID 与路径不符时返回 `400 id_mismatch`。读取或升级未安装的插件返回 `404 not_found`。

## 生命周期与存储

| 操作 | 行为 |
| --- | --- |
| 安装 | 校验并发布包，记录安装信息；新插件未启用。同 ID 冲突。 |
| 升级 | 替换同 ID 的包，支持覆盖同版本和降级。保留配置、业务 SQLite 和启用意图。已启用的插件会重启；新实例启动失败时，成功提交的升级返回 `status: "failed"` 和 `error`。 |
| 启用 | 写入启用意图并启动。启动失败保留意图，状态显示失败原因。 |
| 启动 | 为已启用插件创建当前进程实例；重复启动收敛为同一实例。 |
| 停止 | 停止后端，释放订阅和数据库连接，保留启用意图。 |
| 禁用 | 清除启用意图并停止，宿主重启后不会自动恢复。 |
| 卸载 | 先停止并释放资源，再删除包和配置；默认保留业务数据。 |
| 关闭页面 | 只释放该 WebSocket 订阅，插件实例继续运行。 |
| 关闭宿主 | 停止全部实例，释放数据库、订阅和 HTTP 连接。 |

数据目录：

```text
<data-dir>/
  host.db                    安装记录、启用意图、配置
  packages/                  已发布插件包，由 host.db 定位当前版本目录
  plugins/<id>/business.db   插件业务 SQLite
  plugins/<id>/data/         host.dataDir
  logs/by-plugin/<id>/<version>.log    插件日志
```

卸载默认删除已发布的包、安装记录及配置，保留 `plugins/<id>`。`purge=true` 会同时删除该目录。重新安装后继续使用原有业务库。

## 嵌入 GoDesk

公共 API 位于 `host` 包：

```go
extensionHost, err := host.Open(ctx, host.Options{DataDir: dataDir, Logger: logger})
if err != nil {
    return err
}
if err := extensionHost.Restore(ctx); err != nil {
    logger.Error("restore plugins", "error", err)
}
handler := extensionHost.Handler(host.HTTPOptions{RequireSession: requireSession})
```

`Handler` 同时提供 `/api/v1/extensions` 和 `/extensions/` 两组路由，需挂载在 GoDesk 现有 HTTP mux 的根或对应前缀上。`RequireSession` 会包裹全部扩展路由，用于嵌入模式的现有操作者会话；`AllowedOrigins` 用于开发代理下的 WebSocket 来源。

Embedding 和独立模式使用相同的 Manifest、生命周期、数据格式和 HTTP/WS 契约。GoDesk 继续使用自己的 `godesk.db`，Extension Host 在自己的数据目录维护 `host.db` 和插件业务库。

## 测试

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
make check
```

集成测试覆盖安装、启用、HTTP、WebSocket、SQLite 持久化、宿主重启恢复、停止/禁用意图、启动失败重试、配置脱敏、Web-only/Lua-only、非法包错误，服务接口的单元校验、sudo 选项和后端错误传播，以及原生进程的就绪、插件互调、超时、停机与恢复。

## 安全模型

插件 Web 页面与宿主同源；Lua 与宿主同进程，原生插件以同一宿主账号作为子进程运行。部署者启用自己信任的插件。宿主账号的系统权限决定插件能执行的操作。

`ext` 默认只监听回环地址且没有登录。不要在没有额外访问控制的情况下把它绑定到公网接口。
