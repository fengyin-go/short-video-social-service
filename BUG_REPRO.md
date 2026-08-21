# Bug
审核批次遇到拒绝项后不再关闭结果通道，后续正常视频丢失，批次等到超时。

# Trigger
依次提交正常、拒绝、正常三个视频，并等待批次收集结果和终态。

# Error
`review returned context deadline exceeded, want rejection without waiting for deadline`
