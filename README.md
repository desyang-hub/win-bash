# win-bash

Windows 批处理脚本工具集，用 Go 编写，Cobra CLI 驱动。

## 优势

| 特性 | 对比 PowerShell |
|------|----------------|
| **零依赖** | 编译为单个 exe，无需安装环境 |
| **跨平台** | 同一份代码跑 Windows/Linux/macOS |
| **执行速度快** | 原生编译，比 PS 解释执行快 |
| **类型安全** | 编译时检查错误 |
| **并发** | goroutine 天然适合批处理任务 |

## 安装

从 [Releases](https://github.com/win-bash/win-bash/releases) 下载对应平台的 exe 文件，放到 PATH 中即可。

或自行编译：

```bash
git clone https://github.com/win-bash/win-bash.git
cd win-bash
make build
# winbash.exe 生成在当前目录
```

## 命令

```
winbash

Windows 批处理脚本工具集

Usage:
  winbash [command]

可用命令:
  file      文件批量操作
  proc      进程管理
  env       环境变量管理
  service   Windows 服务管理
  archive   压缩解压工具
  net       网络工具
  config    配置管理
  pwd       显示当前工作目录（Linux 路径格式）

使用 "winbash [command] --help" 获取帮助
```

### 文件操作

```bash
# 批量重命名
winbash file rename --pattern "*.jpg" --replace "IMG_" "DSC_"

# 批量移动
winbash file move --pattern "*.log" --dest ./archives/

# 批量复制
winbash file copy --pattern "*.bak" --dest ./backup/

# 文件搜索
winbash file search --name "*.go" --size ">1MB" --maxdepth 5

# 目录对比
winbash file diff ./dir1 ./dir2

# 删除文件/目录（类似 Linux rm，默认移入回收站可恢复）
winbash file rm ./file.txt           # 交互确认 [y/N]，移入回收站
winbash file rm -f ./file.txt        # 强制，移入回收站不提示
winbash file rm -rf ./dir/           # 递归强制，移入回收站
winbash file rm -rfv ./dir/          # 递归+强制+详细输出
winbash file rm -p ./file.txt        # 永久删除（不可恢复）
winbash file rm -fp ./file.txt       # 永久删除不提示
```

### 进程管理

```bash
# 列出进程
winbash proc list --filter chrome
winbash proc list --format json

# 终止进程
winbash proc kill --name chrome.exe
winbash proc kill --pid 1234 --force
```

### 环境变量

```bash
# 查看环境变量
winbash env show
winbash env show --filter PATH

# 设置环境变量
winbash env set GOPATH /home/go --scope user
```

### 服务管理

```bash
# 列出服务
winbash service list
winbash service list --filter docker
winbash service list --state running

# 启停服务
winbash service start docker
winbash service stop docker --timeout 30
```

### 压缩解压

```bash
# 压缩文件
winbash archive zip --output archive.zip file1.txt file2.txt ./dir/

# 解压文件
winbash archive unzip --target ./output archive.zip

# 查看压缩包内容
winbash archive list archive.zip
```

### 网络工具

```bash
# HTTP GET 请求
winbash net get --url https://httpbin.org/get --header "Accept: application/json"
winbash net get -u https://example.com -o response.json

# 文件下载（进度条、断点续传）
winbash net download --url https://example.com/file.zip -o ./file.zip

# 文件上传
winbash net upload --url https://example.com/upload -f ./file.zip
```

### 配置管理

```bash
# JSON 读写
winbash config json write config.json port 8080
winbash config json read config.json
winbash config json read config.json --format table
winbash config json delete config.json port

# YAML 读写
winbash config yaml write config.yaml name myapp
winbash config yaml read config.yaml
winbash config yaml read config.yaml --format json
winbash config yaml delete config.yaml name
```

## 开发

```bash
# 安装依赖
make setup

# 构建
make build

# 测试
make test

# 交叉编译
make build-windows

# 清理
make clean
```

## 许可证

[MIT](LICENSE)
