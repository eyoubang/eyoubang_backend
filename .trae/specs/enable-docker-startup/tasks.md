# Tasks
- [x] Task 1: 梳理并修复 Docker 编排基础配置
  - [x] SubTask 1.1: 检查并修正 docker-compose 中的服务依赖、环境加载与卷挂载
  - [x] SubTask 1.2: 检查并修正 Dockerfile 中容器启动所需的配置文件与运行时前提
  - [x] SubTask 1.3: 确认容器内默认配置在 Docker 网络中可正确指向 MySQL 与 Redis

- [x] Task 2: 增强后端启动阶段的依赖就绪能力
  - [x] SubTask 2.1: 为 MySQL 和 Redis 增加健康检查或显式等待机制
  - [x] SubTask 2.2: 避免后端因依赖服务短暂未就绪而直接退出
  - [x] SubTask 2.3: 确认健康检查接口与容器可观测状态一致

- [x] Task 3: 对齐文档与运行事实
  - [x] SubTask 3.1: 修正文档中的 Docker 启动步骤与配置说明
  - [x] SubTask 3.2: 修正文档中的健康检查入口与实际实现差异
  - [x] SubTask 3.3: 明确 RabbitMQ 等可选依赖在 Docker 启动中的行为

- [x] Task 4: 执行 Docker 场景验证
  - [x] SubTask 4.1: 使用 Docker Compose 构建并启动全部服务
  - [x] SubTask 4.2: 校验后端容器日志、依赖连接和健康检查返回
  - [x] SubTask 4.3: 记录未通过项并补充修复任务

# Task Dependencies
- Task 2 depends on Task 1
- Task 3 depends on Task 1
- Task 4 depends on Task 2
- Task 4 depends on Task 3
