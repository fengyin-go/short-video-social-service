# Bug
视频导出请求取消后仍会重试，并可能把任务保存成完成或重试中。

# Trigger
启动一次导出，在首轮转码返回临时错误时取消调用上下文，再读取任务状态与转码调用次数。

# Error
`cancelled export returned <nil>, want context.Canceled`
