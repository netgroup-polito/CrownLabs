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
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// The log of every job pod is saved into the run folder by its log helper, a native sidecar of the pod (see
// forge.CrownJobBatchJob), which reads it through the API server with the ServiceAccount of the log reader of the
// namespace. The helper never changes the phase of the CrownJob: when the Job ends, the status of the helper of the pod
// that ran last adds a sentence to the terminal message (that the output is saved, or that its last lines may be missing
// or it could not be saved, with a LogsNotSaved event). The pod phase becomes terminal only once all its containers, the
// helper included, have stopped.

// applyLogReader applies the ServiceAccount, Role and RoleBinding of the log reader of the given namespace, shared by
// its job pods. It must be done before a Job is created: a pod naming a missing ServiceAccount is refused.
func (r *Reconciler) applyLogReader(ctx context.Context, namespace string) error {
	for _, obj := range []struct {
		kind  string
		apply runtime.ApplyConfiguration
	}{
		{"ServiceAccount", forge.CrownJobLogReaderServiceAccount(namespace)},
		{"Role", forge.CrownJobLogReaderRole(namespace)},
		{"RoleBinding", forge.CrownJobLogReaderRoleBinding(namespace)},
	} {
		if err := r.Apply(ctx, obj.apply, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
			ctrl.LoggerFrom(ctx).Error(err, "failed to apply the log reader", "kind", obj.kind)
			return err
		}
	}
	return nil
}

// logSentence returns the sentence ending the terminal message of a job, read from the log helper of the given pod, the
// one that ran last (the controller cannot read the disk): that the output is saved in its log file if the helper ended
// with exit code 0, that its last lines may be missing if the helper was stopped before it ended (killed with exit code
// 137, or still running), or else that it could not be saved; the last two with the reason for the LogsNotSaved event.
// Both are empty if the pod can no longer be read (nil).
func logSentence(crownJob *clv1alpha2.CrownJob, pod *corev1.Pod) (sentence, notSaved string) {
	if pod == nil {
		return "", ""
	}
	name, logFile := forge.CrownJobLogHelperContainerName, forge.CrownJobLogFile(crownJob.Name)
	for i := range pod.Status.InitContainerStatuses {
		status := &pod.Status.InitContainerStatuses[i]
		if status.Name != name {
			continue
		}
		if status.State.Running != nil {
			return fmt.Sprintf(msgLogCut, logFile), fmt.Sprintf("the container %s had not ended", name)
		}
		if status.State.Terminated == nil {
			break
		}
		code := status.State.Terminated.ExitCode
		notSaved = fmt.Sprintf("the container %s ended with exit code %d", name, code)
		switch code {
		case 0:
			return fmt.Sprintf(msgLogSaved, logFile), ""
		case exitCodeKilled:
			return fmt.Sprintf(msgLogCut, logFile), notSaved
		default:
			return msgLogNotSaved, notSaved
		}
	}
	return msgLogNotSaved, fmt.Sprintf("the container %s did not run", name)
}

// endMessage returns the terminal message of a job: the given message, followed by the sentence about its log, read
// from the given pod (see logSentence). If the output may not be saved completely, a LogsNotSaved event is recorded.
func (r *Reconciler) endMessage(crownJob *clv1alpha2.CrownJob, pod *corev1.Pod, message string) string {
	sentence, notSaved := logSentence(crownJob, pod)
	if notSaved != "" {
		r.EventsRecorder.Eventf(crownJob, corev1.EventTypeWarning, ReasonLogsNotSaved, msgLogsNotSaved, forge.CrownJobLogFile(crownJob.Name), notSaved)
	}
	return message + sentence
}
