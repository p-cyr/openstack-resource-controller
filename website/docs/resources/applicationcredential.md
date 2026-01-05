# Application Credential (Keystone)

An Application Credential lets an application authenticate to Keystone without embedding a user's password, with optional role restrictions, expiration, and fine-grained access rules. The secret is returned only once at creation time—store it immediately.

## Resource

Kind: `OpenStackApplicationCredential`  
API Group/Version: `openstack.k-orc.cloud/v1alpha1`

### Spec fields

- `name` (string, required)
- `description` (string, optional)
- `expiresAt` (RFC3339 string, optional)
- `roles` (array of strings, optional)
- `unrestricted` (bool, optional)
- `accessRules` (list, optional) — `{method, path, service}`
- `secretTarget` (object, optional) — defaults to Secret `<metadata.name>` key `applicationCredentialSecret`
- `providedSecretRef` (object, optional) — supply your own secret from a Kubernetes Secret
- `managementPolicy` (Managed | Unmanaged)
- `onDelete` (Delete | Detach)

### Status fields

- `id`, `projectID`, `roles`, `unrestricted`, `expiresAt`, `secretStored`

## Examples

### Default secret storage (no `secretTarget`)

```yaml
apiVersion: openstack.k-orc.cloud/v1alpha1
kind: OpenStackApplicationCredential
metadata:
  name: ci-agent
spec:
  name: ci-agent
  roles: ["member"]
  expiresAt: "2026-12-31T23:59:59Z"
  accessRules:
    - method: GET
      path: "/v2.1/servers"
      service: "compute"
  managementPolicy: Managed
  onDelete: Delete
``


