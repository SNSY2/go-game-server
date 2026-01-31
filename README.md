# go-game-server（学习项目）

这是一个用于学习 **Go 游戏后端开发** 的项目。  
当前进度：**Day1** —— 完成最小可运行的 HTTP 服务骨架（路由 / JSON 输出 / 请求日志）。

## 已完成功能（Day1）
- 使用 `net/http` 搭建 HTTP 服务
- 路由管理：`http.ServeMux`
- 统一 JSON 输出工具函数
- 请求日志中间件（方法/路径/耗时）
- 接口：
    - `GET /health`：健康检查
    - `GET /version`：版本信息
- JSON 形式的 404 返回（兜底路由）

## 环境要求
- Go 1.21+（建议）

## 快速开始
在项目根目录执行：

```bash
go mod tidy
go run .

