# Bug
通知请求取消后调度器仍使用独立上下文重试，任务被标成成功且活动登记没有释放。

# Trigger
首轮通知返回临时错误时取消请求，等待调度结果并检查网关次数、任务状态和活动数。

# Error
`dispatch err=<nil>, want context.Canceled`
