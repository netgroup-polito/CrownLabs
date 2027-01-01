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

package webhook

import (
	"context"
	"fmt"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// InstanceDefaulter implements a defaulting webhook for Instance resources.
type InstanceDefaulter struct {
	admission.CustomDefaulter
	Client client.Client
}

// Default applies the instance labels ahead of the operator, so they are available right after creation.
func (id *InstanceDefaulter) Default(ctx context.Context, obj runtime.Object) error {
	log := ctrl.LoggerFrom(ctx)

	instance, ok := obj.(*clv1alpha2.Instance)
	if !ok {
		return fmt.Errorf("expected Instance resource but got %T", obj)
	}

	template := &clv1alpha2.Template{}
	if err := id.Client.Get(ctx, forge.NamespacedNameFromGenericRef(instance.Spec.Template), template); err != nil {
		if kerrors.IsNotFound(err) {
			log.Info("instance template not found, skipping label enforcement", "template", instance.Spec.Template)
			return nil
		}
		return fmt.Errorf("failed to get instance template: %w", err)
	}

	labels, updated := forge.InstanceLabels(instance.GetLabels(), template, instance)
	if updated {
		instance.SetLabels(labels)
		log.Info("instance labels enforced")
	}

	return nil
}
