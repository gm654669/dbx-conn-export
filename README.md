# dbx-conn-export

导出 [dbx](https://dbxio.com/cn)（数据库管理工具）中保存的连接信息的 **Windows 命令行工具**，输出为人类可读的 JSON。用于**查看**连接配置（连接 URL、驱动类、主机、端口、数据库、用户名、密码、连接字符串等），不用于恢复或迁移。

单文件 exe，免 JRE、免运行时；对 dbx 数据文件**只读**访问。

## 特性

- **自动发现** dbx 数据文件：`--dbx-dir` / 环境变量 → 运行中的 `DBX.exe` 进程 → 便携安装标记 → 标准 AppData 路径 → 交互式手动录入
- 导出**所有连接**，敏感字段（`connection_secrets`）自动合并进连接对象
- **默认脱敏**输出（如 `s3c***t12`），`--plain` 才导出明文（带风险提示）
- 文件型连接（SQLite/DuckDB/Access）原样带出
- 只读打开数据库（`mode=ro` + `query_only` 双保险），不改动 dbx 数据

## 快速开始

```powershell
# 列出连接（不输出敏感信息）
.\dbx-conn-export.exe list

# 导出全部连接（默认脱敏，输出到 stdout）
.\dbx-conn-export.exe export

# 导出到文件
.\dbx-conn-export.exe export --out connections.json

# 指定 dbx 数据位置
.\dbx-conn-export.exe --dbx-dir D:\path\to\dbx\data export
```

## 构建

需要 Go 1.21+：

```powershell
go build -trimpath -ldflags="-s -w" -o dbx-conn-export.exe ./cmd/dbx-conn-export
```

## 命令与参数

| 命令 | 说明 |
|---|---|
| `list` | 仅列出连接名与类型 |
| `export`（默认） | 导出全部连接为 pretty JSON |

| 参数 | 说明 |
|---|---|
| `--out <file>` | 写入文件（默认 stdout） |
| `--plain` | 导出明文密码（默认脱敏，输出前有风险提示） |
| `--dbx-dir <path>` | 显式指定 `dbx.db` 路径或数据目录（最高优先级） |
| `--no-process` | 跳过运行中 DBX.exe 进程探测 |
| `--non-interactive` | 自动发现失败时不交互，直接报错退出 |
| `--version` / `--help` | 版本 / 帮助 |

退出码：`0` 成功（含 0 条连接）｜ `1` 运行时错误 ｜ `2` 用法错误。

## 输出示例（脱敏）

```json
{
  "tool": "dbx-conn-export",
  "version": "0.1.0",
  "generated_at": "2026-08-13T00:03:09+08:00",
  "dbx_data_file": "D:\\path\\to\\dbx\\data\\dbx.db",
  "connection_count": 1,
  "masked": true,
  "connections": [
    {
      "name": "prod-orders",
      "db_type": "oracle",
      "jdbc_driver_class": "",
      "host": "192.168.1.10",
      "port": 1521,
      "database": "ORCL",
      "username": "app_user",
      "password": "s3c***t12",
      "connection_string": "jdbc:oracle:thin:@//10.0.0.1:1521/ORCL?password=s3c***t12"
    }
  ]
}
```

## 自动发现顺序

1. `--dbx-dir <path>` 或环境变量 `DBX_DATA_DIR`
2. 运行中的 `DBX.exe` 进程 → 便携模式 `data\dbx.db`
3. 便携安装标记 `portable.dbx` + 同级 `data\dbx.db`
4. 标准路径：`%APPDATA%\com.dbx.app\dbx.db`、`%LOCALAPPDATA%\com.dbx.app\dbx.db`
5. 交互式提示手动录入（`--non-interactive` 时跳过并报错）

## 安全说明

- 默认输出**脱敏**，降低误分享风险；明文密码仅在使用 `--plain` 时导出。
- `--plain` 输出内容敏感，请妥善保管、勿上传或分享。
- 工具只读访问 dbx 数据，不写日志、不在 stderr/stdout 之外泄露敏感信息。

## 测试

```powershell
go test ./...
```

## 项目结构

```
cmd/dbx-conn-export/    入口
internal/cli/           CLI：参数解析、交互、退出码
internal/discover/      自动发现 dbx.db
internal/dbxstore/      只读 SQLite 读取
internal/model/         数据模型、secrets 合并、脱敏
internal/export/        JSON 组装
internal/testutil/      合成测试夹具
```

贡献指南见 [`AGENTS.md`](AGENTS.md)。