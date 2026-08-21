# Bug
奖励结算把资格拒绝当成可重试错误，预留积分未回滚；临时错误重试成功后仍返回首轮错误。

# Trigger
先结算一次资格拒绝的奖励，再结算一次首轮临时失败、次轮成功的奖励，检查调用次数和余额。

# Error
`business rejection returned err=creator is not eligible calls=2, want error and one call`
