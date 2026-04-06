# Tasks
- [x] Task 1: 盘点并固化当前接口基线
  - [x] SubTask 1.1: 以 router.go 为准梳理全部已注册接口，并标记鉴权方式、处理器入口与当前实现状态
  - [x] SubTask 1.2: 对照 README 与处理器实现，找出接口说明、路由注册与真实行为不一致的项
  - [x] SubTask 1.3: 按模块整理需补齐的功能缺口与高风险边界问题

- [x] Task 2: 统一接口鉴权与通用边界处理
  - [x] SubTask 2.1: 为受保护接口接入统一身份解析，修复当前仅依赖上下文 user_id/role 但未真正启用鉴权的问题
  - [x] SubTask 2.2: 为角色接口和资源归属接口补齐越权校验与一致的错误返回
  - [x] SubTask 2.3: 为参数错误、资源不存在、状态冲突等通用失败场景收敛处理方式

- [x] Task 3: 解耦请求模型并补齐核心接口实现
  - [x] SubTask 3.1: 将直接绑定领域模型的关键写接口替换为显式请求 DTO，并补齐字段校验
  - [x] SubTask 3.2: 完成用户资料相关未实现接口，确保“查看自己”和“更新自己”具备可用行为
  - [x] SubTask 3.3: 完成文件上传、支付回调、自动派单等占位或空壳接口的最小可用实现

- [x] Task 4: 按业务模块补强状态与边界场景
  - [x] SubTask 4.1: 完善地址模块的默认地址切换、空列表、非法地址 ID 与删除边界
  - [x] SubTask 4.2: 完善订单与支付模块的状态流转、重复提交、非法操作与跨用户访问边界
  - [x] SubTask 4.3: 完善通知、聊天、评价、跑腿员资料等模块的空数据、非法参数与权限边界

- [x] Task 5: 补充验证并对齐文档
  - [x] SubTask 5.1: 为核心 handler 或 service 补充自动化测试，覆盖成功路径与关键失败路径
  - [x] SubTask 5.2: 修正 README 中的接口说明，使其与实际实现、鉴权和参数要求一致
  - [x] SubTask 5.3: 执行验证并记录未通过项，如有缺口则回填任务继续修复

# Task Dependencies
- Task 2 depends on Task 1
- Task 3 depends on Task 1
- Task 4 depends on Task 2
- Task 4 depends on Task 3
- Task 5 depends on Task 2
- Task 5 depends on Task 3
- Task 5 depends on Task 4
