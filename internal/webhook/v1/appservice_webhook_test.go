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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	demov1 "my.domain/demo/api/v1"
)

var _ = Describe("AppService Webhook", func() {
	var (
		obj       *demov1.AppService
		oldObj    *demov1.AppService
		validator AppServiceCustomValidator
		defaulter AppServiceCustomDefaulter
		ctx       context.Context
	)

	BeforeEach(func() {
		obj = &demov1.AppService{}
		oldObj = &demov1.AppService{}
		validator = AppServiceCustomValidator{}
		defaulter = AppServiceCustomDefaulter{}
		ctx = context.Background()
	})

	// ==================== Defaulting Webhook 测试 ====================
	Context("When creating AppService under Defaulting Webhook", func() {
		It("should set default replicas to 1 when not specified", func() {
			obj.Spec.Image = "nginx:latest"
			// replicas 未设置

			err := defaulter.Default(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
			Expect(obj.Spec.Replicas).NotTo(BeNil())
			Expect(*obj.Spec.Replicas).To(Equal(int32(1)))
		})

		It("should set default port to 8080 when not specified", func() {
			obj.Spec.Image = "nginx:latest"
			replicas := int32(2)
			obj.Spec.Replicas = &replicas
			// port 未设置

			err := defaulter.Default(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
			Expect(obj.Spec.Port).NotTo(BeNil())
			Expect(*obj.Spec.Port).To(Equal(int32(8080)))
		})

		It("should not override user-specified values", func() {
			replicas := int32(5)
			port := int32(3000)
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = &replicas
			obj.Spec.Port = &port

			err := defaulter.Default(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
			Expect(*obj.Spec.Replicas).To(Equal(int32(5)))
			Expect(*obj.Spec.Port).To(Equal(int32(3000)))
		})

		It("should set both defaults when neither replicas nor port specified", func() {
			obj.Spec.Image = "my-app:latest"

			err := defaulter.Default(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
			Expect(obj.Spec.Replicas).NotTo(BeNil())
			Expect(*obj.Spec.Replicas).To(Equal(int32(1)))
			Expect(obj.Spec.Port).NotTo(BeNil())
			Expect(*obj.Spec.Port).To(Equal(int32(8080)))
		})
	})

	// ==================== Validating Webhook - 创建测试 ====================
	Context("When creating AppService under Validating Webhook", func() {
		It("should reject creation when image is empty", func() {
			obj.Spec.Image = ""
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.image is required"))
		})

		It("should reject creation when image contains spaces", func() {
			obj.Spec.Image = "nginx: latest"
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.image contains invalid characters"))
		})

		It("should accept creation when image is valid", func() {
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "valid-app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should accept creation with various valid image formats", func() {
			validImages := []string{
				"nginx",
				"nginx:1.25",
				"my-registry.com/my-image:tag",
				"my-registry.com:5000/my-image:v1.0.0",
				"image@sha256:abc123",
			}

			for _, image := range validImages {
				obj.Spec.Image = image
				obj.Spec.Replicas = int32Ptr(1)
				obj.Spec.Port = int32Ptr(8080)
				obj.Name = "test-app"

				_, err := validator.ValidateCreate(ctx, obj)
				Expect(err).NotTo(HaveOccurred(), "Image '%s' should be valid", image)
			}
		})

		It("should reject replicas less than 1", func() {
			obj.Spec.Image = "nginx:latest"
			replicas := int32(0)
			obj.Spec.Replicas = &replicas
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "test-app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.replicas must be between 1 and 100"))
		})

		It("should reject replicas greater than 100", func() {
			obj.Spec.Image = "nginx:latest"
			replicas := int32(101)
			obj.Spec.Replicas = &replicas
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "test-app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.replicas must be between 1 and 100"))
		})

		It("should accept replicas in valid range", func() {
			validReplicas := []int32{1, 50, 100}

			for _, replicas := range validReplicas {
				obj.Spec.Image = "nginx:latest"
				obj.Spec.Replicas = &replicas
				obj.Spec.Port = int32Ptr(8080)
				obj.Name = "test-app"

				_, err := validator.ValidateCreate(ctx, obj)
				Expect(err).NotTo(HaveOccurred(), "Replicas %d should be valid", replicas)
			}
		})

		It("should reject port less than 1", func() {
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = int32Ptr(1)
			port := int32(0)
			obj.Spec.Port = &port
			obj.Name = "test-app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.port must be between 1 and 65535"))
		})

		It("should reject port greater than 65535", func() {
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = int32Ptr(1)
			port := int32(65536)
			obj.Spec.Port = &port
			obj.Name = "test-app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.port must be between 1 and 65535"))
		})

		It("should accept port in valid range", func() {
			validPorts := []int32{1, 80, 8080, 30000, 65535}

			for _, port := range validPorts {
				obj.Spec.Image = "nginx:latest"
				obj.Spec.Replicas = int32Ptr(1)
				obj.Spec.Port = &port
				obj.Name = "test-app"

				_, err := validator.ValidateCreate(ctx, obj)
				Expect(err).NotTo(HaveOccurred(), "Port %d should be valid", port)
			}
		})

		It("should reject invalid resource name", func() {
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)
			// DNS1123 子域名不允许下划线
			obj.Name = "test_app"

			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("invalid name"))
		})

		It("should accept valid resource name", func() {
			validNames := []string{"test-app", "myapp", "app123", "my-app-1"}

			for _, name := range validNames {
				obj.Spec.Image = "nginx:latest"
				obj.Spec.Replicas = int32Ptr(1)
				obj.Spec.Port = int32Ptr(8080)
				obj.Name = name

				_, err := validator.ValidateCreate(ctx, obj)
				Expect(err).NotTo(HaveOccurred(), "Name '%s' should be valid", name)
			}
		})
	})

	// ==================== Validating Webhook - 更新测试 ====================
	Context("When updating AppService under Validating Webhook", func() {
		It("should allow valid update", func() {
			oldObj.Spec.Image = "nginx:1.24"
			oldObj.Spec.Replicas = int32Ptr(1)
			oldObj.Spec.Port = int32Ptr(8080)
			oldObj.Name = "test-app"

			obj.Spec.Image = "nginx:1.25"
			obj.Spec.Replicas = int32Ptr(2)
			obj.Spec.Port = int32Ptr(9090)
			obj.Name = "test-app"

			_, err := validator.ValidateUpdate(ctx, oldObj, obj)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should reject update changing the name", func() {
			oldObj.Spec.Image = "nginx:latest"
			oldObj.Spec.Replicas = int32Ptr(1)
			oldObj.Spec.Port = int32Ptr(8080)
			oldObj.Name = "old-name"

			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "new-name"

			_, err := validator.ValidateUpdate(ctx, oldObj, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("metadata.name is immutable"))
		})

		It("should reject invalid image on update", func() {
			oldObj.Spec.Image = "nginx:latest"
			oldObj.Spec.Replicas = int32Ptr(1)
			oldObj.Spec.Port = int32Ptr(8080)
			oldObj.Name = "test-app"

			obj.Spec.Image = "" // 无效
			obj.Spec.Replicas = int32Ptr(1)
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "test-app"

			_, err := validator.ValidateUpdate(ctx, oldObj, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.image is required"))
		})

		It("should reject invalid replicas on update", func() {
			oldObj.Spec.Image = "nginx:latest"
			oldObj.Spec.Replicas = int32Ptr(1)
			oldObj.Spec.Port = int32Ptr(8080)
			oldObj.Name = "test-app"

			replicas := int32(200) // 无效
			obj.Spec.Image = "nginx:latest"
			obj.Spec.Replicas = &replicas
			obj.Spec.Port = int32Ptr(8080)
			obj.Name = "test-app"

			_, err := validator.ValidateUpdate(ctx, oldObj, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("spec.replicas must be between 1 and 100"))
		})
	})

	// ==================== Validating Webhook - 删除测试 ====================
	Context("When deleting AppService under Validating Webhook", func() {
		It("should allow deletion of normal resource", func() {
			obj.Name = "normal-app"

			_, err := validator.ValidateDelete(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
		})

		It("should reject deletion of protected resource", func() {
			obj.Name = "protected-production-app"

			_, err := validator.ValidateDelete(ctx, obj)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("protected-"))
			Expect(err.Error()).To(ContainSubstring("cannot be deleted"))
		})

		It("should allow deletion of resource not starting with protected-", func() {
			protectedNames := []string{
				"protect-app",
				"protected",
				"my-protected-app",
			}

			for _, name := range protectedNames {
				obj.Name = name
				_, err := validator.ValidateDelete(ctx, obj)
				Expect(err).NotTo(HaveOccurred(), "Name '%s' should be deletable", name)
			}
		})
	})
})

// Helper function to create *int32 pointer
func int32Ptr(i int32) *int32 {
	return &i
}
