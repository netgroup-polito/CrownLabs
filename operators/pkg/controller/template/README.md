# Template controller

The unified operator starts this controller with `--enable-template` (Helm
`configurations.features.template`). If omitted, it inherits `--enable-instance`
for compatibility with existing deployments. Set it to `true` or `false` to
control Template protection independently of the Instance webhook.

The controller manages Templates in namespaces that match `--target-label` and
watches changes to namespace labels and Instance references.

## Deletion protection

The controller adds one `crownlabs.polito.it/instctrl-template-protection`
finalizer per Template. On deletion it checks all namespaces for Instances
referencing the Template by namespace and name. Stopped and terminating
Instances count until they disappear. The controller and the Instance webhook
use the manager's cache, which may briefly lag behind recent changes.

While the Template waits, the `DeletionBlocked` condition reports how many
Instances still reference it. The dashboard shows this message in the Templates
table. The Instance webhook rejects new references to a deleting Template.
Existing Instances can still restart with their original Template.

For LocalVM environments the snapshot controller also holds the published image
and PVC while any Template references them. Its `InUse` condition controls the
delete action in Images. An existing CDI clone can finish during deletion.
A failed clone or a reference to a name with no artifact does not hold deletion.
