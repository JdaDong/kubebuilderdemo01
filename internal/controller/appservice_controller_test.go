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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	demov1 "my.domain/demo/api/v1"
)

var _ = Describe("AppService Controller", func() {
	Context("deleteOwnedResources helper function", func() {
		It("should handle non-existent Deployment gracefully", func() {
			// 创建 AppService（不创建关联的 Deployment）
			app := &demov1.AppService{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-no-deploy",
					Namespace: "default",
				},
				Spec: demov1.AppServiceSpec{
					Image: "nginx:latest",
				},
			}
			Expect(k8sClient.Create(ctx, app)).To(Succeed())

			// 清理
			defer func() {
				k8sClient.Delete(ctx, app)
			}()

			// 调用 deleteOwnedResources（Deployment 不存在）
			controllerReconciler := &AppServiceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			err := controllerReconciler.deleteOwnedResources(ctx, app)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should delete existing Deployment", func() {
			resourceName := "test-delete-deploy"

			// 创建带 Finalizer 的 AppService
			replicas := int32(1)
			app := &demov1.AppService{
				ObjectMeta: metav1.ObjectMeta{
					Name:       resourceName,
					Namespace:  "default",
					Finalizers: []string{FinalizerName},
				},
				Spec: demov1.AppServiceSpec{
					Image:    "nginx:latest",
					Replicas: &replicas,
				},
			}
			Expect(k8sClient.Create(ctx, app)).To(Succeed())

			// 创建关联的 Deployment
			deploy := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: "default",
					OwnerReferences: []metav1.OwnerReference{
						*metav1.NewControllerRef(app, appsv1.SchemeGroupVersion.WithKind("AppService")),
					},
				},
				Spec: appsv1.DeploymentSpec{
					Replicas: &replicas,
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{"app": resourceName},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{"app": resourceName},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "app",
									Image: "nginx:latest",
								},
							},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, deploy)).To(Succeed())

			// 清理
			defer func() {
				k8sClient.Delete(ctx, app)
			}()

			// 调用 deleteOwnedResources
			controllerReconciler := &AppServiceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			err := controllerReconciler.deleteOwnedResources(ctx, app)
			Expect(err).NotTo(HaveOccurred())

			// 验证 Deployment 被删除
			typeNamespacedName := types.NamespacedName{
				Name:      resourceName,
				Namespace: "default",
			}
			Eventually(func() bool {
				err := k8sClient.Get(ctx, typeNamespacedName, &appsv1.Deployment{})
				return client.IgnoreNotFound(err) != nil
			}, timeout).Should(BeFalse())
		})

		It("should handle already deleted Deployment gracefully", func() {
			resourceName := "test-already-deleted"

			// 创建 AppService
			replicas := int32(1)
			app := &demov1.AppService{
				ObjectMeta: metav1.ObjectMeta{
					Name:       resourceName,
					Namespace:  "default",
					Finalizers: []string{FinalizerName},
				},
				Spec: demov1.AppServiceSpec{
					Image:    "nginx:latest",
					Replicas: &replicas,
				},
			}
			Expect(k8sClient.Create(ctx, app)).To(Succeed())

			// 清理
			defer func() {
				k8sClient.Delete(ctx, app)
			}()

			// 调用 deleteOwnedResources 两次（第二次 Deployment 已不存在）
			controllerReconciler := &AppServiceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			// 第一次调用
			err := controllerReconciler.deleteOwnedResources(ctx, app)
			Expect(err).NotTo(HaveOccurred())

			// 第二次调用（Deployment 已不存在）
			err = controllerReconciler.deleteOwnedResources(ctx, app)
			Expect(err).NotTo(HaveOccurred())
		})
	})

	Context("Finalizer helper functions", func() {
		It("should check if finalizer exists", func() {
			appWithFinalizer := &demov1.AppService{
				ObjectMeta: metav1.ObjectMeta{
					Finalizers: []string{FinalizerName},
				},
			}
			Expect(controllerutil.ContainsFinalizer(appWithFinalizer, FinalizerName)).To(BeTrue())

			appWithoutFinalizer := &demov1.AppService{}
			Expect(controllerutil.ContainsFinalizer(appWithoutFinalizer, FinalizerName)).To(BeFalse())
		})

		It("should add and remove finalizer", func() {
			app := &demov1.AppService{}

			// 添加 Finalizer
			controllerutil.AddFinalizer(app, FinalizerName)
			Expect(controllerutil.ContainsFinalizer(app, FinalizerName)).To(BeTrue())

			// 移除 Finalizer
			controllerutil.RemoveFinalizer(app, FinalizerName)
			Expect(controllerutil.ContainsFinalizer(app, FinalizerName)).To(BeFalse())
		})
	})

	Context("Reconcile basic functionality", func() {
		It("should handle non-existent AppService gracefully", func() {
			controllerReconciler := &AppServiceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			req := reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "non-existent",
					Namespace: "default",
				},
			}

			_, err := controllerReconciler.Reconcile(context.Background(), req)
			// Should return nil error for NotFound
			Expect(err).To(BeNil())
		})
	})
})
