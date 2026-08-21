# Bug
请求元数据对象归池时未清身份，异步审计继续读取复用对象，两个连续请求互相污染用户与租户。

# Trigger
阻塞 A 请求的审计并结束请求，立即处理未带租户的 B 请求，再放行 A 的审计。

# Error
`missing-tenant request returned response=model.RequestMeta{UserID:"bob", Tenant:"team-a"} err=<nil>`
