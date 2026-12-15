Access key commands accept policies with s3:ForceDeleteObject, the permission the MinIO server aursu.16 adds

### Fixes

- **Access key commands refused policies that list `s3:ForceDeleteObject`** (#36). The MinIO server of aursu/minio `RELEASE.2026-12-14T23-54-00Z.aursu.16` requires this action for a force-delete of an object (`mc rm --force --purge`), and its release notes ask administrators to add it to custom policies. mc checks a policy document itself before it sends it and before it prints it, and it did not know the action. These commands failed with "unsupported action 's3:ForceDeleteObject'":
  - `mc admin user svcacct add --policy`, `mc admin accesskey create --policy`, `mc idp ldap accesskey create --policy` and `mc idp ldap accesskey edit --policy`;
  - `mc admin user svcacct info --policy` and `mc admin user sts-info --policy`, on a key whose policy lists the action.

  `mc admin policy create` and `mc rm --force --purge` were not affected. The admin actions `admin:GenerateBatchJob`, `admin:ClusterInfo`, `admin:PoolList`, `admin:PoolInfo`, `admin:SetInfo` and `admin:DriveInfo` are now accepted in these commands too.

### Changed

- `mc find --name`/`--path` and `mc mirror --exclude`/`--exclude-bucket` match wildcard patterns in time proportional to the length of the name times the length of the pattern (#36). Before, a pattern with many `*` that did not match a long name could take exponential time. The results are the same.

### Dependencies

- `github.com/minio/pkg/v3` is replaced by `github.com/aursu/minio-pkg/v3 v3.1.3-aursu.2` (was upstream v3.1.0), the version the server aursu.16 uses (#36).
- The runtime base image `quay.io/rockylinux/rockylinux:9-ubi-micro` is pinned to its current digest.

The MinIO server image of aursu/minio bundles this `mc` from its next release on.
