// Copyright 2020-2026 Politecnico di Torino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package instautoctrl_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instautoctrl"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

var _ = Describe("RetrieveEnvironmentList", func() {
	const namespace = "retrieve-env-list"

	var (
		instance       *clv1alpha2.Instance
		storedTemplate *clv1alpha2.Template
		templateGets   int
		kubeClient     client.Client
	)

	newTemplate := func(name string, environments ...string) *clv1alpha2.Template {
		template := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}}
		for _, env := range environments {
			template.Spec.EnvironmentList = append(template.Spec.EnvironmentList, clv1alpha2.Environment{Name: env})
		}
		return template
	}

	environmentNames := func(environments []*clv1alpha2.Environment) []string {
		names := make([]string, 0, len(environments))
		for _, env := range environments {
			names = append(names, env.Name)
		}
		return names
	}

	BeforeEach(func() {
		instance = &clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: "instance", Namespace: namespace},
			Spec:       clv1alpha2.InstanceSpec{Template: clv1alpha2.GenericRef{Name: "template", Namespace: namespace}},
		}
		storedTemplate = newTemplate("template", "stored")
		templateGets = 0
	})

	JustBeforeEach(func() {
		testScheme := runtime.NewScheme()
		Expect(scheme.AddToScheme(testScheme)).To(Succeed())
		Expect(clv1alpha2.AddToScheme(testScheme)).To(Succeed())
		builder := fake.NewClientBuilder().WithScheme(testScheme)
		if storedTemplate != nil {
			builder = builder.WithObjects(storedTemplate)
		}
		kubeClient = builder.WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				if _, ok := obj.(*clv1alpha2.Template); ok {
					templateGets++
				}
				return c.Get(ctx, key, obj, opts...)
			},
		}).Build()
	})

	It("should use the instance template embedded in the context, without retrieving it", func() {
		contextTemplate := newTemplate("template", "from-context")
		ctx, _ := clctx.TemplateInto(context.Background(), contextTemplate)

		environments, err := instautoctrl.RetrieveEnvironmentList(ctx, kubeClient, instance)
		Expect(err).NotTo(HaveOccurred())
		Expect(environments).To(HaveLen(1))
		Expect(environments[0]).To(BeIdenticalTo(&contextTemplate.Spec.EnvironmentList[0]))
		Expect(templateGets).To(BeZero())
	})

	It("should retrieve the template when the context does not embed one", func() {
		environments, err := instautoctrl.RetrieveEnvironmentList(context.Background(), kubeClient, instance)
		Expect(err).NotTo(HaveOccurred())
		Expect(environmentNames(environments)).To(Equal([]string{"stored"}))
		Expect(templateGets).To(Equal(1))
	})

	It("should retrieve the template when the context embeds a different one", func() {
		ctx, _ := clctx.TemplateInto(context.Background(), newTemplate("other-template", "other"))

		environments, err := instautoctrl.RetrieveEnvironmentList(ctx, kubeClient, instance)
		Expect(err).NotTo(HaveOccurred())
		Expect(environmentNames(environments)).To(Equal([]string{"stored"}))
		Expect(templateGets).To(Equal(1))
	})

	When("the template does not exist", func() {
		BeforeEach(func() { storedTemplate = nil })

		It("should return an error", func() {
			_, err := instautoctrl.RetrieveEnvironmentList(context.Background(), kubeClient, instance)
			Expect(err).To(HaveOccurred())
			Expect(templateGets).To(Equal(1))
		})
	})
})

var _ = Describe("Common", func() {
	var _ = Describe("ParseDurationWithDays", func() {
		var ctx context.Context

		BeforeEach(func() {
			ctx = context.TODO()
		})

		It("should correctly parse a valid day duration", func() {
			dur, err := utils.ParseDurationWithDays(ctx, "7d")
			Expect(err).NotTo(HaveOccurred())
			Expect(dur).To(Equal(7 * 24 * time.Hour))
		})

		It("should correctly parse a valid hour duration", func() {
			dur, err := utils.ParseDurationWithDays(ctx, "72h")
			Expect(err).NotTo(HaveOccurred())
			Expect(dur).To(Equal(72 * time.Hour))
		})

		It("should correctly parse a valid minute duration", func() {
			dur, err := utils.ParseDurationWithDays(ctx, "30m")
			Expect(err).NotTo(HaveOccurred())
			Expect(dur).To(Equal(30 * time.Minute))
		})

		It("should return an error for an invalid format", func() {
			_, err := utils.ParseDurationWithDays(ctx, "abc")
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("invalid input format"))
		})

		It("should return an error for missing unit", func() {
			_, err := utils.ParseDurationWithDays(ctx, "10")
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("invalid input format"))
		})

		It("should return an error for non-numeric day value", func() {
			_, err := utils.ParseDurationWithDays(ctx, "xd")
			Expect(err).To(HaveOccurred())
		})

		It("should return an error for invalid duration input", func() {
			_, err := utils.ParseDurationWithDays(ctx, "10x")
			Expect(err).To(HaveOccurred())
		})

		It("should return an error for 'never' if not supported", func() {
			_, err := utils.ParseDurationWithDays(ctx, "never")
			Expect(err).To(HaveOccurred())
		})
	})
})
