# 标签 / 话题系统（tag-topic）

一个基于纯 Go 标准库（`net/http`，零第三方依赖）的内容社区后端：话题（Topic）、标签（Tag）、内容-标签关联（ContentTag）、关注（Follow）四类实体，支持话题状态机流转、标签使用次数统计、关注关系管理与多维统计。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR 覆盖
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/topics | 创建话题 |
| GET | /api/topics | 分页列表（category/status/keyword 筛选） |
| GET | /api/topics/{id} | 话题详情 |
| PUT | /api/topics/{id} | 更新话题 |
| PATCH | /api/topics/{id}/status | 状态流转（open/closed/archived） |
| DELETE | /api/topics/{id} | 删除话题（有关注者则拒绝） |
| POST | /api/tags | 创建标签 |
| GET | /api/tags | 分页列表（按使用次数降序） |
| GET | /api/tags/top | 使用次数 Top N |
| GET | /api/tags/{id} | 标签详情 |
| PUT | /api/tags/{id} | 更新标签 |
| DELETE | /api/tags/{id} | 删除标签（级联清理关联） |
| POST | /api/content-tags | 为内容打标签（累加使用次数） |
| DELETE | /api/content-tags/{id} | 解除关联（递减使用次数） |
| GET | /api/content-tags/by-content/{contentID} | 内容关联的标签 |
| GET | /api/content-tags/by-tag/{tagID} | 标签关联的内容 |
| POST | /api/follows | 关注话题 |
| GET | /api/follows | 按 topic_id / user_id 查关注 |
| DELETE | /api/follows | 取消关注 |
| GET | /api/stats/topics | 话题统计（按状态分布、关注总量） |
| GET | /api/stats/top-followed | 关注数 Top N 话题 |

## 状态机

话题状态流转：`open → closed`、`open → archived`、`closed → archived`。

## 统一响应

```json
{ "code": 0, "message": "ok", "data": { } }
```
