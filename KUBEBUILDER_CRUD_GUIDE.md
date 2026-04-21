# KubeBuilder 构建 CRD 实践指南

## 概述

本文档记录了使用 KubeBuilder 构建 Custom Resource Definition (CRD) 的完整过程。

## 环境信息

- **操作系统**: macOS (darwin/arm64)
- **Go 版本**: go1.26.2
- **KubeBuilder 版本**: v4.13.1
- **Kubernetes 版本**: 1.35.0

## 安装 KubeBuilder

### 方式一：使用 Homebrew（推荐）

```bash
brew install kubebuilder
# 或
brew install kubernetes-sigs/tap/kubebuilder
```

验证安装：

```bash
$ kubebuilder version
KubeBuilder:          v4.13.1
Kubernetes:           1.35.0
Git Commit:           1c484f91df846970e72b0344cca86c5c98845ea8
Build Date:           2026-03-24T15:42:20Z
Go OS/Arch:           darwin/arm64
```

### 方式二：使用官方安装脚本

```bash
curl -L -o /tmp/kubebuilder.tar.gz "https://go.kubebuilder.io/dl/latest/darwin/arm64"
tar -xzf /tmp/kubebuilder.tar.gz -C /tmp/
mv /tmp/kubebuilder-v* /tmp/kubebuilder
export PATH=$PATH:/tmp/kubebuilder/bin
```

## 项目初始化

### 1. 创建项目目录并初始化

```bash
mkdir kubebuilderdemo01
cd kubebuilderdemo01

# 初始化项目
kubebuilder init --domain my.domain --repo my.domain/demo
```

**参数说明**：
- `--domain`: API 组域名，用于生成完整的 GroupVersionKind (GVK)
- `--repo`: Go 模块路径

### 2. 创建 API 和 CRD

```bash
kubebuilder create api \
  --group demo \
  --version v1 \
  --kind AppService \
  --namespaced=true \
  --controller=false \
  --resource=true \
  --make=false
```

**参数说明**：
- `--group`: API 组名
- `--version`: API 版本
- `--kind`: 资源类型名称
- `--namespaced`: 是否为命名空间级别资源（true 表示会创建在特定命名空间中）
- `--controller`: 是否同时创建 Controller
- `--resource`: 是否创建 Resource 定义
- `--make`: 是否自动运行 make generate

### 3. 生成 CRD Manifest

```bash
make manifests
```

此命令会下载 controller-gen 工具并生成 CRD YAML 文件到 `config/crd/bases/` 目录。

## 项目结构

```
kubebuilderdemo01/
├── api/
│   └── v1/
│       ├── appservice_types.go      # CRD 类型定义
│       └── groupversion_info.go     # GroupVersion 信息
├── bin/
│   └── controller-gen              # 代码生成工具
├── cmd/
│   └── main.go                      # 程序入口
├── config/
│   ├── crd/
│   │   └── bases/
│   │       └── demo.my.domain_appservices.yaml  # CRD YAML
│   ├── rbac/                        # RBAC 配置文件
│   ├── manager/                     # Manager 配置
│   ├── samples/                     # 示例资源
│   └── default/                     # 默认配置
├── go.mod
├── go.sum
├── Makefile
└── PROJECT                          # 项目元数据
```

## 定义 CRD 类型

编辑 `api/v1/appservice_types.go` 文件：

```go
package v1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AppServiceSpec defines the desired state of AppService
type AppServiceSpec struct {
    // foo is an example field of AppService.
    // +optional
    Foo *string `json:"foo,omitempty"`
}

// AppServiceStatus defines the observed state of AppService.
type AppServiceStatus struct {
    // conditions represent the current state of the AppService resource.
    // +listType=map
    // +listMapKey=type
    // +optional
    Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// AppService is the Schema for the appservices API
type AppService struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitzero"`

    // spec defines the desired state of AppService
    // +required
    Spec AppServiceSpec `json:"spec"`

    // status defines the observed state of AppService
    // +optional
    Status AppServiceStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// AppServiceList contains a list of AppService
type AppServiceList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitzero"`
    Items           []AppService `json:"items"`
}

func init() {
    SchemeBuilder.Register(&AppService{}, &AppServiceList{})
}
```

### 常用 Markers

| Marker | 用途 |
|--------|------|
| `+kubebuilder:object:root=true` | 标记为根 CR 对象 |
| `+kubebuilder:subresource:status` | 启用 status 子资源 |
| `+optional` | 字段可选 |
| `+required` | 字段必填 |
| `+listType=map` | 列表类型为 map |
| `+listMapKey=type` | 列表 map 的键字段 |

## 生成的 CRD YAML

生成的 CRD 文件位于 `config/crd/bases/demo.my.domain_appservices.yaml`，关键内容：

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: appservices.demo.my.domain
spec:
  group: demo.my.domain
  names:
    kind: AppService
    plural: appservices
  scope: Namespaced
  versions:
    - name: v1
      served: true
      storage: true
      subresources:
        status: {}
```

## 常用命令

| 命令 | 说明 |
|------|------|
| `make manifests` | 生成 CRD 等 Kubernetes 资源 YAML |
| `make generate` | 生成 DeepCopy 等代码 |
| `make install` | 安装 CRD 到当前 Kubernetes 集群 |
| `make run` | 本地运行 Controller |
| `make docker-build` | 构建 Docker 镜像 |

## 应用示例

### 创建自定义资源

```yaml
apiVersion: demo.my.domain/v1
kind: AppService
metadata:
  name: my-appservice
spec:
  foo: "hello world"
```

### 应用 CRD 和资源

```bash
# 安装 CRD 到集群
kubectl apply -f config/crd/bases/

# 创建示例资源
kubectl apply -f config/samples/

# 查看 CRD
kubectl get crd | grep appservices

# 查看自定义资源
kubectl get appservices
```

## Webhook（验证和默认值）

### 什么是 Webhook？

Webhook 是 Kubernetes 提供的一种扩展机制，用于在资源创建/更新/删除时执行自定义逻辑：

| 类型 | 说明 |
|------|------|
| **MutatingWebhook** | 修改资源（设置默认值） |
| **ValidatingWebhook** | 验证资源（拒绝不合法的请求） |

### 创建 Webhook

```bash
kubebuilder create webhook \
  --group demo \
  --version v1 \
  --kind AppService \
  --defaulting \
  --programmatic-validation \
  --make=false
```

### Defaulting Webhook 实现

```go
type AppServiceCustomDefaulter struct{}

func (d *AppServiceCustomDefaulter) Default(_ context.Context, obj *demov1.AppService) error {
    // 设置默认副本数
    if obj.Spec.Replicas == nil {
        replicas := int32(1)
        obj.Spec.Replicas = &replicas
    }
    // 设置默认端口
    if obj.Spec.Port == nil {
        port := int32(8080)
        obj.Spec.Port = &port
    }
    return nil
}
```

### Validating Webhook 实现

```go
type AppServiceCustomValidator struct{}

// 创建时验证
func (v *AppServiceCustomValidator) ValidateCreate(_ context.Context, obj *demov1.AppService) (admission.Warnings, error) {
    if obj.Spec.Image == "" {
        return nil, fmt.Errorf("spec.image is required")
    }
    if *obj.Spec.Replicas < 1 || *obj.Spec.Replicas > 100 {
        return nil, fmt.Errorf("spec.replicas must be between 1 and 100")
    }
    return nil, nil
}

// 更新时验证
func (v *AppServiceCustomValidator) ValidateUpdate(_ context.Context, oldObj, newObj *demov1.AppService) (admission.Warnings, error) {
    // 名称不可更改
    if oldObj.GetName() != newObj.GetName() {
        return nil, fmt.Errorf("metadata.name is immutable")
    }
    return nil, nil
}

// 删除时验证
func (v *AppServiceCustomValidator) ValidateDelete(_ context.Context, obj *demov1.AppService) (admission.Warnings, error) {
    // 禁止删除带 protected- 前缀的资源
    if strings.HasPrefix(obj.GetName(), "protected-") {
        return nil, fmt.Errorf("resources with name prefix 'protected-' cannot be deleted")
    }
    return nil, nil
}
```

### 验证规则汇总

| 字段 | 规则 |
|------|------|
| `spec.image` | 不能为空，不能包含空格 |
| `spec.replicas` | 必须在 1-100 之间 |
| `spec.port` | 必须在 1-65535 之间 |
| `metadata.name` | 必须是有效的 DNS 子域名，更新时不可修改 |

### 测试 Webhook

```bash
# 安装 CRD 和 Webhook 配置
make install

# 本地运行（需要 Kubernetes 集群）
make run

# 测试默认值设置
kubectl apply -f - <<EOF
apiVersion: demo.my.domain/v1
kind: AppService
metadata:
  name: test-app
spec:
  image: nginx:latest
EOF
# 查看自动设置的默认值
kubectl get appservice test-app -o jsonpath='{.spec}'

# 测试验证 - 无效镜像
kubectl apply -f - <<EOF
apiVersion: demo.my.domain/v1
kind: AppService
metadata:
  name: test-app
spec:
  image: ""  # 无效！
EOF
# 预期: 被拒绝

# 测试验证 - 无效副本数
kubectl apply -f - <<EOF
apiVersion: demo.my.domain/v1
kind: AppService
metadata:
  name: test-app
spec:
  image: nginx:latest
  replicas: 200  # 无效！
EOF
# 预期: 被拒绝
```

### Webhook 工作流程

```
┌─────────────────────────────────────────────────────────────┐
│                        Kubernetes API                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Mutating Webhook                         │
│  - 设置默认值 (replicas=1, port=8080)                       │
│  - 修改资源对象                                              │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Validating Webhook                        │
│  - 验证字段合法性                                            │
│  - 拒绝不合法的请求                                          │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                       etcd 存储                              │
└─────────────────────────────────────────────────────────────┘
```

## Finalizer（删除保护 + 清理钩子）

### 什么是 Finalizer？

Finalizer 是 Kubernetes 提供的一种删除保护机制。当你在资源上设置 Finalizer 后：

1. **删除请求会被阻止** - Kubernetes 不会立即删除资源，而是设置 `deletionTimestamp`
2. **Controller 收到通知** - Controller 的 Reconcile 被调用，`DeletionTimestamp` 不为零
3. **执行清理逻辑** - Controller 执行清理工作（如删除关联资源）
4. **移除 Finalizer** - 清理完成后，Controller 移除 Finalizer
5. **资源被真正删除** - Kubernetes 才会删除目标资源

### Finalizer 类型定义

编辑 `api/v1/appservice_types.go`：

```go
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:finalizer:Name=appservices.demo.my.domain

type AppService struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitzero"`
    Spec   AppServiceSpec   `json:"spec"`
    Status AppServiceStatus `json:"status,omitzero"`
}
```

### Finalizer Controller 实现

```go
const (
    FinalizerName = "appservices.demo.my.domain"
)

func (r *AppServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := logf.FromContext(ctx)

    // 获取 AppService 对象
    appService := &demov1.AppService{}
    if err := r.Get(ctx, req.NamespacedName, appService); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // ==================== Finalizer 处理 ====================
    // 检查是否被标记删除
    if !appService.ObjectMeta.DeletionTimestamp.IsZero() {
        // 执行清理逻辑
        if controllerutil.ContainsFinalizer(appService, FinalizerName) {
            log.Info("Performing Finalizer cleanup", "name", appService.Name)

            // 清理：删除关联的 Deployment
            if err := r.deleteOwnedResources(ctx, appService); err != nil {
                return ctrl.Result{}, err
            }

            // 移除 Finalizer
            controllerutil.RemoveFinalizer(appService, FinalizerName)
            if err := r.Update(ctx, appService); err != nil {
                return ctrl.Result{}, err
            }
            log.Info("Finalizer cleanup completed", "name", appService.Name)
        }
        return ctrl.Result{}, nil
    }

    // ==================== 添加 Finalizer ====================
    if !controllerutil.ContainsFinalizer(appService, FinalizerName) {
        log.Info("Adding Finalizer", "name", appService.Name)
        controllerutil.AddFinalizer(appService, FinalizerName)
        if err := r.Update(ctx, appService); err != nil {
            return ctrl.Result{}, err
        }
        // 更新后重新获取最新对象
        if err := r.Get(ctx, req.NamespacedName, appService); err != nil {
            return ctrl.Result{}, err
        }
    }

    // ==================== 业务逻辑 ====================
    // ... 创建/更新 Deployment ...
}

// deleteOwnedResources 删除 AppService 拥有的资源
func (r *AppServiceReconciler) deleteOwnedResources(ctx context.Context, appService *demov1.AppService) error {
    log := logf.FromContext(ctx)

    deploy := &appsv1.Deployment{}
    err := r.Get(ctx, types.NamespacedName{
        Name:      appService.Name,
        Namespace: appService.Namespace,
    }, deploy)

    if err != nil {
        if client.IgnoreNotFound(err) != nil {
            return err
        }
        log.Info("No owned Deployment found to delete", "name", appService.Name)
        return nil
    }

    if err := r.Delete(ctx, deploy); err != nil {
        if client.IgnoreNotFound(err) != nil {
            return err
        }
    } else {
        log.Info("Deleted owned Deployment", "name", deploy.Name)
    }

    return nil
}
```

### Finalizer 工作流程

```
正常状态:
┌─────────────────────────────────────────┐
│  AppService                             │
│  Finalizers: ["appservices.demo..."]   │
│  DeletionTimestamp: nil                 │
│                                         │
│  → Controller 正常工作，创建 Deployment  │
└─────────────────────────────────────────┘

删除请求:
┌─────────────────────────────────────────┐
│  AppService                             │
│  Finalizers: ["appservices.demo..."]   │
│  DeletionTimestamp: 2026-04-21T11:53:00Z│
│                                         │
│  → Controller 执行清理（删除 Deployment）│
│  → Controller 移除 Finalizer            │
└─────────────────────────────────────────┘

资源删除:
┌─────────────────────────────────────────┐
│  AppService (已删除)                    │
│                                         │
│  Deployment (已删除)                     │
└─────────────────────────────────────────┘
```

### 测试 Finalizer

```bash
# 部署 AppService
kubectl apply -f config/samples/demo_v1_appservice.yaml

# 查看 Finalizer
kubectl get appservice appservice-sample -o jsonpath='{.metadata.finalizers}'

# 删除 AppService（会触发 Finalizer 清理）
kubectl delete appservice appservice-sample

# 观察清理日志
kubectl logs -l control-plane=controller-manager -c manager
```

## Controller 开发完整指南

### 步骤 1: 创建带 Controller 的 API

```bash
kubebuilder create api \
  --group demo \
  --version v1 \
  --kind AppService \
  --namespaced=true \
  --controller=true \
  --resource=true \
  --make=false
```

### 步骤 2: 定义 CRD 类型

编辑 `api/v1/appservice_types.go`：

```go
package v1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AppServiceSpec 定义期望状态
type AppServiceSpec struct {
    // 容器镜像（必填）
    Image string `json:"image"`

    // 副本数（可选，默认 1）
    Replicas *int32 `json:"replicas,omitempty"`

    // 容器端口（可选，默认 8080）
    Port *int32 `json:"port,omitempty"`
}

// AppServiceStatus 定义实际状态
type AppServiceStatus struct {
    // 实际运行的 Pod 副本数
    ObservedReplicas int32 `json:"observedReplicas,omitempty"`

    // 状态条件
    Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type AppService struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitzero"`

    Spec   AppServiceSpec   `json:"spec"`
    Status AppServiceStatus `json:"status,omitzero"`
}

type AppServiceList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitzero"`
    Items           []AppService `json:"items"`
}

func init() {
    SchemeBuilder.Register(&AppService{}, &AppServiceList{})
}
```

### 步骤 3: 实现 Controller 逻辑

编辑 `internal/controller/appservice_controller.go`：

```go
package controller

import (
    "context"

    appsv1 "k8s.io/api/apps/v1"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/runtime"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    logf "sigs.k8s.io/controller-runtime/pkg/log"

    demov1 "my.domain/demo/api/v1"
)

type AppServiceReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

// RBAC 权限标记
// +kubebuilder:rbac:groups=demo.my.domain,resources=appservices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=demo.my.domain,resources=appservices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list

func (r *AppServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := logf.FromContext(ctx)

    // 1. 获取 AppService 对象
    appService := &demov1.AppService{}
    if err := r.Get(ctx, req.NamespacedName, appService); err != nil {
        log.Error(err, "unable to fetch AppService")
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    deployName := appService.Name

    // 2. 获取配置参数
    replicas := int32(1)
    if appService.Spec.Replicas != nil {
        replicas = *appService.Spec.Replicas
    }

    port := int32(8080)
    if appService.Spec.Port != nil {
        port = *appService.Spec.Port
    }

    // 3. 创建/更新 Deployment
    deploy := &appsv1.Deployment{}
    err := r.Get(ctx, client.NamespacedName{Name: deployName, Namespace: appService.Namespace}, deploy)

    if client.IgnoreNotFound(err) == nil {
        // Deployment 已存在，更新
        deploy.Spec.Replicas = &replicas
        deploy.Spec.Template.Spec.Containers[0].Image = appService.Spec.Image
        deploy.Spec.Template.Spec.Containers[0].Ports = []corev1.ContainerPort{{ContainerPort: port}}
        if err := r.Update(ctx, deploy); err != nil {
            log.Error(err, "unable to update Deployment")
            return ctrl.Result{}, err
        }
    } else {
        // 创建新 Deployment
        deploy = &appsv1.Deployment{
            ObjectMeta: metav1.ObjectMeta{
                Name:      deployName,
                Namespace: appService.Namespace,
                OwnerReferences: []metav1.OwnerReference{
                    *metav1.NewControllerRef(appService, appsv1.SchemeGroupVersion.WithKind("AppService")),
                },
            },
            Spec: appsv1.DeploymentSpec{
                Replicas: &replicas,
                Selector: &metav1.LabelSelector{
                    MatchLabels: map[string]string{"app": appService.Name},
                },
                Template: corev1.PodTemplateSpec{
                    ObjectMeta: metav1.ObjectMeta{
                        Labels: map[string]string{"app": appService.Name},
                    },
                    Spec: corev1.PodSpec{
                        Containers: []corev1.Container{
                            {
                                Name:  "app",
                                Image: appService.Spec.Image,
                                Ports: []corev1.ContainerPort{{ContainerPort: port}},
                            },
                        },
                    },
                },
            },
        }
        if err := r.Create(ctx, deploy); err != nil {
            log.Error(err, "unable to create Deployment")
            return ctrl.Result{}, err
        }
    }

    // 4. 更新 Status
    appService.Status.ObservedReplicas = replicas
    if err := r.Status().Update(ctx, appService); err != nil {
        log.Error(err, "unable to update AppService status")
        return ctrl.Result{}, err
    }

    return ctrl.Result{}, nil
}

func (r *AppServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&demov1.AppService{}).
        Named("appservice").
        Complete(r)
}
```

### 步骤 4: 生成代码和 Manifests

```bash
# 生成 DeepCopy 代码
make generate

# 生成 CRD/RBAC YAML
make manifests
```

### 步骤 5: 运行和测试

```bash
# 安装 CRD 到集群
make install

# 本地运行 Controller
make run

# 或者在另一个终端创建测试资源
kubectl apply -f config/samples/demo_v1_appservice.yaml

# 查看结果
kubectl get appservices
kubectl get deployments
kubectl get pods
```

### 生成的 CRD 完整结构

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: appservices.demo.my.domain
spec:
  group: demo.my.domain
  names:
    kind: AppService
    plural: appservices
  scope: Namespaced
  versions:
    - name: v1
      served: true
      storage: true
      subresources:
        status: {}
      schema:
        openAPIV3Schema:
          properties:
            spec:
              required: [image]
              properties:
                image: {type: string}
                replicas: {type: integer, default: 1}
                port: {type: integer, default: 8080}
            status:
              properties:
                observedReplicas: {type: integer}
                conditions: {type: array}
```

## 总结

通过 KubeBuilder，我们可以：

1. **快速初始化** Kubernetes Operator 项目
2. **自动生成** CRD YAML 文件
3. **规范化** Go 类型定义与 Kubernetes 资源的映射
4. **简化** RBAC、Webhook 等配置
5. **实现 Controller** 业务逻辑，自动编排 Kubernetes 资源

KubeBuilder 大大降低了 Kubernetes 扩展资源开发的门槛，让开发者可以专注于业务逻辑实现。
