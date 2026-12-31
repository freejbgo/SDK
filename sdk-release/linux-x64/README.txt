Linux PC（x86_64）
------------------
libclink.so — clink 兼容：clinkStart(密钥)，推荐使用双参时用运营提供的带 Shield_Init 的构建（本包以 libclink.so 为主）

将 libclink.so 放在游戏可执行文件同目录，或加入 LD_LIBRARY_PATH。

示例（单参 clink）：
  int code = clinkStart("sk-your-key");
  if (code == 150) { int port = dunGetCurrentTCPPort(0); /* connect 127.0.0.1:port */ }

返回值与排错见 docs/sdk-integration-guide.md 第 2、4 节。
运营分发包内 .so 已写入该环境的 SessionURL；你仍须传入正确密钥（双参 Shield 时另传实例 UUID）。