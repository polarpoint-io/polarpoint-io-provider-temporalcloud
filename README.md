# provider-temporalcloud

![provider-temporalcloud](docs/images/hero.svg)

> [!IMPORTANT]
> **Unofficial provider.** This is a community project. It is not made, approved, endorsed or
> supported by Temporal Technologies, Inc. "Temporal" and "Temporal Cloud" are trademarks of their
> owner and are used here only to describe what the provider manages. Use it at your own risk, and
> contact Temporal support only about Temporal Cloud itself, not about this provider.

> [!WARNING]
> **Alpha.** Every kind is `v1alpha1` and has not yet been run against a live Temporal Cloud
> account. Try it on a test account before relying on it.

A [Crossplane](https://crossplane.io/) provider for [Temporal Cloud](https://temporal.io/cloud),
generated with [Upjet](https://github.com/crossplane/upjet) from the
[temporalio/temporalcloud](https://registry.terraform.io/providers/temporalio/temporalcloud) Terraform
provider ([docs](https://docs.temporal.io/cloud/terraform-provider)).

All 17 resources in terraform-provider-temporalcloud v1.13.0 are covered, each published as a
cluster-scoped CRD under `*.temporalcloud.crossplane.io` and a namespaced CRD under
`*.temporalcloud.m.crossplane.io`, which is 34 managed resource CRDs in total.

## Install

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-temporalcloud
spec:
  package: xpkg.crossplane.io/polarpoint-io/provider-temporalcloud:v0.1.0
```

## Credentials

The provider reads its Terraform provider configuration from a JSON secret whose keys are the
argument names of the Terraform provider.

| Key | Required | Meaning |
| --- | --- | --- |
| `api_key` | yes | A Temporal Cloud API key. Use a service account key with the account role you need. |
| `endpoint` | no | Cloud Ops API endpoint, `saas-api.tmprl.cloud:443` by default. |
| `allow_insecure` | no | `"true"` to skip TLS verification of the endpoint. Testing only. |
| `allowed_account_id` | no | Refuse to act on any account other than this one, as a guard against a key for the wrong account. |

```console
kubectl create secret generic temporalcloud-creds -n crossplane-system \
  --from-literal=credentials='{"api_key":"'"$TEMPORAL_CLOUD_API_KEY"'"}'
```

```yaml
apiVersion: temporalcloud.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: temporalcloud-creds
      namespace: crossplane-system
      key: credentials
```

Namespaced managed resources use either a namespaced `ProviderConfig` or a `ClusterProviderConfig`
in the `temporalcloud.m.crossplane.io` group. See `examples/namespaced/providerconfig/`.

## Usage

```yaml
apiVersion: namespace.temporalcloud.m.crossplane.io/v1alpha1
kind: TemporalNamespace
metadata:
  name: orders
  namespace: crossplane-system
spec:
  forProvider:
    name: orders
    regions: [aws-us-east-1]
    retentionDays: 14
    apiKeyAuth: true
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
---
apiVersion: namespace.temporalcloud.m.crossplane.io/v1alpha1
kind: SearchAttribute
metadata:
  name: orders-customer-id
  namespace: crossplane-system
spec:
  forProvider:
    name: CustomerId
    type: keyword
    namespaceIdRef:
      name: orders
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
```

More examples live in `examples/` (hand written) and `examples-generated/` (derived from the
Terraform registry docs).

## API groups

Upjet would derive a group per resource from the second word of each Terraform resource name. The
resources are instead grouped by what they configure. The mapping lives in
[config/overrides.go](config/overrides.go).

| Group | Kinds | Terraform resources |
| --- | --- | --- |
| `namespace.temporalcloud.crossplane.io` | TemporalNamespace, SearchAttribute, Tags, ExportSink, CallerRateLimit | `temporalcloud_namespace`, `_namespace_search_attribute`, `_namespace_tags`, `_namespace_export_sink`, `_caller_rate_limit` |
| `iam.temporalcloud.crossplane.io` | User, Group, GroupAccess, GroupMembers, ServiceAccount, APIKey, CustomRole | `temporalcloud_user`, `_group`, `_group_access`, `_group_members`, `_service_account`, `_apikey`, `_custom_role` |
| `cloud.temporalcloud.crossplane.io` | Project, MetricsEndpoint, AuditLogSink, ConnectivityRule | `temporalcloud_project`, `_metrics_endpoint`, `_account_audit_log_sink`, `_connectivity_rule` |
| `nexus.temporalcloud.crossplane.io` | Endpoint | `temporalcloud_nexus_endpoint` |

The namespace kind is `TemporalNamespace` rather than `Namespace` so it does not shadow the core
Kubernetes `Namespace` in kubectl. Every group also exists with an `.m.` infix for the namespaced
variants, for example `namespace.temporalcloud.m.crossplane.io`.

## References

Top-level ID arguments can be set with a `*Ref` or `*Selector` instead of a literal ID
([config/references.go](config/references.go)):

| Kind | Field | Refers to |
| --- | --- | --- |
| TemporalNamespace | `projectId`, `connectivityRuleIds` | Project, ConnectivityRule |
| SearchAttribute, Tags, CallerRateLimit | `namespaceId` | TemporalNamespace |
| ExportSink | `namespace` | TemporalNamespace |
| GroupMembers | `groupId`, `users` | Group, User |
| ConnectivityRule, Endpoint | `projectId` | Project |

IDs inside nested objects (for example `namespaceAccesses[].namespaceId` on User and
ServiceAccount, or `workerTarget.namespaceId` on Endpoint) take literal IDs.

## External names

Temporal Cloud assigns every object an ID on create (a namespace becomes `<name>.<account-id>`),
so the external name annotation carries that ID and `metadata.name` is free to be whatever you like.
To adopt an existing object, set `crossplane.io/external-name` to its ID and use
`managementPolicies: ["Observe", "Update", "LateInitialize"]`.

`GroupAccess` is the exception. It manages the access of a group that already exists, so set
`crossplane.io/external-name` to that group's ID; the provider does not create the group.

## Secrets

`APIKey` writes the generated key to its connection secret under `token`; set
`writeConnectionSecretToRef` to collect it. `Endpoint.description` is sensitive in the Terraform
provider and is therefore read from a secret through `descriptionSecretRef`.

## Delete protection

`TemporalNamespace.namespaceLifecycle.enableDeleteProtection` and
`Project.projectLifecycle.enableDeleteProtection` are honoured by Temporal Cloud. Set them back to
`false` before deleting the managed resource, or the delete will fail and keep retrying.

## Development

Regenerate everything after bumping `TERRAFORM_PROVIDER_VERSION` in the Makefile:

```console
make submodules
make generate
```

`make generate` pulls the Terraform provider schema, clones the provider's registry docs, scrapes
`config/provider-metadata.yaml`, then runs the Upjet pipeline, controller-gen and angryjet.

Run against a cluster:

```console
make run
```

Build and install:

```console
make all
make local-deploy
```

End-to-end tests with uptest need a real Temporal Cloud account. Put the credentials JSON in
`UPTEST_CLOUD_CREDENTIALS` and list the examples to run in `UPTEST_EXAMPLE_LIST`, then
`make e2e`.

## Report a bug

Open an [issue](https://github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/issues).
