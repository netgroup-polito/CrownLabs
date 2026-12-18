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
	"path"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

	// CrownJobLogHelperCPU -> the CPU request, equal to the limit, of the log helper. Kueue and the scheduler add it to
	// the request of the app container.
	CrownJobLogHelperCPU = "50m"
	// CrownJobLogHelperMemory -> the memory request, equal to the limit, of the log helper. Kueue and the scheduler add
	// it to the request of the app container.
	CrownJobLogHelperMemory = "64Mi"

	// The environment variables of the log helper: the name and namespace of its pod, the name of the app container, and
	// the absolute path of the log file.
	crownJobLogHelperEnvPod       = "POD"
	crownJobLogHelperEnvNamespace = "NS"
	crownJobLogHelperEnvApp       = "APP"
	crownJobLogHelperEnvLog       = "LOG"

	crownJobLogFileName         = "log.txt"
	crownJobLogTokenExpiration  = 3607
	crownJobLogRootCAConfigMap  = "kube-root-ca.crt"
	crownJobLogRootCAKey        = "ca.crt"
	crownJobLogTokenFileName    = "token"
	crownJobLogNamespaceFile    = "namespace"
	crownJobLogTokenDefaultMode = 0o644
)

// CrownJobLogHelperScript is the script (sh -c) of the log helper. It runs before the app container starts, and the
// kubelet starts the app container only once the helper runs: until the app container starts, the API server answers
// 400 and the loop waits. Then the log is streamed from the start of the container (follow=true) into the log file, and
// the stream ends by itself when the app container ends; the helper ignores the stop signal of the kubelet meanwhile.
// A retry rewrites the whole file, since the stream starts from the beginning. A log.txt left by an earlier pod (a
// replacement pod, or a restart of the helper) is kept as log-<n>.txt: log.txt is always the output of the newest pod.
const CrownJobLogHelperScript = `trap '' TERM            # survive the kubelet's stop signal: the stream ends by itself when the app ends
T=/var/run/secrets/kubernetes.io/serviceaccount
D="$(dirname "$LOG")"; n=1
if [ -e "$LOG" ]; then while [ -e "$D/log-$n.txt" ]; do n=$((n+1)); done; mv "$LOG" "$D/log-$n.txt"; fi
until curl -sS --fail -N --cacert "$T/ca.crt" -H "Authorization: Bearer $(cat "$T/token")" \
      "https://${KUBERNETES_SERVICE_HOST}:${KUBERNETES_SERVICE_PORT}/api/v1/namespaces/$NS/pods/$POD/log?container=$APP&follow=true" \
      -o "$LOG"; do sleep 1; done
`

// CrownJobLogFile returns the file, relative to the persistent disk of the instance, where the log of the newest pod of
// a job is saved: runs/<name>/log.txt. The logs of the earlier pods, if any, are kept as log-1.txt, log-2.txt, ...
func CrownJobLogFile(crownJob string) string {
	return path.Join(CrownJobRunFolder(crownJob), crownJobLogFileName)
}

// crownJobLogHelper forges the log helper of a job pod: a native sidecar that follows the log of the app container
// through the API server, with the token of the log reader, and writes it into the log file of the job on the
// persistent disk, mounted at the same path as in the app container. It has the restrictive security context of
// GenericContainer, and the user, group and fsGroup of the pod.
func crownJobLogHelper(image, appName, mountPath, crownJob string) corev1.Container {
	container := GenericContainer(CrownJobLogHelperContainerName, image)
	container.ImagePullPolicy = corev1.PullIfNotPresent
	container.RestartPolicy = ptr.To(corev1.ContainerRestartPolicyAlways)
	container.Command = []string{"sh", "-c", CrownJobLogHelperScript}
	AddEnvVariableFromFieldToContainer(&container, crownJobLogHelperEnvPod, "metadata.name")
	AddEnvVariableFromFieldToContainer(&container, crownJobLogHelperEnvNamespace, "metadata.namespace")
	AddEnvVariableToContainer(&container, crownJobLogHelperEnvApp, appName)
	AddEnvVariableToContainer(&container, crownJobLogHelperEnvLog, path.Join(mountPath, CrownJobLogFile(crownJob)))
	AddContainerVolumeMount(&container, PersistentVolumeName, mountPath, false)
	AddContainerVolumeMount(&container, CrownJobLogTokenVolumeName, CrownJobLogTokenMountPath, true)
	resources := corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse(CrownJobLogHelperCPU),
		corev1.ResourceMemory: resource.MustParse(CrownJobLogHelperMemory),
	}
	container.Resources = corev1.ResourceRequirements{Requests: resources, Limits: resources.DeepCopy()}
	return container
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
func CrownJobLogReaderServiceAccount(namespace string) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		TypeMeta:   metav1.TypeMeta{APIVersion: corev1.SchemeGroupVersion.String(), Kind: "ServiceAccount"},
		ObjectMeta: crownJobLogReaderMeta(namespace),
	}
}

// CrownJobLogReaderRole forges the Role of the log helpers of a namespace: it can only read the pods and their logs.
func CrownJobLogReaderRole(namespace string) *rbacv1.Role {
	return &rbacv1.Role{
		TypeMeta:   metav1.TypeMeta{APIVersion: rbacv1.SchemeGroupVersion.String(), Kind: "Role"},
		ObjectMeta: crownJobLogReaderMeta(namespace),
		Rules: []rbacv1.PolicyRule{
			{APIGroups: []string{""}, Resources: []string{"pods"}, Verbs: []string{"get", "list"}},
			{APIGroups: []string{""}, Resources: []string{"pods/log"}, Verbs: []string{"get"}},
		},
	}
}

// CrownJobLogReaderRoleBinding forges the RoleBinding granting the Role of the log helpers to their ServiceAccount.
func CrownJobLogReaderRoleBinding(namespace string) *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{
		TypeMeta:   metav1.TypeMeta{APIVersion: rbacv1.SchemeGroupVersion.String(), Kind: "RoleBinding"},
		ObjectMeta: crownJobLogReaderMeta(namespace),
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: CrownJobLogReaderName},
		Subjects:   []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Name: CrownJobLogReaderName, Namespace: namespace}},
	}
}

// IsReadWriteMany returns whether the given access modes include ReadWriteMany.
func IsReadWriteMany(accessModes []corev1.PersistentVolumeAccessMode) bool {
	for _, mode := range accessModes {
		if mode == corev1.ReadWriteMany {
			return true
		}
	}
	return false
}

// crownJobLogReaderMeta returns the metadata of the objects of the log helpers of a namespace.
func crownJobLogReaderMeta(namespace string) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Name:      CrownJobLogReaderName,
		Namespace: namespace,
		Labels:    map[string]string{LabelManagedByKey: labelManagedByCrownJobValue},
	}
}
