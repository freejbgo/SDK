Windows PC：安装主控并执行 install.sh（或 Docker sdkpack）后，本目录应含 shield.dll、libclink.dll 及对应 .h。
SessionURL 在安装打包时写入主控地址；InstanceID 仍按文档在集成时 -ldflags 注入（clink 单参模式）。
若包内仅有本说明，请在安装机重跑：SHIELD_SDK_SESSION_URL=https://你的主控/v1/session docker build -f deploy/Dockerfile --target sdkpack .