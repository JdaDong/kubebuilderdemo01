/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	demov1 "my.domain/demo/api/v1"
)

// nolint:unused
// log is for logging in this package.
var appservicelog = logf.Log.WithName("appservice-resource")

// SetupAppServiceWebhookWithManager registers the webhook for AppService in the manager.
func SetupAppServiceWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &demov1.AppService{}).
		WithValidator(&AppServiceCustomValidator{}).
		WithDefaulter(&AppServiceCustomDefaulter{}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-demo-my-domain-v1-appservice,mutating=true,failurePolicy=fail,sideEffects=None,groups=demo.my.domain,resources=appservices,verbs=create;update,versions=v1,name=mappservice-v1.kb.io,admissionReviewVersions=v1

// AppServiceCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind AppService when those are created or updated.
type AppServiceCustomDefaulter struct {
}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind AppService.
func (d *AppServiceCustomDefaulter) Default(_ context.Context, obj *demov1.AppService) error {
	appservicelog.Info("Defaulting for AppService", "name", obj.GetName())

	// 设置默认值
	if obj.Spec.Replicas == nil {
		replicas := int32(1)
		obj.Spec.Replicas = &replicas
		appservicelog.Info("Set default replicas to 1", "name", obj.GetName())
	}

	if obj.Spec.Port == nil {
		port := int32(8080)
		obj.Spec.Port = &port
		appservicelog.Info("Set default port to 8080", "name", obj.GetName())
	}

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: If you want to customise the 'path', use the flags '--defaulting-path' or '--validation-path'.
// +kubebuilder:webhook:path=/validate-demo-my-domain-v1-appservice,mutating=false,failurePolicy=fail,sideEffects=None,groups=demo.my.domain,resources=appservices,verbs=create;update,versions=v1,name=vappservice-v1.kb.io,admissionReviewVersions=v1

// AppServiceCustomValidator struct is responsible for validating the AppService resource
// when it is created, updated, or deleted.
type AppServiceCustomValidator struct {
}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type AppService.
func (v *AppServiceCustomValidator) ValidateCreate(_ context.Context, obj *demov1.AppService) (admission.Warnings, error) {
	appservicelog.Info("Validation for AppService upon creation", "name", obj.GetName())

	// 验证 image 字段
	if err := validateImage(obj.Spec.Image); err != nil {
		return nil, err
	}

	// 验证 replicas
	if err := validateReplicas(obj.Spec.Replicas); err != nil {
		return nil, err
	}

	// 验证 port
	if err := validatePort(obj.Spec.Port); err != nil {
		return nil, err
	}

	// 验证 metadata.name
	if errs := validation.IsDNS1123Subdomain(obj.GetName()); len(errs) > 0 {
		return nil, fmt.Errorf("invalid name: %s (must be a valid DNS subdomain)", obj.GetName())
	}

	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type AppService.
func (v *AppServiceCustomValidator) ValidateUpdate(_ context.Context, oldObj, newObj *demov1.AppService) (admission.Warnings, error) {
	appservicelog.Info("Validation for AppService upon update", "name", newObj.GetName())

	// 验证 image 字段
	if err := validateImage(newObj.Spec.Image); err != nil {
		return nil, err
	}

	// 验证 replicas
	if err := validateReplicas(newObj.Spec.Replicas); err != nil {
		return nil, err
	}

	// 验证 port
	if err := validatePort(newObj.Spec.Port); err != nil {
		return nil, err
	}

	// 验证名称不可更改
	if oldObj.GetName() != newObj.GetName() {
		return nil, fmt.Errorf("metadata.name is immutable")
	}

	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type AppService.
func (v *AppServiceCustomValidator) ValidateDelete(_ context.Context, obj *demov1.AppService) (admission.Warnings, error) {
	appservicelog.Info("Validation for AppService upon deletion", "name", obj.GetName())

	// 删除时验证：如果名称以 "protected-" 开头，禁止删除
	if strings.HasPrefix(obj.GetName(), "protected-") {
		return nil, fmt.Errorf("resources with name prefix 'protected-' cannot be deleted")
	}

	return nil, nil
}

// validateImage 验证镜像字段
func validateImage(image string) error {
	if image == "" {
		return fmt.Errorf("spec.image is required")
	}
	// 检查是否包含非法字符
	if strings.Contains(image, " ") {
		return fmt.Errorf("spec.image contains invalid characters: %s", image)
	}
	return nil
}

// validateReplicas 验证副本数
func validateReplicas(replicas *int32) error {
	if replicas == nil {
		return nil // 允许为空，webhook 会设置默认值
	}
	if *replicas < 1 || *replicas > 100 {
		return fmt.Errorf("spec.replicas must be between 1 and 100, got: %d", *replicas)
	}
	return nil
}

// validatePort 验证端口
func validatePort(port *int32) error {
	if port == nil {
		return nil // 允许为空，webhook 会设置默认值
	}
	if *port < 1 || *port > 65535 {
		return fmt.Errorf("spec.port must be between 1 and 65535, got: %d", *port)
	}
	return nil
}
