## 參考

- https://app.gointerview.dev/challenge/2
- https://haren.medium.com/72%E5%B0%8F%E6%99%82%E5%AD%B8%E7%BF%92golang-learn-go-in-72-hours-%E6%8E%A8%E8%96%A6%E8%B3%87%E6%BA%90-f810c70d9dd1

## 提交前驗證

專案使用 `.golangci.yml` 執行靜態分析與格式檢查，pre-commit hook 也會執行 `go test ./...`。

第一次設定時，請安裝 golangci-lint v2，並啟用專案 hook：

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
git config core.hooksPath .githooks
```

若驗證未通過，請依訊息修正；格式檢查可使用 `golangci-lint fmt`，再重新提交。

