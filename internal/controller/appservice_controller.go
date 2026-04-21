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

package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	demov1 "my.domain/demo/api/v1"
)

// AppServiceReconciler reconciles a AppService object
type AppServiceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=demo.my.domain,resources=appservices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=demo.my.domain,resources=appservices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=demo.my.domain,resources=appservices/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list

const (
	// FinalizerName 是 AppService 的 finalizer 名称
	FinalizerName = "appservices.demo.my.domain"
)

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *AppServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. 获取 AppService 对象
	appService := &demov1.AppService{}
	if err := r.Get(ctx, req.NamespacedName, appService); err != nil {
		log.Error(err, "unable to fetch AppService")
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
				log.Error(err, "failed to cleanup owned resources")
				return ctrl.Result{}, err
			}

			// 移除 Finalizer
			controllerutil.RemoveFinalizer(appService, FinalizerName)
			if err := r.Update(ctx, appService); err != nil {
				log.Error(err, "failed to remove finalizer")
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
			log.Error(err, "failed to add finalizer")
			return ctrl.Result{}, err
		}
		// 更新后重新获取最新对象
		if err := r.Get(ctx, req.NamespacedName, appService); err != nil {
			return ctrl.Result{}, err
		}
	}

	// ==================== 业务逻辑：创建/更新 Deployment ====================
	deployName := appService.Name

	replicas := int32(1)
	if appService.Spec.Replicas != nil {
		replicas = *appService.Spec.Replicas
	}

	port := int32(8080)
	if appService.Spec.Port != nil {
		port = *appService.Spec.Port
	}

	deploy := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: deployName, Namespace: appService.Namespace}, deploy)
	if err != nil && client.IgnoreNotFound(err) != nil {
		return ctrl.Result{}, err
	}

	if client.IgnoreNotFound(err) == nil {
		// Deployment 已存在，更新
		deploy.Spec.Replicas = &replicas
		// 确保容器数组有元素
		if len(deploy.Spec.Template.Spec.Containers) == 0 {
			deploy.Spec.Template.Spec.Containers = []corev1.Container{{}}
		}
		deploy.Spec.Template.Spec.Containers[0].Image = appService.Spec.Image
		deploy.Spec.Template.Spec.Containers[0].Ports = []corev1.ContainerPort{{ContainerPort: port}}
		if err := r.Update(ctx, deploy); err != nil {
			log.Error(err, "unable to update Deployment")
			return ctrl.Result{}, err
		}
		log.Info("Deployment updated", "name", deployName)
	} else {
		// 创建新的 Deployment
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
		log.Info("Deployment created", "name", deployName)
	}

	// 更新 Status
	appService.Status.ObservedReplicas = replicas
	if err := r.Status().Update(ctx, appService); err != nil {
		log.Error(err, "unable to update AppService status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// deleteOwnedResources 删除 AppService 拥有的资源
func (r *AppServiceReconciler) deleteOwnedResources(ctx context.Context, appService *demov1.AppService) error {
	log := logf.FromContext(ctx)

	// 获取同名的 Deployment
	deploy := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{
		Name:      appService.Name,
		Namespace: appService.Namespace,
	}, deploy)

	if err != nil {
		if client.IgnoreNotFound(err) != nil {
			return err
		}
		// Deployment 不存在，无需清理
		log.Info("No owned Deployment found to delete", "name", appService.Name)
		return nil
	}

	// 删除 Deployment
	if err := r.Delete(ctx, deploy); err != nil {
		if client.IgnoreNotFound(err) != nil {
			return err
		}
		log.Info("Owned Deployment already deleted", "name", deploy.Name)
	} else {
		log.Info("Deleted owned Deployment", "name", deploy.Name)
	}

	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *AppServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&demov1.AppService{}).
		Named("appservice").
		Complete(r)
}
