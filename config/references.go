/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Terraform names that several tables in this package refer to.
const (
	tfNamespace = "temporalcloud_namespace"
	tfProject   = "temporalcloud_project"
)

// references wires the top-level ID arguments of each resource to the managed
// resource that owns that ID, so they can be set with a *Ref or *Selector
// instead of a literal ID. The referenced resource's external name is the
// Temporal Cloud ID, which is what every one of these arguments expects.
var references = map[string]map[string]string{
	tfNamespace: {
		"project_id":            tfProject,
		"connectivity_rule_ids": "temporalcloud_connectivity_rule",
	},
	"temporalcloud_namespace_search_attribute": {
		"namespace_id": tfNamespace,
	},
	"temporalcloud_namespace_tags": {
		"namespace_id": tfNamespace,
	},
	"temporalcloud_namespace_export_sink": {
		"namespace": tfNamespace,
	},
	"temporalcloud_caller_rate_limit": {
		"namespace_id": tfNamespace,
	},
	"temporalcloud_group_members": {
		"group_id": "temporalcloud_group",
		"users":    "temporalcloud_user",
	},
	"temporalcloud_connectivity_rule": {
		"project_id": tfProject,
	},
	"temporalcloud_nexus_endpoint": {
		"project_id": tfProject,
	},
}

// ConfigureReferences applies the references table. Upjet resolves a reference
// by Terraform resource name within the scope being generated, so the same
// table serves both the cluster-scoped and the namespaced APIs.
func ConfigureReferences(p *ujconfig.Provider) {
	for resource, refs := range references {
		for field, target := range refs {
			p.AddResourceConfigurator(resource, func(r *ujconfig.Resource) {
				r.References[field] = ujconfig.Reference{TerraformName: target}
			})
		}
	}
}
