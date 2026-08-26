# Seismic Waveform Service (032)

纯 Go 地震台网波形处理与事件关联服务。服务接收 miniSEED 二进制记录，保留原始摘要，执行质量控制、STA/LTA 触发检测、跨台站时间窗关联，并通过目录状态机发布事件。

## 快速开始

```bash
make test
make run
curl http://localhost:8080/healthz
```

`POST /api/v1/waveforms/ingest` 的 body 为 miniSEED 固定头 + 16-bit big-endian 样本；`scripts/smoke.sh` 会生成一个内存中的模拟记录并完成 ingest、quality、trigger、associate、publish 闭环。

## 模块

- `internal/miniseed`: 固定数据头、端序、采样率因子/乘数、质量字节、坏块隔离。
- `internal/quality`: 缺口/重复/削波/平线/异常采样率规则及可追溯报告。
- `internal/trigger`: 有边界 STA/LTA、阈值、去抖和冷却。
- `internal/association`: 时间窗聚类、台站数量和置信度解释。
- `internal/waveform`: 大窗口上限、缺口策略、重采样、去趋势、归一化和索引。
- `internal/archive`: 内容摘要寻址、manifest 和哈希校验。
- `internal/seedlink`、`internal/simulator`: SeedLink-like 长连接接口及离线回放。

## API

OpenAPI 规范见 `api/openapi.yaml`，机器接口包括 networks、stations、channels、waveforms、quality-reports、triggers、events，以及 `/events/{id}/publish` 和 `/events/{id}/explain`。

## 生产约束

请求体默认上限 32 MiB，窗口查询需显式 `start/end` 并受样本数上限保护；原始 segment 不覆盖，重处理通过递增 `Version` 产生新摘要。服务支持 SIGTERM 优雅关闭，容器和 K8s 探针使用 `/healthz`、`/readyz`。
