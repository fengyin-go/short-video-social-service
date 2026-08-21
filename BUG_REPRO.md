# Bug
缺少审核策略时 typed-nil 被当成有效策略并放行，随后写入策略时 nil map 引发 panic。

# Trigger
先审核一个未配置频道，再为同一频道配置禁用词并审核命中该词的标题。

# Error
`missing policy silently allowed the first review`; `configuring policy panicked after the default review`
