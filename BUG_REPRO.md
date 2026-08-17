# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

关机过程中离线补传还在往业务库里写数据，请帮我修复。

终端离线期间缓存的事件还在待补传队列里（pending=1）。此时服务开始关闭、补传用的上下文已经取消，但这一轮补传仍然把事件投递了出去：火情工单被真的创建，事件被标成 sent。也就是说关机流程里仍在产生业务副作用，重启后运维根本分不清哪些缓存已经投递过。

期望：上下文取消后，本轮补传不得再投递任何缓存事件，事件保持 pending，不产生业务副作用，也不触发“需人工接管”的告警；等平台恢复后再补传时，同一事件仍然只被投递一次。修复后请保证 go test -timeout=120s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t013-03
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t013-03.git
- parent SHA：2d1246fe97c0b3529eda0448d3a51ce48cab0059

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t013-03.git bug-repro
cd bug-repro
git checkout --detach 2d1246fe97c0b3529eda0448d3a51ce48cab0059
go test ./internal/service -run "^TestOfflineProcessSkipsWorkAfterCancel$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestOfflineProcessSkipsWorkAfterCancel$" -count=1 -v
=== RUN   TestOfflineProcessSkipsWorkAfterCancel
    offline_cancel_test.go:32: outbox after a cancelled replay = {Total:1 Pending:0 Sent:1 Failed:0}, want the event still pending
--- FAIL: TestOfflineProcessSkipsWorkAfterCancel (0.01s)
FAIL
FAIL	qilianpatrol/internal/service	0.044s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestOfflineProcessSkipsWorkAfterCancel$" -count=1 -v
=== RUN   TestOfflineProcessSkipsWorkAfterCancel
    offline_cancel_test.go:32: outbox after a cancelled replay = {Total:1 Pending:0 Sent:1 Failed:0}, want the event still pending
--- FAIL: TestOfflineProcessSkipsWorkAfterCancel (0.00s)
FAIL
FAIL	qilianpatrol/internal/service	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/service -run '^TestOfflineProcessSkipsWorkAfterCancel$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./...、go vet ./... 与 gofmt -l . 干净
已取消上下文下补传：pending 保持 1、无火情被创建、无 offline_failure 告警；恢复后再补传恰好投递一次；既有重试与告警测试保持通过
