# dbx-conn-export 使用手册

本文档仅说明 `dbx-conn-export.exe` 的使用方法。运行环境：Windows；单文件程序，无需安装、无需 JRE 或其他运行时。

## 1. 命令格式

```
dbx-conn-export.exe [flags] [list|export]
```

- 不写子命令时，默认执行 `export`。
- 参数（flags）可以放在子命令**之前或之后**，两者等价，例如：
  - `dbx-conn-export.exe export --out out.json`
  - `dbx-conn-export.exe --out out.json export`
- 子命令与参数均不区分大小写敏感（参数名用小写）。

## 2. 子命令

| 子命令 | 作用 |
|---|---|
| `export`（默认） | 导出全部连接信息为 JSON |
| `list` | 仅列出连接名称与数据库类型，不输出任何敏感信息 |

## 3. 参数

| 参数 | 说明 |
|---|---|
| `--out <file>` | 将 JSON 写入指定文件；不指定时输出到屏幕（stdout） |
| `--plain` | 导出明文密码；默认脱敏。使用前会打印风险提示 |
| `--dbx-dir <path>` | 显式指定 `dbx.db` 文件路径，或包含 `dbx.db` 的数据目录（最高优先级） |
| `--no-process` | 跳过“运行中的 DBX.exe 进程”探测 |
| `--non-interactive` | 自动发现失败时不提示输入，直接报错退出（适合脚本） |
| `--version` | 显示版本号后退出 |
| `--help` | 显示帮助后退出 |

## 4. 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 成功（包括 0 条连接，输出空列表） |
| `1` | 运行时错误（找不到 `dbx.db`、文件无法读取等） |
| `2` | 用法错误（未知子命令/参数） |
| `130` | 交互过程中按 Ctrl+C 中止 |

## 5. 使用示例

### 5.1 直接导出（默认脱敏）

```powershell
.\dbx-conn-export.exe
```

自动发现 dbx 数据文件，将全部连接的脱敏 JSON 打印到屏幕。

### 5.2 查看连接列表

```powershell
.\dbx-conn-export.exe list
```

输出格式：每行 `连接名<TAB>数据库类型`，例如 `prod-orders	oracle`。

### 5.3 导出到文件

```powershell
.\dbx-conn-export.exe export --out connections.json
```

屏幕仅显示成功信息，JSON 写入 `connections.json`。

### 5.4 指定数据位置

```powershell
.\dbx-conn-export.exe --dbx-dir D:\path\to\dbx\data export
.\dbx-conn-export.exe --dbx-dir D:\path\to\dbx\data\dbx.db export
```

两种写法均可：目录或 `dbx.db` 文件本身。

### 5.5 导出明文密码

```powershell
.\dbx-conn-export.exe export --plain --out connections.json
```

输出前会在屏幕（stderr）打印敏感信息警告。请妥善保管导出文件，勿上传或分享。

### 5.6 脚本/无人值守模式

```powershell
.\dbx-conn-export.exe export --out connections.json --non-interactive
```

自动发现失败时不等待输入，直接以退出码 `1` 结束，便于在批处理脚本中判断结果。

### 5.7 跳过进程探测

```powershell
.\dbx-conn-export.exe export --no-process
```

当 `DBX.exe` 正在运行、但你希望避免通过进程反推数据目录时使用（例如配合 `--dbx-dir`）。

### 5.8 查看版本与帮助

```powershell
.\dbx-conn-export.exe --version
.\dbx-conn-export.exe --help
```

## 6. 输出说明

### 6.1 根结构

```json
{
  "tool": "dbx-conn-export",
  "version": "0.1.0",
  "generated_at": "2026-08-13T00:03:09+08:00",
  "dbx_data_file": "D:\\path\\to\\dbx\\data\\dbx.db",
  "connection_count": 1,
  "masked": true,
  "connections": [ ]
}
```

| 字段 | 说明 |
|---|---|
| `tool` / `version` | 工具名称与版本 |
| `generated_at` | 导出时间（本地时区，RFC3339） |
| `dbx_data_file` | 实际读取的 `dbx.db` 路径 |
| `connection_count` | 连接数量 |
| `masked` | `true` 表示密码已脱敏，`false` 表示明文导出 |
| `connections` | 连接对象数组 |

### 6.2 连接对象字段

每个连接对象由 dbx 存储的配置字段与敏感字段合并而成，常见字段：

| 字段 | 说明 |
|---|---|
| `name` | 连接名称 |
| `db_type` / `driver_label` / `driver_profile` | 数据库类型与驱动信息 |
| `jdbc_driver_class` / `jdbc_driver_paths` | JDBC 驱动类与驱动 JAR 路径 |
| `host` / `port` / `database` / `username` | 主机、端口、数据库、用户名 |
| `password` | 密码（脱敏或明文） |
| `connection_string` | 完整连接字符串（如内嵌密码，脱敏时会一并打码） |
| `url_params` / `ssl` / `sysdba` 等 | 连接选项 |
| `ssh_password` / `ssh_key_passphrase` 等 | 其他敏感字段（如存在） |

文件型连接（SQLite/DuckDB/Access 等）没有主机/端口，相关字段原样输出或为空。

### 6.3 脱敏规则

- 长度 ≤ 6：整体替换为 `******`。
- 长度 > 6：保留前 3 位与后 3 位，中间替换为 `***`，例如 `s3cret12` → `s3c***t12`。
- `connection_string` 中内嵌的明文密码子串会在脱敏模式下同步打码。
- 脱敏是否生效以根字段 `masked` 为准。

## 7. 自动发现顺序

未指定 `--dbx-dir` 且未设置环境变量 `DBX_DATA_DIR` 时，按以下顺序查找 `dbx.db`：

1. 环境变量 `DBX_DATA_DIR`（指向数据目录或 `dbx.db` 文件）。
2. 运行中的 `DBX.exe` 进程：若其所在目录存在便携标记 `portable.dbx`，数据文件为同级 `data\dbx.db`。
3. 便携安装静态探测：在常见安装位置与 PATH 中查找 `portable.dbx` + 同级 `data\dbx.db`。
4. 标准路径：`%APPDATA%\com.dbx.app\dbx.db`、`%LOCALAPPDATA%\com.dbx.app\dbx.db`。
5. 以上均未命中时，交互式提示输入路径；输入目录或 `dbx.db` 文件均可，循环校验直到有效，Ctrl+C 中止。使用 `--non-interactive` 可跳过本步骤。

## 8. 输出与提示约定

- 屏幕（stdout）：仅输出 JSON 内容；`list` 输出文本列表。
- 提示/警告（stderr）：进度信息、明文警告、交互提问等。
- 将输出重定向到文件时使用 `--out`，或 `.\dbx-conn-export.exe export > out.json`；提示信息不会混入 JSON 文件。

## 9. 安全注意事项

- 默认脱敏输出，降低误分享风险。
- `--plain` 会导出明文密码，属敏感数据；请存放在安全位置，勿上传或分享。
- 本工具只读访问 dbx 数据，不会修改或删除连接配置。

## 10. 常见问题

**Q：提示找不到 dbx 数据文件？**
A：用 `--dbx-dir` 显式指定，或按提示交互输入 dbx 数据目录/`dbx.db` 路径。

**Q：导出后 `masked` 为 `false`？**
A：说明本次使用了 `--plain` 导出了明文，请确认输出文件未被外泄。

**Q：导出的 JSON 里没有密码？**
A：默认脱敏模式下密码以 `******` 或 `***` 形式显示；需要明文请加 `--plain`。

**Q：输出的中文显示乱码？**
A：Windows 控制台默认编码可能不是 UTF-8。建议 `export --out 文件` 后用支持 UTF-8 的编辑器查看。

**Q：有 0 条连接？**
A：说明 dbx 中尚未保存连接，或读到了空的数据文件；程序会正常输出空列表并以退出码 0 结束。