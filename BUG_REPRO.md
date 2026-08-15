# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA，再应用仓库内的可信测试补丁；不要在当前修复结果源码上期待重新出现修复前失败。

## 问题现象

严格模式会静默吞掉申报校验错误并生成成功报告，请帮我修复。

JSON 或 CSV 同时包含合法行和缺 importer、坏日期、零/负重量等非法行时，--strict 只是过滤或警告坏行，LoadFromFile 仍返回 nil error，CLI 继续输出报告并以 0 退出。期望 JSON/CSV 使用一致的结构化校验错误：严格模式返回包含全部坏行的错误和仅含合法行的 ParseResult，CLI 非零退出且不渲染成功报告；非严格模式仍保留现有声明并通过 warnings 完成。

修复后保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-22
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-22.git
- parent SHA：c4f7652e7313ccd594622a87b92762ac9dee6d26

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-22.git bug-repro
cd bug-repro
git checkout --detach c4f7652e7313ccd594622a87b92762ac9dee6d26
git apply ../BENZHI_VALIDATION/trusted-test.patch
go test ./internal/declaration . -run "^(TestLoadFromFileStrictReturnsStructuredValidationErrors|TestLoadFromFileNonStrictKeepsDeclarationsAndWarns|TestRunStrictRejectsInvalidDeclarationsWithoutReport|TestRunNonStrictWarnsAndCompletes)$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/declaration . -run "^(TestLoadFromFileStrictReturnsStructuredValidationErrors|TestLoadFromFileNonStrictKeepsDeclarationsAndWarns|TestRunStrictRejectsInvalidDeclarationsWithoutReport|TestRunNonStrictWarnsAndCompletes)$" -count=1 -v
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors/json
    declaration_test.go:64: strict load succeeded for invalid declarations
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors/csv
    declaration_test.go:64: strict load succeeded for invalid declarations
--- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors (0.01s)
    --- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors/json (0.00s)
    --- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors/csv (0.01s)
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/json
    declaration_test.go:92: ParseResult must expose structured ValidationErrors
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/csv
    declaration_test.go:92: ParseResult must expose structured ValidationErrors
--- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns (0.02s)
    --- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/json (0.00s)
    --- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/csv (0.01s)
FAIL
FAIL	cbamcalc/internal/declaration	0.043s
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport/json
    main_test.go:62: strict CLI returned success for invalid declarations
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport/csv
    main_test.go:62: strict CLI returned success for invalid declarations
--- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport (0.01s)
    --- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport/json (0.01s)
    --- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport/csv (0.00s)
=== RUN   TestRunNonStrictWarnsAndCompletes
=== RUN   TestRunNonStrictWarnsAndCompletes/json
=== RUN   TestRunNonStrictWarnsAndCompletes/csv
--- PASS: TestRunNonStrictWarnsAndCompletes (0.01s)
    --- PASS: TestRunNonStrictWarnsAndCompletes/json (0.00s)
    --- PASS: TestRunNonStrictWarnsAndCompletes/csv (0.01s)
FAIL
FAIL	cbamcalc	0.024s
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
$ go test ./internal/declaration . -run "^(TestLoadFromFileStrictReturnsStructuredValidationErrors|TestLoadFromFileNonStrictKeepsDeclarationsAndWarns|TestRunStrictRejectsInvalidDeclarationsWithoutReport|TestRunNonStrictWarnsAndCompletes)$" -count=1 -v
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors/json
    declaration_test.go:64: strict load succeeded for invalid declarations
=== RUN   TestLoadFromFileStrictReturnsStructuredValidationErrors/csv
    declaration_test.go:64: strict load succeeded for invalid declarations
--- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors (0.06s)
    --- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors/json (0.05s)
    --- FAIL: TestLoadFromFileStrictReturnsStructuredValidationErrors/csv (0.01s)
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/json
    declaration_test.go:92: ParseResult must expose structured ValidationErrors
=== RUN   TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/csv
    declaration_test.go:92: ParseResult must expose structured ValidationErrors
--- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns (0.01s)
    --- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/json (0.00s)
    --- FAIL: TestLoadFromFileNonStrictKeepsDeclarationsAndWarns/csv (0.00s)
FAIL
FAIL	cbamcalc/internal/declaration	0.244s
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport/json
    main_test.go:62: strict CLI returned success for invalid declarations
=== RUN   TestRunStrictRejectsInvalidDeclarationsWithoutReport/csv
    main_test.go:62: strict CLI returned success for invalid declarations
--- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport (0.07s)
    --- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport/json (0.06s)
    --- FAIL: TestRunStrictRejectsInvalidDeclarationsWithoutReport/csv (0.01s)
=== RUN   TestRunNonStrictWarnsAndCompletes
=== RUN   TestRunNonStrictWarnsAndCompletes/json
=== RUN   TestRunNonStrictWarnsAndCompletes/csv
--- PASS: TestRunNonStrictWarnsAndCompletes (0.01s)
    --- PASS: TestRunNonStrictWarnsAndCompletes/json (0.01s)
    --- PASS: TestRunNonStrictWarnsAndCompletes/csv (0.00s)
FAIL
FAIL	cbamcalc	0.252s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

JSON/CSV strict 聚合并返回结构化 ValidationErrors、保留合法行；CLI strict 非零且无成功报告；non-strict 警告并完成；双架构定向/全量/build/vet 通过。
