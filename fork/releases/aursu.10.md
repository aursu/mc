Access key expiry with days, LDAP session revocation by login name, retention and legal hold with Signature V2

### Fixes

- **`--expiry-duration` with days made a key that never expires** (#38). The access key commands read the flag with Go's duration parser, and any value it does not know became 0, "no expiry". So `mc admin accesskey create … --expiry-duration 7d` created a key without expiry, and `mc admin accesskey edit … --expiry-duration 7d` left the expiry as it was, both without a word. The flag now takes `d` and `w` as well (`7d`, `1w`, `1d12h`), and a value that does not parse, or is zero or negative, is an error. Affected: `mc admin accesskey create` and `edit`, `mc idp ldap accesskey create`, `create-with-login` and `edit`, `mc idp openid accesskey edit`.
- **`mc idp ldap accesskey sts-revoke` with a login name revoked nothing** (#39). It sent the user as an internal MinIO user, which the server takes as written, while LDAP sessions are stored under the user's DN. `mc idp ldap accesskey sts-revoke myminio bobfisher --all`, the command's own help example, printed "Successfully revoked all STS accounts for user bobfisher", and the sessions kept working. Now the server resolves the name to the DN. With the full DN, and with `--self --all`, revocation worked before and still does.
- **`mc retention` and `mc legalhold` stopped through an alias with `--api S3v2`** (#40). Since aursu/minio aursu.19 the server refuses a Signature V2 request in the header that carries a subresource V2 does not sign. The bucket's `?object-lock`, which these commands read before they act, is one of them; the object-level requests are signed. Every `retention set|info|clear` and `legalhold set|info|clear` on objects failed at that pre-check. They now go ahead, and the server decides. `mc retention … --default`, which works on the bucket's configuration itself, still fails with V2. Through a V4 alias nothing changes.
- **Settings whose value starts with `env` were dropped** (#41). mc reads `MC_HOST_<alias>`, `MC_REGION`, `MC_STS_ENDPOINT_<alias>`, `MC_WEB_IDENTITY_TOKEN_FILE_<alias>`, `MC_ROLE_ARN_<alias>` and the multipart settings through a library that sent every value starting with `env` to its remote lookup for `env://` URLs. Any other such value, for example the token file path `env/token`, failed there and was replaced by the default. Only `env://` and `env+tls://` values are looked up now.

### Changed

- Help (#37, #39): `mc anonymous --help` lists `mc anonymous links TARGET`. The `--self` examples of `mc admin accesskey sts-revoke` and `mc idp ldap accesskey sts-revoke` add `--all`, which the command requires. The `accesskey edit` examples write `--expiry-duration` with two dashes. The examples of `mc idp openid accesskey enable` and `disable` say "OpenID access key".

### Dependencies

- `github.com/aursu/minio-pkg/v3` `v3.1.3-aursu.3` (was `v3.1.3-aursu.2`), the version the server aursu.20 will use (#41).

The MinIO server image of aursu/minio bundles this `mc` from its next release on.
