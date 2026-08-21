# shortvideo

短视频社区后端服务，纯 Go 标准库实现。

## 运行

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/users | 创建用户 |
| GET | /api/users | 用户列表（keyword/status + 分页） |
| GET | /api/users/{id} | 获取用户 |
| PUT | /api/users/{id} | 更新用户 |
| DELETE | /api/users/{id} | 删除用户 |
| POST | /api/videos | 发布视频 |
| GET | /api/videos | 视频列表（category/author_id/status/keyword + 分页） |
| GET | /api/videos/{id} | 获取视频 |
| PUT | /api/videos/{id} | 更新视频 |
| DELETE | /api/videos/{id} | 删除视频 |
| POST | /api/videos/{id}/views | 观看数+1 |
| POST | /api/videos/{id}/status | 视频状态流转 |
| POST | /api/videos/batch-status | 批量更新视频状态 |
| POST | /api/likes | 点赞 |
| DELETE | /api/likes?video_id=&user_id= | 取消点赞 |
| GET | /api/videos/{id}/likes | 视频点赞列表 |
| GET | /api/users/{id}/likes | 用户点赞列表 |
| POST | /api/comments | 发表评论 |
| GET | /api/videos/{id}/comments | 视频评论列表（分页） |
| DELETE | /api/comments/{id}?user_id= | 删除评论（校验归属） |
| POST | /api/follows | 关注 |
| DELETE | /api/follows?follower_id=&following_id= | 取消关注 |
| GET | /api/users/{id}/followers | 粉丝列表 |
| GET | /api/users/{id}/following | 关注列表 |
| GET | /api/stats/top-liked-videos?n= | 点赞TOP N |
| GET | /api/stats/top-viewed-videos?n= | 播放TOP N |
| GET | /api/stats/category-stats | 按分类统计视频数 |
| GET | /api/stats/top-authors?n= | 作者粉丝排行 |
| GET | /api/stats/overview | 全局概览统计 |
| GET | /api/stats/author-videos | 作者发视频数排行 |
| GET | /api/stats/video-status | 视频状态分布统计 |
| GET | /api/users/{id}/stats | 用户粉丝/关注数 |
