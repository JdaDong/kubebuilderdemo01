# 测试命令输出

## 执行命令

```bash
make test
```

## 输出结果

```
"/Users/jiangdadong/CodeBuddy/kubebuilderdemo01/bin/controller-gen" rbac:roleName=manager-role crd webhook paths="./..." output:crd:artifacts:config=config/crd/bases

"/Users/jiangdadong/CodeBuddy/kubebuilderdemo01/bin/controller-gen" object:headerFile="hack/boilerplate.go.txt" paths="./..."
go fmt ./...
go vet ./...
Setting up envtest binaries for Kubernetes version 1.35...
/Users/jiangdadong/CodeBuddy/kubebuilderdemo01/bin/k8s/1.35.0-darwin-arm64KUBEBUILTER_ASSETS="/Users/jiangdadong/CodeBuddy/kubebuilderdemo01/bin/k8s/1.35.0-darwin-arm64" go test $(go list ./... | grep -v /e2e) -coverprofile cover.out
	my.domain/demo/api/v1		coverage: 0.0% of statements
	my.domain/demo/cmd		coverage: 0.0% of statements
ok  	my.domain/demo/internal/controller	6.638s	coverage: 21.1% of statements
ok  	my.domain/demo/internal/webhook/v1	4.320s	coverage: 94.0% of statements
	my.domain/demo/test/utils		coverage: 0.0% of statements
```

## 测试覆盖率汇总

| 模块 | 覆盖率 |
|------|--------|
| api/v1 | 0.0% |
| cmd | 0.0% |
| internal/controller | 21.1% |
| internal/webhook/v1 | 94.0% |
| test/utils | 0.0% |

## 状态

✅ 所有测试通过
