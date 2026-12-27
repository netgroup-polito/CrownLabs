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

// JobEnvironment exposes jobEnvironment to the tests, for the Templates that the CEL rules of the CRD refuse.
var JobEnvironment = jobEnvironment

// CrownJobToInstance exposes crownJobToInstance to the tests.
var CrownJobToInstance = crownJobToInstance

// InstanceDeploymentToCrownJobs exposes the map function of the watch on the Deployments of the instances to the tests.
var InstanceDeploymentToCrownJobs = (*Reconciler).instanceDeploymentToCrownJobs

// QuotaReached exposes quotaReached to the tests, which read the Workloads from a fake client: envtest has no Workload
// CRD.
var QuotaReached = (*Reconciler).quotaReached

// HeldCrownJobs exposes the map function of the watch on the Jobs of the job queues to the tests, with its predicate.
var HeldCrownJobs = (*Reconciler).heldCrownJobs

// MemberJobChanged exposes the predicate of the watch on the Jobs of the job queues to the tests.
var MemberJobChanged = memberJobChanged

// WaitingStatus exposes waitingStatus to the tests, which give it a Job that is not created.
var WaitingStatus = (*Reconciler).waitingStatus

// WaitingCrownJobs exposes the map function of the watch on the ClusterQueues to the tests.
var WaitingCrownJobs = (*Reconciler).waitingCrownJobs
