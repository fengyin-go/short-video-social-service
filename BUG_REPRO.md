# Bug
缩略图构建 panic 后，已标记 ready 的半成品仍留在缓存，后续读取把它当成完整对象。

# Trigger
先生成一个会在解码尾部 panic 的缩略图，再读取同一视频，随后生成并读取一个正常视频。

# Error
`partial thumbnail remained readable: panicked=false ok=true`
