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

package crownjob

import (
	"context"
	"errors"
	"fmt"
	"slices"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var (
	// errInstanceNotReady is returned when the Deployment of the Instance, or its disk, does not exist yet.
	errInstanceNotReady = errors.New("the deployment of the instance does not exist yet")
	// errQueueNotReady is returned when the ClusterQueue of the Workspace, or the WorkloadPriorityClass of its jobs, does
	// not exist yet.
	errQueueNotReady = errors.New("the job queue of the workspace does not exist yet")
)

// jobInputs groups what the Job of a CrownJob is forged from, once the CrownJob has been validated.
type jobInputs struct {
	instance  *clv1alpha2.Instance
	workspace *clv1alpha1.Workspace
	opts      forge.CrownJobJobOpts
	// limits are the limits of the job queue of the Workspace in force now: the defaults, or those of an override window.
	limits clv1alpha1.QueueLimits
	// templateMaxRunTime is the maxRunTime of the job section of the Template.
	templateMaxRunTime string
	// limitErr is set when the limits in force do not allow the time limit of the job, and the Workspace has override
	// windows: the caller checks the job again over the windows, once the Job is forged.
	limitErr error
}

// gatherJobInputs reads the objects a CrownJob refers to, and checks the rules a job must respect before its Job
// is created. It returns a forge.CannotStartError if the job can never start; errInstanceNotReady or errQueueNotReady
// if it has to wait (with the Instance and, for the queue, the Workspace in the inputs); and any
// other error if an object could not be read.
// The objects are read with the API reader (without cache), since they are needed only once per CrownJob.
func (r *Reconciler) gatherJobInputs(ctx context.Context, crownJob *clv1alpha2.CrownJob) (*jobInputs, error) {
	cannotStart := forge.NewCannotStartError

	// 1. The Job has the same name as the CrownJob, and Kubernetes copies it into a label value.
	if len(crownJob.Name) > forge.CrownJobMaxNameLength {
		return nil, cannotStart("The job name is too long: it can have at most %d characters.", forge.CrownJobMaxNameLength)
	}

	// 2. The Instance, its Template with a job section, and the job environment. The Instance is named by the CrownJob
	// and read in its namespace: a tenant cannot copy the disk of another tenant.
	var instance clv1alpha2.Instance
	if found, err := r.read(ctx, types.NamespacedName{Namespace: crownJob.Namespace, Name: crownJob.Spec.Instance}, &instance); err != nil {
		return nil, err
	} else if !found {
		return nil, cannotStart(msgInstanceGone, crownJob.Spec.Instance)
	}

	var template clv1alpha2.Template
	templateName := forge.NamespacedNameFromGenericRef(instance.Spec.Template)
	if found, err := r.read(ctx, templateName, &template); err != nil {
		return nil, err
	} else if !found {
		return nil, cannotStart("The template %s of the instance %s does not exist.", templateName.Name, instance.Name)
	}
	templateJob := template.Spec.Job
	if templateJob == nil {
		return nil, cannotStart("Jobs cannot be started from the template %s.", template.Name)
	}

	environment, err := jobEnvironment(&template)
	if err != nil {
		return nil, err
	}

	// 3. The Workspace, with a job queue: without jobOptions, no job can be run in it.
	workspaceName := template.Spec.WorkspaceRef.Name
	if workspaceName == "" {
		return nil, cannotStart("The template %s does not belong to a workspace.", template.Name)
	}
	if err := forge.CrownJobCheckWorkspaceName(workspaceName); err != nil {
		return nil, err
	}
	var workspace clv1alpha1.Workspace
	if found, err := r.read(ctx, types.NamespacedName{Name: workspaceName}, &workspace); err != nil {
		return nil, err
	} else if !found {
		return nil, cannotStart("The workspace %s does not exist.", workspaceName)
	}
	if workspace.Spec.JobOptions == nil {
		return nil, cannotStart("The workspace %s has no job queue.", workspaceName)
	}
	// The limits in force now (in UTC): the defaults, or those of the first override window that covers now.
	limits := forge.JobLimitsAt(workspace.Spec.JobOptions, r.now())
	queueLimits := &limits

	// 4. The Tenant must be a member (user or manager) of the Workspace.
	if err := r.checkWorkspaceMembership(ctx, instance.Spec.Tenant.Name, workspaceName); err != nil {
		return nil, err
	}

	// 5. The args: those of the Template if it is not editable (the CrownJob may not set any), or else those of the
	// CrownJob. nil means that the container keeps its args.
	args, err := forge.CrownJobArgs(templateJob, crownJob.Spec.Args)
	if err != nil {
		return nil, err
	}

	// 6. The maximum run time, within the jobLimits in force now. With override windows, a time limit that they do not
	// allow now is checked again over the windows by the caller, once the Job is forged (see createJob).
	maxRunTime, err := forge.CrownJobMaxRunTime(ctx, crownJob.Spec.MaxRunTime, templateJob.MaxRunTime, queueLimits.JobLimits, r.DefaultMaxRunTime)
	var limitErr error
	if err != nil {
		var notNow *forge.CannotStartError
		if !errors.As(err, &notNow) || len(workspace.Spec.JobOptions.OverrideWindows) == 0 {
			return nil, err
		}
		limitErr = err
	}

	// The Instance must not be being deleted: its finalizer would keep it, and its disk, for the whole run of the job.
	if !instance.DeletionTimestamp.IsZero() {
		return nil, cannotStart(msgInstanceDeleting, instance.Name)
	}

	// 7. The resources of the job section of the Template. Those of the forged Job are checked against the Workspace by
	// the caller: they need the pod template of the Deployment.
	if err := forge.CrownJobCheckTemplateResources(template.Name, templateJob.Resources); err != nil {
		return nil, err
	}

	// 8. The Deployment of the Instance, whose pod template the Job copies. It may not exist yet (not terminal).
	var deployment appsv1.Deployment
	if found, err := r.read(ctx, forge.NamespacedNameWithSuffix(&instance, environment.Name), &deployment); err != nil {
		return nil, err
	} else if !found {
		return &jobInputs{instance: &instance}, errInstanceNotReady
	}

	// The disk: jobs run only on a ReadWriteMany disk, which the job pod can mount on any node while the instance runs.
	if err := r.checkDisk(ctx, &deployment, instance.Name); errors.Is(err, errInstanceNotReady) {
		return &jobInputs{instance: &instance}, err
	} else if err != nil {
		return nil, err
	}

	// The job queue of the Workspace, created by the queue controller: without its ClusterQueue, Kueue would keep the Job
	// waiting with no explanation; and for a Job that names a missing WorkloadPriorityClass, Kueue creates no Workload
	// and records no event, so the Job is never created before its class exists.
	// They are read with the API reader: the CrownJob controller does not watch them.
	for _, queueObject := range []struct {
		obj  client.Object
		name string
	}{
		{&kueuev1beta2.ClusterQueue{}, forge.CrownJobQueueName(workspaceName)},
		{&kueuev1beta2.WorkloadPriorityClass{}, forge.CrownJobPriorityClassName(workspaceName)},
	} {
		if found, err := r.read(ctx, types.NamespacedName{Name: queueObject.name}, queueObject.obj); err != nil {
			return nil, err
		} else if !found {
			return &jobInputs{instance: &instance, workspace: &workspace}, errQueueNotReady
		}
	}

	return &jobInputs{
		instance:           &instance,
		workspace:          &workspace,
		limits:             limits,
		templateMaxRunTime: templateJob.MaxRunTime,
		limitErr:           limitErr,
		opts: forge.CrownJobJobOpts{
			Workspace:        workspaceName,
			EnvironmentName:  environment.Name,
			PodTemplate:      &deployment.Spec.Template,
			Args:             args,
			Resources:        templateJob.Resources,
			MaxRunTime:       maxRunTime,
			RuntimeClasses:   r.RuntimeClasses,
			FinishedJobTTL:   r.FinishedJobTTL,
			ContainerEnvOpts: r.ContainerEnvOpts,
		},
	}, nil
}

// checkJobLimits checks the forged pod of a job against one set of limits of the job queue of its Workspace: the
// resources of the student's containers, without the log helper, must be within what one job may ask for (jobLimits, or
// the defaults of the operator for the resources that they do not list);
// then every resource the whole pod requests, the log helper included, must be covered by the queue, within limits;
// last, the job alone must be within the per-user limits (perUser.resources).
func (r *Reconciler) checkJobLimits(workspace string, limits *clv1alpha1.QueueLimits, spec *corev1.PodSpec) error {
	jobLimits := forge.CrownJobJobLimits(limits.JobLimits, r.DefaultMaxResources)
	if err := forge.CrownJobCheckJobResources(workspace, jobLimits, spec); err != nil {
		return err
	}
	if err := forge.CrownJobCheckQueueLimits(workspace, limits, forge.PodEffectiveRequests(spec)); err != nil {
		return err
	}
	return forge.CrownJobCheckPerUserAlone(workspace, limits, forge.CrownJobPerUserRequests(spec))
}

// checkWorkspaceMembership checks that the given Tenant is a member of the given Workspace, with the role user or
// manager (not candidate).
func (r *Reconciler) checkWorkspaceMembership(ctx context.Context, tenantName, workspaceName string) error {
	var tenant clv1alpha2.Tenant
	if found, err := r.read(ctx, types.NamespacedName{Name: tenantName}, &tenant); err != nil {
		return err
	} else if !found {
		return forge.NewCannotStartError("The tenant %s does not exist.", tenantName)
	}
	for i := range tenant.Spec.Workspaces {
		entry := &tenant.Spec.Workspaces[i]
		if entry.Name == workspaceName && (entry.Role == clv1alpha2.User || entry.Role == clv1alpha2.Manager) {
			return nil
		}
	}
	return forge.NewCannotStartError("The tenant %s is not a member of the workspace %s.", tenantName, workspaceName)
}

// jobEnvironment returns the environment of the Template named by its job section, which must be persistent
// and of type Container or Standalone.
func jobEnvironment(template *clv1alpha2.Template) (*clv1alpha2.Environment, error) {
	name := template.Spec.Job.EnvironmentName
	for i := range template.Spec.EnvironmentList {
		environment := &template.Spec.EnvironmentList[i]
		if environment.Name != name {
			continue
		}
		if !environment.Persistent {
			return nil, forge.NewCannotStartError("Jobs need a persistent environment, and the environment %s of the template %s is not.", name, template.Name)
		}
		if environment.EnvironmentType != clv1alpha2.ClassContainer && environment.EnvironmentType != clv1alpha2.ClassStandalone {
			return nil, forge.NewCannotStartError("Jobs need an environment of type Container or Standalone, and the environment %s of the template %s is of type %s.",
				name, template.Name, environment.EnvironmentType)
		}
		return environment, nil
	}
	return nil, forge.NewCannotStartError("The template %s has no environment named %s.", template.Name, name)
}

// persistentClaimName returns the name of the claim of the persistent volume of the given pod spec (empty if none).
func persistentClaimName(spec *corev1.PodSpec) string {
	for i := range spec.Volumes {
		if spec.Volumes[i].Name == forge.PersistentVolumeName && spec.Volumes[i].PersistentVolumeClaim != nil {
			return spec.Volumes[i].PersistentVolumeClaim.ClaimName
		}
	}
	return ""
}

// checkDisk returns errInstanceNotReady if the disk of the instance of the given Deployment does not exist yet, and a
// forge.CannotStartError if it is not ReadWriteMany: a job runs only on a disk that can be shared.
func (r *Reconciler) checkDisk(ctx context.Context, deployment *appsv1.Deployment, instanceName string) error {
	claimName := persistentClaimName(&deployment.Spec.Template.Spec)
	if claimName == "" {
		return nil
	}
	var pvc corev1.PersistentVolumeClaim
	if found, err := r.read(ctx, types.NamespacedName{Namespace: deployment.Namespace, Name: claimName}, &pvc); err != nil {
		return err
	} else if !found {
		return errInstanceNotReady
	} else if !slices.Contains(pvc.Spec.AccessModes, corev1.ReadWriteMany) {
		return forge.NewCannotStartError(msgDiskNotShared, instanceName)
	}
	return nil
}

// read gets the given object with the API reader, and returns whether it exists.
func (r *Reconciler) read(ctx context.Context, key types.NamespacedName, obj client.Object) (bool, error) {
	if err := r.APIReader.Get(ctx, key, obj); err != nil {
		if kerrors.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed retrieving %T %s: %w", obj, key, err)
	}
	return true, nil
}
