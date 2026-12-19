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

package forge

import (
	"fmt"
	"path"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	corev1ac "k8s.io/client-go/applyconfigurations/core/v1"
	rbacv1ac "k8s.io/client-go/applyconfigurations/rbac/v1"
	"k8s.io/utils/ptr"
)

const (
	// CrownJobInstanceFinalizer -> the finalizer that keeps an Instance while it has CrownJobs that are not terminal.
	CrownJobInstanceFinalizer = "crownlabs.polito.it/crownjobs"

	// CrownJobLogReaderName -> the name of the ServiceAccount, Role and RoleBinding with which the log helpers of the job
	// pods of a namespace read their logs.
	CrownJobLogReaderName = "crownjob-log-reader"
	// CrownJobLogHelperContainerName -> the name of the log helper: the native sidecar (an init container with
	// restartPolicy Always) of each job pod, which saves the log of the app container into the run folder.
	CrownJobLogHelperContainerName = "save-log"
	// CrownJobLogTokenVolumeName -> the name of the projected volume with the token of the log reader, mounted only in
	// the log helper.
	//nolint:gosec // The constant is the name of a volume, and it is not a credential itself.
	CrownJobLogTokenVolumeName = "crownjob-log-token"
	// CrownJobLogTokenMountPath -> where the log helper mounts the token, the CA and the namespace of the log reader.
	//nolint:gosec // The constant is the path where a token is mounted, and it is not a credential itself.
	CrownJobLogTokenMountPath = "/var/run/secrets/kubernetes.io/serviceaccount"

	// CrownJobLogHelperScriptName -> the script of the content-tools image that the log helper runs: save-log follows the
	// log of the app container through the API server and writes it into the log file.
	CrownJobLogHelperScriptName = "save-log"

	// The environment variables of the log helper, read by save-log: the name and namespace of its pod (PodNameEnvName and
	// crownJobLogHelperEnvNamespace), the name of the app container, and the absolute path of the log file.
	crownJobLogHelperEnvNamespace = "POD_NAMESPACE"
	crownJobLogHelperEnvContainer = "CONTAINER_NAME"
	crownJobLogHelperEnvLogFile   = "LOG_FILE"

	crownJobLogFileName         = "log.txt"
	crownJobLogTokenExpiration  = 3607
	crownJobLogRootCAConfigMap  = "kube-root-ca.crt"
	crownJobLogRootCAKey        = "ca.crt"
	crownJobLogTokenFileName    = "token"
	crownJobLogNamespaceFile    = "namespace"
	crownJobLogTokenDefaultMode = 0o644
)

// CrownJobLogFile returns the file, relative to the persistent disk of the instance, where the log of the newest pod of
// a job is saved: runs/<name>/log.txt. The logs of the earlier pods, if any, are kept as log-1.txt, log-2.txt, ...
func CrownJobLogFile(crownJob string) string {
	return path.Join(CrownJobRunFolder(crownJob), crownJobLogFileName)
}

// crownJobLogHelper forges the log helper of a job pod: a native sidecar, run with the content-tools image, whose
// save-log script follows the log of the app container through the API server, with the token of the log reader, and
// writes it into the log file of the job on the persistent disk, mounted at the same path as in the app container. It
// requests 50m of CPU and 64Mi of memory, equal to its limits, and it has the restrictive security context of
// GenericContainer, and the user, group and fsGroup of the pod.
func crownJobLogHelper(ceOpts *ContainerEnvOpts, appName, mountPath, crownJob string) corev1.Container {
	logHelper := GenericContainer(CrownJobLogHelperContainerName, fmt.Sprintf("%s:%s", ceOpts.ContentToolsImg, ceOpts.ImagesTag))
	logHelper.RestartPolicy = ptr.To(corev1.ContainerRestartPolicyAlways)
	SetContainerArgs(&logHelper, CrownJobLogHelperScriptName)
	SetContainerResources(&logHelper, 0.05, 0.05, 64, 64)
	AddContainerVolumeMount(&logHelper, PersistentVolumeName, mountPath, false)
	AddContainerVolumeMount(&logHelper, CrownJobLogTokenVolumeName, CrownJobLogTokenMountPath, true)
	AddEnvVariableFromFieldToContainer(&logHelper, PodNameEnvName, "metadata.name")
	AddEnvVariableFromFieldToContainer(&logHelper, crownJobLogHelperEnvNamespace, "metadata.namespace")
	AddEnvVariableToContainer(&logHelper, crownJobLogHelperEnvContainer, appName)
	AddEnvVariableToContainer(&logHelper, crownJobLogHelperEnvLogFile, path.Join(mountPath, CrownJobLogFile(crownJob)))
	return logHelper
}

// crownJobLogTokenVolume forges the projected volume of the log helper, as the one Kubernetes mounts in every container
// when the token is automounted: the token of the ServiceAccount of the pod, the CA of the API server and the namespace.
func crownJobLogTokenVolume() corev1.Volume {
	return corev1.Volume{
		Name: CrownJobLogTokenVolumeName,
		VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{
			DefaultMode: ptr.To[int32](crownJobLogTokenDefaultMode),
			Sources: []corev1.VolumeProjection{
				{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
					Path: crownJobLogTokenFileName, ExpirationSeconds: ptr.To[int64](crownJobLogTokenExpiration),
				}},
				{ConfigMap: &corev1.ConfigMapProjection{
					LocalObjectReference: corev1.LocalObjectReference{Name: crownJobLogRootCAConfigMap},
					Items:                []corev1.KeyToPath{{Key: crownJobLogRootCAKey, Path: crownJobLogRootCAKey}},
				}},
				{DownwardAPI: &corev1.DownwardAPIProjection{Items: []corev1.DownwardAPIVolumeFile{{
					Path: crownJobLogNamespaceFile, FieldRef: &corev1.ObjectFieldSelector{APIVersion: "v1", FieldPath: "metadata.namespace"},
				}}}},
			},
		}},
	}
}

// CrownJobLogReaderServiceAccount forges the ServiceAccount of the job pods of a namespace, whose token only their log
// helpers mount.
func CrownJobLogReaderServiceAccount(namespace string) *corev1ac.ServiceAccountApplyConfiguration {
	return corev1ac.ServiceAccount(CrownJobLogReaderName, namespace).WithLabels(crownJobManagedByLabels())
}

// CrownJobLogReaderRole forges the Role of the log helpers of a namespace: it can only read the pods and their logs.
func CrownJobLogReaderRole(namespace string) *rbacv1ac.RoleApplyConfiguration {
	return rbacv1ac.Role(CrownJobLogReaderName, namespace).WithLabels(crownJobManagedByLabels()).WithRules(
		rbacv1ac.PolicyRule().WithAPIGroups("").WithResources("pods").WithVerbs("get", "list"),
		rbacv1ac.PolicyRule().WithAPIGroups("").WithResources("pods/log").WithVerbs("get"),
	)
}

// CrownJobLogReaderRoleBinding forges the RoleBinding granting the Role of the log helpers to their ServiceAccount.
func CrownJobLogReaderRoleBinding(namespace string) *rbacv1ac.RoleBindingApplyConfiguration {
	return rbacv1ac.RoleBinding(CrownJobLogReaderName, namespace).WithLabels(crownJobManagedByLabels()).
		WithRoleRef(rbacv1ac.RoleRef().WithAPIGroup(rbacv1.GroupName).WithKind("Role").WithName(CrownJobLogReaderName)).
		WithSubjects(rbacv1ac.Subject().WithKind(rbacv1.ServiceAccountKind).WithName(CrownJobLogReaderName).WithNamespace(namespace))
}
