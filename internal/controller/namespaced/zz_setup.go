// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	auditlogsink "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/cloud/auditlogsink"
	connectivityrule "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/cloud/connectivityrule"
	metricsendpoint "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/cloud/metricsendpoint"
	project "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/cloud/project"
	apikey "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/apikey"
	customrole "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/customrole"
	group "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/group"
	groupaccess "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/groupaccess"
	groupmembers "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/groupmembers"
	serviceaccount "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/serviceaccount"
	user "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/iam/user"
	callerratelimit "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/namespace/callerratelimit"
	exportsink "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/namespace/exportsink"
	searchattribute "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/namespace/searchattribute"
	tags "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/namespace/tags"
	temporalnamespace "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/namespace/temporalnamespace"
	endpoint "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/nexus/endpoint"
	providerconfig "github.com/polarpoint-io/polarpoint-io-provider-temporalcloud/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		auditlogsink.Setup,
		connectivityrule.Setup,
		metricsendpoint.Setup,
		project.Setup,
		apikey.Setup,
		customrole.Setup,
		group.Setup,
		groupaccess.Setup,
		groupmembers.Setup,
		serviceaccount.Setup,
		user.Setup,
		callerratelimit.Setup,
		exportsink.Setup,
		searchattribute.Setup,
		tags.Setup,
		temporalnamespace.Setup,
		endpoint.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		auditlogsink.SetupGated,
		connectivityrule.SetupGated,
		metricsendpoint.SetupGated,
		project.SetupGated,
		apikey.SetupGated,
		customrole.SetupGated,
		group.SetupGated,
		groupaccess.SetupGated,
		groupmembers.SetupGated,
		serviceaccount.SetupGated,
		user.SetupGated,
		callerratelimit.SetupGated,
		exportsink.SetupGated,
		searchattribute.SetupGated,
		tags.SetupGated,
		temporalnamespace.SetupGated,
		endpoint.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		auditlogsink.SetupWebhookWithManager,
		connectivityrule.SetupWebhookWithManager,
		metricsendpoint.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		apikey.SetupWebhookWithManager,
		customrole.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		groupaccess.SetupWebhookWithManager,
		groupmembers.SetupWebhookWithManager,
		serviceaccount.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		callerratelimit.SetupWebhookWithManager,
		exportsink.SetupWebhookWithManager,
		searchattribute.SetupWebhookWithManager,
		tags.SetupWebhookWithManager,
		temporalnamespace.SetupWebhookWithManager,
		endpoint.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
