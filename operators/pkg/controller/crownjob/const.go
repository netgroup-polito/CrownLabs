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

import "time"

// The reasons of the status of a CrownJob (also used as the reasons of its events).
const (
	// ReasonInQueue -> the job is waiting in the queue of the Workspace.
	ReasonInQueue = "InQueue"
	// ReasonQuotaReached -> the job is waiting because the queue of the Workspace is using all its resources.
	ReasonQuotaReached = "QuotaReached"
	// ReasonWaitingForWindow -> the limits of the job queue in force do not allow the job, but those of an override window
	// do: its Job is created when the next such window starts.
	ReasonWaitingForWindow = "WaitingForWindow"
	// ReasonGuaranteeInUse -> the job fits in the requests of its Workspace, which other Workspaces are using (they
	// borrowed them while the Workspace was idle): it starts when one of their jobs ends. No job is stopped.
	ReasonGuaranteeInUse = "GuaranteeInUse"
	// ReasonCapacityReached -> nothing is free in the shared job capacity.
	ReasonCapacityReached = "CapacityReached"
	// ReasonLargerThanFree -> something is free in the shared job capacity, but less than the job needs.
	ReasonLargerThanFree = "LargerThanFree"
	// ReasonUserLimitReached -> the jobs of the member in the queue of the Workspace, plus this one, exceed the per-user
	// limits in force, or an older job of the member is held: the job is held, without a Job, until one of the member's
	// jobs ends.
	ReasonUserLimitReached = "UserLimitReached"
	// ReasonInstanceNotReady -> the job is waiting for the Deployment of the Instance to exist.
	ReasonInstanceNotReady = "InstanceNotReady"
	// ReasonQueueNotReady -> the job is waiting for the ClusterQueue of the Workspace, and for the priority class of its jobs, to exist.
	ReasonQueueNotReady = "QueueNotReady"
	// ReasonNameInUse -> the job is waiting for the Job of a deleted CrownJob with the same name to disappear.
	ReasonNameInUse = "NameInUse"
	// ReasonAdmitted -> the job has been admitted by the queue, and its pod is not running yet.
	ReasonAdmitted = "Admitted"
	// ReasonRunning -> the pod of the job is running.
	ReasonRunning = "Running"
	// ReasonCompleted -> the job has completed successfully.
	ReasonCompleted = "Completed"
	// ReasonTimeLimit -> the job was stopped because it reached its maximum run time.
	ReasonTimeLimit = "TimeLimit"
	// ReasonExitCode -> the app container of the job ended with a non-zero exit code.
	ReasonExitCode = "ExitCode"
	// ReasonCannotStart -> the job cannot start (refused before the Job exists, or its pod was rejected).
	ReasonCannotStart = "CannotStart"
	// ReasonError -> the job failed for another reason.
	ReasonError = "Error"
	// ReasonCanceled -> the Instance was deleted before the job was admitted.
	ReasonCanceled = "Canceled"

	// ReasonLogsNotSaved -> the reason of the event recorded when the log of a job pod could not be saved.
	// It never changes the phase of the CrownJob.
	ReasonLogsNotSaved = "LogsNotSaved"
)

// The reasons of the condition QueueReady of a Workspace (clv1alpha1.WorkspaceConditionQueueReady), set by the queue
// controller.
const (
	// QueueReasonQueueCreated -> True: the WorkloadPriorityClass and the ClusterQueue of the Workspace were applied.
	QueueReasonQueueCreated = "QueueCreated"
	// QueueReasonNameTooLong -> False: the name of the Workspace is too long for the label values of its Jobs, which
	// name its job queue and its priority class; both are applied, but no job can use them.
	QueueReasonNameTooLong = "NameTooLong"
	// QueueReasonApplyFailed -> False: the WorkloadPriorityClass or the ClusterQueue of the Workspace could not be applied.
	QueueReasonApplyFailed = "ApplyFailed"
	// QueueReasonRequestsAboveLimits -> False: the requests of the job queue exceed its limits; the ClusterQueue keeps its
	// quotas, or is not created.
	QueueReasonRequestsAboveLimits = "RequestsAboveLimits"
	// QueueReasonRequestsDoNotFit -> False: the requests of the job queue grow beyond what the other job queues leave free
	// in the job capacity; the ClusterQueue keeps its quotas, or is not created.
	QueueReasonRequestsDoNotFit = "RequestsDoNotFit"
	// QueueReasonWindowDoesNotFit -> False: the override window in force grows the requests of the job queue beyond what
	// the other job queues leave free (windows are best effort); the ClusterQueue keeps its quotas until the window ends.
	QueueReasonWindowDoesNotFit = "WindowDoesNotFit"
)

// The messages of the status of a CrownJob: plain sentences, for a student.
const (
	msgInQueue          = "Your job is waiting in the queue of workspace %s."
	msgQuotaReached     = "Job enqueued, waiting for a free execution slot."
	msgInstanceNotReady = "The instance %s is not ready yet: the job will be created when it is."
	msgInstanceDeleting = "The instance %s is being deleted."
	msgInstanceGone     = "The instance %s does not exist."
	msgDiskNotShared    = "Jobs need a disk that can be shared (ReadWriteMany), but the disk of the instance %s is ReadWriteOnce."
	msgQueueNotReady    = "The job queue of workspace %s is not ready yet: your job will start when it is."
	msgNameInUse        = "An earlier job with the same name is still being deleted: your job will start after it."
	msgCanceled         = "The instance %s was deleted before your job started."
	msgLogSaved         = " The output is saved in %s."
	msgLogNotSaved      = " The output could not be saved."
	msgLogsNotSaved     = "The output of the job could not be saved in %s: %s."
	msgStarting         = "Your job is starting."
	msgStartingDownload = "Your job is starting (downloading the image)."
	msgStartingPullFail = "Your job is starting (the image cannot be downloaded: retrying)."
	msgRunning          = "Your job is running."
	msgCompleted        = "Your job finished successfully."
	msgTimeLimit        = "Your job was stopped because it reached its time limit (%s, set-up included)."
	msgExitCode         = "Your job ended with exit code %d."
	msgRunFolder        = "The folder %s could not be created on the disk of the instance (exit code %d)."
	msgPodRejected      = "The job could not start: %s."
	msgJobFailed        = "The job failed: %s."
	msgJobFailedEmpty   = "The job failed."
	msgJobDeleted       = "The job was deleted before it ended."
	msgJobNameTaken     = "Another job named %s already exists in this namespace."
	msgJobInvalid       = "The job could not be created: %s."
	// The Workspace, what the member has in the queue, the resource, the per-user limit.
	msgUserLimitReached = "In workspace %s you already have %s of %s in the queue or running, and your own limit is %s: your job will join the queue when one of your jobs ends."
	// The Workspace, the limit of active jobs.
	msgUserJobsReached = "In workspace %s you already have as many jobs in the queue or running as your own limit allows (%d): your job will join the queue when one of them ends."
	// The older held job, the Workspace.
	msgUserLimitOlder   = "Your job %s, sent before this one, is waiting for your own limit in workspace %s: this job will join the queue after it."
	msgGuaranteeInUse   = "Other workspaces are using the share reserved for workspace %s: your job will start as soon as one of their jobs ends. No job is stopped."
	msgCapacityReached  = "All the resources for jobs are in use: your job will start when another job ends."
	msgLargerThanFree   = "Your job needs %s of %s at the same time, and only %s is free now: smaller jobs may start before it."
	msgWindowResources  = "Your job needs %s of %s at the same time, which workspace %s allows only during a job window: it can start from the next one (%s)."
	msgWaitingForWindow = "Workspace %s allows a job like this only during a job window: it will join the queue when the next one starts (%s)."
	// The CannotStart message of the limits in force, and the Workspace.
	msgNoWindowAllows = "%s No job window of workspace %s allows it either."
)

// The messages of the condition QueueReady of a Workspace, for its managers.
const (
	msgQueueCreated     = "The job queue (ClusterQueue %s) and the job priority class (WorkloadPriorityClass %s) of the workspace were applied."
	msgQueueApplyFailed = "The %s %s could not be applied: %s."
	// The requests of a job queue, the resource, its limits (or msgNotListed), msgQueueKept or msgQueueNotCreated.
	msgRequestsAboveLimits = "The job queue requests %s of %s, more than its limits allow (%s): %s"
	// The requests of a job queue, the resource, what the other job queues leave free, the capacity, msgQueueKept or
	// msgQueueNotCreated.
	msgRequestsDoNotFit = "The job queue requests %s of %s, but only %s of the job capacity (%s) is not requested by the other job queues: %s"
	// The requests of a job queue, the resource, the override window, what the other job queues leave free, the capacity,
	// msgQueueKept or msgQueueNotCreated.
	msgWindowDoesNotFit = "The job queue requests %s of %s during %s, but only %s of the job capacity (%s) is not requested by the other job queues: %s"
	msgNotListed        = "not listed"
	msgQueueKept        = "the job queue keeps its current quotas."
	msgQueueNotCreated  = "the job queue was not created."
)

const (
	// requeueWindowMargin -> how long after the start or end of an override window the job queues and the jobs waiting
	// for it are reconciled again.
	requeueWindowMargin = time.Second
	// requeueHeld -> how often a job held by the per-user limits is checked again, besides when a Job of its member ends.
	requeueHeld = 30 * time.Second
	// requeueWaiting -> how often a job that is Waiting or Starting is checked again.
	requeueWaiting = 30 * time.Second
	// requeueInstanceNotReady -> how often a job waiting for the Deployment of its Instance is checked again.
	requeueInstanceNotReady = 15 * time.Second
	// requeueQueueNotReady -> how often a job waiting for the ClusterQueue or the priority class of its Workspace is checked again.
	requeueQueueNotReady = 30 * time.Second
	// requeueConflict -> how soon a CrownJob or Instance is reconciled again after a conflict on its write.
	requeueConflict = time.Second
	// maxMessageLength -> the maximum length of a message taken from another object (e.g., the reason of a pod).
	maxMessageLength = 200
	// maxConditionMessageLength -> the maximum length of the message of the condition QueueReady, which holds an error
	// of the API server (the CRD allows 32768 characters).
	maxConditionMessageLength = 2048

	// podReasonDeadlineExceeded -> the reason set by the kubelet on a pod that exceeded its activeDeadlineSeconds.
	podReasonDeadlineExceeded = "DeadlineExceeded"
	// containerReasonErrImagePull and containerReasonImagePullBackOff -> the reasons of a container waiting for an image
	// whose pull failed: the kubelet retries it.
	containerReasonErrImagePull     = "ErrImagePull"
	containerReasonImagePullBackOff = "ImagePullBackOff"
	// eventReasonPulling, eventReasonPulled, eventReasonFailed and eventReasonBackOff -> the reasons of the events of
	// the kubelet about the images of a pod (Failed and BackOff also for other failures, e.g., "Back-off restarting").
	eventReasonPulling = "Pulling"
	eventReasonPulled  = "Pulled"
	eventReasonFailed  = "Failed"
	eventReasonBackOff = "BackOff"
	// eventInvolvedObjectUIDField -> the field selector of the events about a given object.
	eventInvolvedObjectUIDField = "involvedObject.uid"
	// kueueInsufficientQuota -> the text of the message of the QuotaReserved condition of a Workload when the
	// ClusterQueue does not have enough unused quota for it (e.g., "insufficient unused quota for cpu in flavor ...").
	kueueInsufficientQuota = "insufficient"
)
