# Bug
发布重试更换幂等键造成重复副作用，首轮延迟回调还能把成功终态覆盖成处理中。

# Trigger
让第一次发布已生效但丢失回执，第二次重试成功后再送达首轮回调，比较外部次数、列表和详情。

# Error
`external publish effects=2, want 1`
