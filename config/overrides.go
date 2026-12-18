/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// The short API groups this provider publishes, under temporalcloud.crossplane.io.
const (
	groupNamespace = "namespace"
	groupIAM       = "iam"
	groupCloud     = "cloud"
	groupNexus     = "nexus"
)

// groupKindOverrides maps a Terraform resource name onto the short API group
// and kind its CRD should use.
//
// Upjet derives the group from the second word of the Terraform resource name,
// which would give one group per resource here. The resources are instead
// grouped by what they configure: namespaces, identity and access, account-wide
// cloud settings, and Nexus.
//
// The namespace kind is TemporalNamespace rather than Namespace so that it does
// not shadow the core Kubernetes Namespace in kubectl.
var groupKindOverrides = map[string]struct {
	group string
	kind  string
}{
	// namespace.temporalcloud.crossplane.io
	tfNamespace: {group: groupNamespace, kind: "TemporalNamespace"},
	"temporalcloud_namespace_search_attribute": {group: groupNamespace, kind: "SearchAttribute"},
	"temporalcloud_namespace_tags":             {group: groupNamespace, kind: "Tags"},
	"temporalcloud_namespace_export_sink":      {group: groupNamespace, kind: "ExportSink"},
	"temporalcloud_caller_rate_limit":          {group: groupNamespace, kind: "CallerRateLimit"},

	// iam.temporalcloud.crossplane.io
	"temporalcloud_user":            {group: groupIAM, kind: "User"},
	"temporalcloud_group":           {group: groupIAM, kind: "Group"},
	"temporalcloud_group_access":    {group: groupIAM, kind: "GroupAccess"},
	"temporalcloud_group_members":   {group: groupIAM, kind: "GroupMembers"},
	"temporalcloud_service_account": {group: groupIAM, kind: "ServiceAccount"},
	"temporalcloud_apikey":          {group: groupIAM, kind: "APIKey"},
	"temporalcloud_custom_role":     {group: groupIAM, kind: "CustomRole"},

	// cloud.temporalcloud.crossplane.io
	tfProject:                              {group: groupCloud, kind: "Project"},
	"temporalcloud_metrics_endpoint":       {group: groupCloud, kind: "MetricsEndpoint"},
	"temporalcloud_account_audit_log_sink": {group: groupCloud, kind: "AuditLogSink"},
	"temporalcloud_connectivity_rule":      {group: groupCloud, kind: "ConnectivityRule"},

	// nexus.temporalcloud.crossplane.io
	"temporalcloud_nexus_endpoint": {group: groupNexus, kind: "Endpoint"},
}

// GroupKindOverrides returns a ResourceOption that applies the group and kind
// overrides in groupKindOverrides.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if o, ok := groupKindOverrides[r.Name]; ok {
			r.ShortGroup = o.group
			r.Kind = o.kind
		}
	}
}
