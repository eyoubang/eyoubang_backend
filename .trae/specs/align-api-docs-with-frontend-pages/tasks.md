# Tasks
- [x] Task 1: 盘点前端页面与现有接口映射
  - [x] SubTask 1.1: 根据已提供页面梳理模块、页面动作、展示字段和状态流转
  - [x] SubTask 1.2: 对照 router.go、handler 和 README，标记已实现接口、字段缺口和未覆盖能力
  - [x] SubTask 1.3: 形成“可直接复用 / 需扩展字段 / 需新增接口”三类结论

- [x] Task 2: 编写本次 API 文档完善规格
  - [x] SubTask 2.1: 新建规格文件，定义本次范围、需求、页面覆盖模块和文档原则
  - [x] SubTask 2.2: 约束 README 中对未实现接口的表达方式，避免与代码现状冲突

- [x] Task 3: 更新 README 的接口文档
  - [x] SubTask 3.1: 补充现有已实现接口的字段说明、查询参数、角色边界和前端页面映射
  - [x] SubTask 3.2: 新增“前端页面所需但当前待实现的 API 设计”章节，覆盖钱包、反馈、成就、跑腿数据等模块
  - [x] SubTask 3.3: 为新增或扩展接口补充请求示例、响应字段和状态/枚举说明

- [x] Task 4: 校验文档完整性与一致性
  - [x] SubTask 4.1: 复核文档中所有已实现接口是否与实际路由一致
  - [x] SubTask 4.2: 复核所有待实现接口是否标注清楚用途、字段和状态，不混淆实现状态

# Task Dependencies
- Task 2 depends on Task 1
- Task 3 depends on Task 1
- Task 3 depends on Task 2
- Task 4 depends on Task 3
