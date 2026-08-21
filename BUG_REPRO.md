# Bug
推荐批次的字节切片被调用方、缓存和异步导出共同持有，后续写入会改坏已提交内容。

# Trigger
提交第一批内容并阻塞导出，修改原输入后放行导出，再分别读取缓存和导出结果。

# Error
`cached first feed changed to "XYip-a"`
