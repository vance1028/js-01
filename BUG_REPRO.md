# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

巡检计划查询结果会被调用方的临时调整反向影响：客户端修改一次返回的 cabin_order 后，再次查询同一计划时已保存顺序也发生了变化。请修复这个问题，保证读取结果可独立修改，同时保持现有巡检轮转和持久化行为。

## 含 Bug 版本

- 仓库：vance1028/js-01
- 仓库地址：https://github.com/vance1028/js-01.git
- parent SHA：1f8081edda1aeac516262ac4ad51696fe45cff5b

## 复现步骤

```bash
git clone -- https://github.com/vance1028/js-01.git bug-repro
cd bug-repro
git checkout --detach 1f8081edda1aeac516262ac4ad51696fe45cff5b
go test ./internal/store -run TestInspectionPlanReadIsIsolatedFromStoredOrder -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/store -run TestInspectionPlanReadIsIsolatedFromStoredOrder -count=1 -v
=== RUN   TestInspectionPlanReadIsIsolatedFromStoredOrder
    inspection_plan_isolation_test.go:30: stored cabin order changed through a read result: [changed-by-caller cabin-2 cabin-3]
--- FAIL: TestInspectionPlanReadIsIsolatedFromStoredOrder (0.00s)
FAIL
FAIL	dispatch.ejinabanner/internal/store	0.002s
FAIL

```

stderr：

```text
warning: internal/store/inspection_plan_isolation_test.go has type 100755, expected 100644
warning: internal/store/inspection_plan_isolation_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/store -run TestInspectionPlanReadIsIsolatedFromStoredOrder -count=1 -v
=== RUN   TestInspectionPlanReadIsIsolatedFromStoredOrder
    inspection_plan_isolation_test.go:30: stored cabin order changed through a read result: [changed-by-caller cabin-2 cabin-3]
--- FAIL: TestInspectionPlanReadIsIsolatedFromStoredOrder (0.01s)
FAIL
FAIL	dispatch.ejinabanner/internal/store	0.222s
FAIL

```

stderr：

```text
warning: internal/store/inspection_plan_isolation_test.go has type 100755, expected 100644
warning: internal/store/inspection_plan_isolation_test.go has type 100755, expected 100644

```

## 通过条件

定向测试证明调用方修改查询结果不会改变已保存计划；internal/store 相关测试和 go test ./... 全部通过，现有巡检轮转与持久化行为无回归。
