# 架构说明

系统采用分层架构：
- domain：领域模型
- application：应用服务，协调事务
- repository：持久化仓库
- journal：写前日志
- recovery：恢复管理
- scheduler：后台任务
- query：查询服务
- audit：审计日志

所有组件通过接口交互，保证可测试性。
