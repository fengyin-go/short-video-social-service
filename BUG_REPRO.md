# Bug
分片句柄在循环结束前不释放，第三个分片开始时耗尽；延迟提交覆盖错误并保留部分数据。

# Trigger
用容量为两个句柄的池连续处理四个分片，随后检查批次计数、提交内容和打开句柄数。

# Error
`batch=model.UploadBatch{ID:"upload-4", State:"succeeded", Processed:2, LastError:""}, want succeeded/4`
