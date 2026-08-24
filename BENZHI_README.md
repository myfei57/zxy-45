# TunnelOps 隧道机电设备监控与通风控制平台

TunnelOps 是公路隧道的机电设备监控与通风控制平台：CO/VI 检测器按周期采样并
落盘，通风策略按浓度与交通流量控制射流风机的启停与方向，火灾联动触发排烟风机
反转与车道指示禁行，照明按时段分组控制，巡检按周期记录，全部操作写入审计。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/tunnelops -addr :18045 -data ./data
```

健康检查：`curl http://localhost:18045/healthz`

## Docker

```bash
bash build_benzhi_docker.sh tunnelops linux/amd64
docker run --rm -p 18045:18045 tunnelops bash -c 'go run ./cmd/tunnelops -addr :18045 -data /tmp/data'
```
