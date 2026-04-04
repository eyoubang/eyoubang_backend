# Docker 启动可用性 Spec

## Why
当前项目已经具备 Docker Compose 编排与镜像构建基础，但仍存在 `.env` 依赖、服务就绪竞态、健康检查缺失等问题，导致“能启动”和“稳定可启动”之间仍有差距。
本次变更旨在把后端整理到可通过 Docker Compose 一键启动、可观测、可验证的状态。

## What Changes
- 完善 Docker Compose 编排，补齐后端、MySQL、Redis、Nginx 的健康检查与依赖关系
- 消除后端首次启动时对数据库和 Redis 就绪时序的脆弱依赖
- 统一容器内配置加载策略，确保 Docker 场景下无需依赖宿主机手工补齐隐式前提
- 补齐或修正文档中与健康检查、启动步骤不一致的部分
- 增加面向 Docker 启动成功的验证步骤

## Impact
- Affected specs: Docker 启动、服务健康检查、启动文档
- Affected code: docker-compose.yml、Dockerfile、配置加载、服务启动入口、健康检查路由、README.md

## ADDED Requirements
### Requirement: Docker Compose 一键启动
系统 SHALL 在提供标准配置的前提下，通过单条 Docker Compose 启动命令拉起后端及其必需依赖服务。

#### Scenario: 使用 Compose 启动完整后端
- **WHEN** 用户在项目根目录执行 Docker Compose 启动命令
- **THEN** MySQL、Redis、后端、Nginx 均应被创建并进入可用状态
- **AND** 后端应成功连接数据库与 Redis
- **AND** 用户可通过 HTTP 访问健康检查接口

### Requirement: 依赖服务就绪保护
系统 SHALL 在后端容器启动阶段处理 MySQL 和 Redis 的就绪等待，避免仅因依赖服务尚未 ready 而导致进程直接退出。

#### Scenario: 依赖服务慢启动
- **WHEN** MySQL 或 Redis 已被创建但尚未完成初始化
- **THEN** 后端应等待或重试，直到依赖可连接后再进入监听状态

### Requirement: 容器内健康状态可观测
系统 SHALL 为 Compose 中关键服务提供可用于自动化验证的健康检查信号。

#### Scenario: 启动后验证服务状态
- **WHEN** Compose 启动完成
- **THEN** 用户应能通过服务健康状态或健康检查接口判断系统是否可用

## MODIFIED Requirements
### Requirement: Docker 启动文档
系统现有启动文档 SHALL 与实际实现保持一致，准确说明配置准备、启动方式、健康检查入口及可选依赖。

#### Scenario: 按文档执行启动
- **WHEN** 用户严格按照 README 中的 Docker 启动步骤操作
- **THEN** 不应因文档遗漏或接口描述错误而失败

## REMOVED Requirements
### Requirement: 无
**Reason**: 本次为可用性增强，不移除既有能力。
**Migration**: 无需迁移。
