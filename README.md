# sfsDbweb

**sfsDbweb** 是一个基于 sfsDb 数据库的 Web 管理界面，提供了直观的数据库管理功能。

## 功能特性

- **数据库状态监控**：查看数据库运行状态和基本信息
- **系统配置管理**：查看和修改系统配置
- **备份与恢复**：数据库备份和恢复功能
- **性能监控**：监控数据库性能指标
- **用户友好界面**：基于 Web 的可视化操作界面

## 安装要求

- Go 1.18 或更高版本
- sfsDb 数据库
- 依赖项：
  - github.com/gin-gonic/gin
  - github.com/liaoran123/sfsDb

## 安装步骤

1. **克隆项目**

```bash
git clone <repository-url>
cd sfsDbweb
```

2. **安装依赖**

```bash
go mod tidy
```

3. **构建项目**

```bash
go build -o sfsDbweb main.go
```

4. **运行项目**

```bash
./sfsDbweb
```

## 使用指南

### 启动服务器

运行主程序后，Web 服务器会在 `http://localhost:8080` 启动。

### API 端点

- **GET /api/status**：获取数据库状态信息
- **GET /api/system**：获取系统信息
- **GET /api/config**：获取配置信息
- **GET /api/backup**：执行数据库备份
- **GET /api/monitor**：获取监控信息
- **GET /static/*filepath**：静态文件服务
- **GET /**：Web 界面首页

### 数据库操作示例

以下是一个完整的数据库操作示例，包含在 `main.go` 文件中：

1. **初始化数据库**
2. **创建表结构**
3. **设置字段**
4. **创建索引**
5. **插入数据**
6. **查询数据**
7. **更新数据**
8. **删除数据**

## 项目结构

```
sfsDbweb/
├── main.go          # 主程序入口
├── go.mod           # Go 模块文件
├── go.sum           # 依赖项校验和
├── README.md        # 项目说明文档
└── web/             # Web 服务相关代码
    ├── server.go    # Web 服务器实现
    └── static/      # 静态文件目录
```

## 静态文件服务

项目使用磁盘文件系统提供静态文件服务，路径为 `./web/static`。

## 注意事项

- 静态文件不会被编译到可执行文件中，需要确保 `web/static` 目录存在
- 数据库操作需要使用有效的 batch 对象，否则会出现 "batch cannot be nil" 错误
- 建议在生产环境中使用 Gin 的发布模式运行

## 故障排除

### 常见错误

1. **"batch cannot be nil" 错误**
   - 解决方案：确保在调用 Update 和 Delete 方法时传递有效的 batch 对象

2. **静态文件无法访问**
   - 解决方案：确保 `web/static` 目录存在且包含必要的静态文件

3. **端口被占用**
   - 解决方案：修改 `main.go` 文件中的端口配置

## 许可证

[MIT License](LICENSE)

## 贡献

欢迎提交 issue 和 pull request 来改进这个项目。

## 联系方式

- 项目维护者：<your-email@example.com>
- 项目地址：<repository-url>
