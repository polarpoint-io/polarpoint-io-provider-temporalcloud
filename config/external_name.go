/*
Copyright 2026 The polarpoint.io authors.
*/

package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
//
// Temporal Cloud assigns almost every object an ID on create (a namespace, for
// instance, becomes "<name>.<account-id>"), so the external name annotation
// carries that ID and metadata.name is free to be whatever you like.
//
// temporalcloud_group_access is the exception: it manages the access of a group
// that already exists, and its "id" argument is that group's ID. The external
// name annotation is how you tell the provider which group to manage.
var ExternalNameConfigs = map[string]config.ExternalName{
	// namespace
	"temporalcloud_namespace":                  config.IdentifierFromProvider,
	"temporalcloud_namespace_search_attribute": config.IdentifierFromProvider,
	"temporalcloud_namespace_tags":             config.IdentifierFromProvider,
	"temporalcloud_namespace_export_sink":      config.IdentifierFromProvider,
	"temporalcloud_caller_rate_limit":          config.IdentifierFromProvider,

	// iam
	"temporalcloud_user":            config.IdentifierFromProvider,
	"temporalcloud_group":           config.IdentifierFromProvider,
	"temporalcloud_group_access":    config.ParameterAsIdentifier("id"),
	"temporalcloud_group_members":   config.IdentifierFromProvider,
	"temporalcloud_service_account": config.IdentifierFromProvider,
	"temporalcloud_apikey":          config.IdentifierFromProvider,
	"temporalcloud_custom_role":     config.IdentifierFromProvider,

	// cloud
	"temporalcloud_project":                config.IdentifierFromProvider,
	"temporalcloud_metrics_endpoint":       config.IdentifierFromProvider,
	"temporalcloud_account_audit_log_sink": config.IdentifierFromProvider,
	"temporalcloud_connectivity_rule":      config.IdentifierFromProvider,

	// nexus
	"temporalcloud_nexus_endpoint": config.IdentifierFromProvider,
}

// SkippedResources lists the Terraform resources deliberately left out of the
// generated API. Every resource of temporalio/temporalcloud is generated today.
var SkippedResources = []string{}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
