# k8s-backup-lib Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
### Added
- [#23] Unit status (`globalConfig`, `v2Dogus`, `dogus`, `components`), `backupCoverage` and `blueprintId` in the Restore status,
  so that clients get the same information about the restored units as about the backed up units
- [#23] `restoreCoverage` in the Restore status, which defines whether the restore restores the whole backup

### Changed
- Rename the type `BackupCoverage` to `Coverage` and its values `BackupCoverageFull`/`BackupCoveragePartial`
  to `CoverageFull`/`CoveragePartial`, because it describes the coverage of backups and restores

### Removed
- [#23] `units` in the Restore status, it was never set; use the unit status fields instead

### Fixed
- The CRDs accept the UnitState `Inconsistent`

## [v1.13.0] - 2026-12-10
### Added
- [#21] `startTimestamp` in the restore status to measure the restore timeout from
- UnitState `Inconsistent` for provider finished provider backups after timeout.

### Changed
- Methods of `RestoreStatus` use pointer receivers, consistent with `BackupStatus`

## [v1.12.0] - 2026-11-20
### Added
- [#16] Method to truncate backup names with a hash suffix.
  This allows us to fit backup names into Kubernetes label values while avoiding collisions.
- [#16] Constant for backup annotation key

### Changed
- [#18] UnitOptions to pointer type
- [#20] Misc becomes the Components unit

### Removed
- [#19] IgnoreMisc flag in UnitOptions

## [v1.11.0] - 2026-11-12
### Changed
- [#14] Update controller-gen to `v0.23.0` to generate OpenAPI schema and helper functions for ssa.

## [v1.10.0] - 2026-11-02
### Added
- [#12] Extend Backup and Restore CRDs for single dogu backups
  - `excludedDogus`, `excludedComponents` and `options` in the spec of Backup and Restore
  - unit status (`globalConfig`, `v2Dogus`, `dogus`, `components`, `misc`), `backupCoverage` and `blueprintId` in the Backup status
  - `fqdn` and `domain` of the system in the status of the `globalConfig` unit
  - `units` in the Restore status
  - every unit contains its terminal `state` (`Succeeded`, `Failed`, `Missing`), `reason`, `message` and an optional `providerRef`
  - `Units()` and `FailedUnits()` on the Backup status and `FailedUnits()` on the Restore status
  - shared constants for unit types and label/annotation keys of provider backups and restores
  - `UnitIdentifier` for the serialized list of expected units on provider backups
  - spec of Backup and Restore is immutable
- [#12] Server side applyconfigurations

### Changed
- [#12] **Breaking Change** Generate client by `client-gen` and move it to the project root.

## [v1.9.0] - 2026-08-31
### Changed
- [#9] Add Conditions to Backup, Restore and BackupSchedule

### Deprecated:
- Backup.status.status – use Backup.status.conditions instead
- Restore.status.status – use Restore.status.conditions instead
- BackupSchedule.status.status – use BackupSchedule.status.conditions instead

## [v1.8.0] - 2026-02-26
### Changed
- [#6] Update go dependencies

## [v1.7.0] - 2025-10-08
### Changed
- [#4] Update to k8s-io-libs v0.34.1

## [v1.6.0] - 2025-09-03
### Added
- Initalize backup-lib
  - migrate crd from k8s-backup-operator to lib

___
**Attention: The changelog below contains the changes made to the k8s-backuup-operator-crd in the
[k8s-backup-operator](https://github.com/cloudogu/k8s-backup-operator)-repository.
Thus, the issue numbers belong to the issues in the k8s-backup-operater-repository.**

## [v1.5.0] - 2025-07-17
### Added
- [#69] add metadata mapping for logLevel

## [v1.4.7] - 2025-07-11
### Changed
- [#67] Enhanced documentation and integrated other sources

## [v1.4.6] - 2025-06-26
### Fixed
- [#65] Empty namespace when creating synced backups caused error

## [v1.4.5] - 2025-06-06
### Changed
- [#63] Update version constraint to match latest velero version

## [v1.4.4] - 2025-06-05
### Changed
- [#61] Update velero dependency
- [#61] Restore status only for resources in group k8s.cloudogu.com

## [v1.4.3] - 2025-05-14
### Changed
- [#57] Update k8s-io-libs to v0.33.0

## [v1.4.2] - 2025-05-13
### Fixed
- [#59] Restore of an old ecosystem-certificate could make the ecosystem unavailable
### Changed
- [#59] Exclude ecosystem-certificate from cleanup

## [v1.4.1] - 2025-05-08
### Fixed
- [#54] Restore of the velero deployment disrupted the restore
    - Previously, the Velero deployment would get restored as well,
      which caused disruptions of the restore if the deployment is different
      from the one in the backup.
- [#56] Cleanup of backup components lead to errors after restore
    - This is because the component operator would detect a downgrade, which is not allowed.
      Or worse, an upgrade during the restore operation would cause it to fail.
### Changed
- [#54] Exclude all resources with label `k8s.cloudogu.com/part-of: backup` from restores.
- [#56] Exclude all backup-related components from cleanup when restoring.

## [v1.4.0] - 2025-05-07
### Added
- [#50] Exclude resources in cleanup before restore

## [v1.3.4] - 2025-04-30

### Changed
- [#51] Set sensible resource requests and limits

## [v1.3.3] - 2025-04-10
### Fixed
- [#44] Fixed resource ownerReferences after a restore of a previous backup
    - subsequently, this fixes the failure to fully delete some resources after a restore

## [v1.3.2] - 2025-04-03
### Fixed
- [#46] Fixed endless loop of reconciles because the image was not set in update manager and difference comparison
  did not check the cron job provider correctly
- [#46] Fixed missing CronJobs apiGroup in RBACs
- [#46] Add a waiting routine to fix race condition while deleting and restoring resources

### Added
- [#47] Add additional print columns and aliases to CRDs

## [v1.3.1] - 2024-12-19
### Fixed
- [#42] Removed unnecessary rbac proxy to fix CVE-2024-45337

## [v1.3.0] - 2024-12-05
### Added
- [#40] Add NetworkPolicy to deny all ingress traffic

## [v1.2.0] - 2024-11-29
### Changed
- [#37] Refactor rbac permissions to be more clear and better match the use cases

### Removed
- [#37] Leader election and leader election rbac permissions
- [#37] Metrics rbac permissions

### Fixed
- Do not abort restore when maintenance mode cannot be activated

## [v1.1.1] - 2024-10-29
### Fixed
- [#35] Use correct helm dependency constraint for `backup-operator-crd`.

## [v1.1.0] - 2024-10-28
### Changed
- [#33] Make imagePullSecrets configurable via helm values and use `ces-container-registries` as default.

## [v1.0.0] - 2024-10-18
### Changed
- [#31] Use cluster native config instead of the etcd.

## [v0.11.0] - 2024-09-18
### Changed
- [#29] Relicense to AGPL-3.0-only

## [v0.10.1] - 2024-01-10
### Fixed
- [#27] Added missing watch permission for statefulsets.
    - This is used when waiting for the etcd on maintenance switch.

### Changed
- [#14] Updated docs for installing and configuring `k8s-longhorn` and `k8s-velero`.

## [v0.10.0] - 2023-12-19
### Added
- [#23] Added docs for installing the operator in an existent Cloudogu EcoSystem and on an empty cluster.

### Fixed
- Fix value of label `k8s.cloudogu.com/part-of` in helm template do avoid deletion in cleanup process.

## [v0.9.0] - 2023-12-08
### Added
- [#14] Patch template for mirroring this component and its images
### Changed
- [#17] Replace create-backup-script with an operator subcommand.
  This way, the backup schedule cron job can use the same image as the operator.
- [#15] Delete kustomize structure and hold the operator yaml files just in a helm chart.

## [v0.8.0] - 2023-12-04
### Added
- [#19] Sync backup list with provider on operator startup

## [v0.7.0] - 2023-11-30
### Added
- [#13] Sync completed (velero) backups with backup CRs after a restore has finished

## [v0.6.0] - 2023-11-22
### Added
- [#11] Automated deletion of Backups via various retention strategies.

## [v0.5.0] - 2023-11-09
### Added
- [#8] Functionality to schedule backups via a `BackupSchedule` Resource

## [v0.4.0] - 2023-10-25
### Added
- [#7] Functionality to restore a backup to the namespace where the backup-operator is deployed
    - Before the restore is applied, resources in this namespace which are irrelevant to the backup process are removed to provide a clean slate
    - Currently, only the velero provider is supported

## [v0.3.0] - 2023-10-06
### Added
- [#3] Functionality to create a backup from the namespace where the backup-operator is deployed
    - Velero is used as a first provider.

## [v0.2.0] - 2023-10-05
### Added
- [#4] Add CRD-Release to Jenkinsfile

## [v0.1.0] - 2023-09-05

Initial release

