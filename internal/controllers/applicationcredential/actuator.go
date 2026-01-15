/*
Copyright 2026 The ORC Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package applicationcredential

import (
	"context"
	"iter"

	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/applicationcredentials"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	orcv1alpha1 "github.com/k-orc/openstack-resource-controller/v2/api/v1alpha1"
	"github.com/k-orc/openstack-resource-controller/v2/internal/controllers/generic/interfaces"
	"github.com/k-orc/openstack-resource-controller/v2/internal/controllers/generic/progress"
	"github.com/k-orc/openstack-resource-controller/v2/internal/logging"
	"github.com/k-orc/openstack-resource-controller/v2/internal/osclients"
	orcerrors "github.com/k-orc/openstack-resource-controller/v2/internal/util/errors"
)

// OpenStack resource types
type (
	osResourceT = applicationcredentials.ApplicationCredential

	createResourceActuator = interfaces.CreateResourceActuator[orcObjectPT, orcObjectT, filterT, osResourceT]
	deleteResourceActuator = interfaces.DeleteResourceActuator[orcObjectPT, orcObjectT, osResourceT]
	resourceReconciler     = interfaces.ResourceReconciler[orcObjectPT, osResourceT]
	helperFactory          = interfaces.ResourceHelperFactory[orcObjectPT, orcObjectT, resourceSpecT, filterT, osResourceT]
)

type applicationcredentialActuator struct {
	osClient  osclients.ApplicationCredentialClient
	k8sClient client.Client
}

var _ createResourceActuator = applicationcredentialActuator{}
var _ deleteResourceActuator = applicationcredentialActuator{}

func (applicationcredentialActuator) GetResourceID(osResource *osResourceT) string {
	return osResource.ID
}

func (actuator applicationcredentialActuator) GetOSResourceByID(ctx context.Context, id string) (*osResourceT, progress.ReconcileStatus) {
	resource, err := actuator.osClient.GetApplicationCredential(ctx, id)
	if err != nil {
		return nil, progress.WrapError(err)
	}
	return resource, nil
}

func (actuator applicationcredentialActuator) ListOSResourcesForAdoption(ctx context.Context, orcObject orcObjectPT) (iter.Seq2[*osResourceT, error], bool) {
	resourceSpec := orcObject.Spec.Resource
	if resourceSpec == nil {
		return nil, false
	}

	listOpts := applicationcredentials.ListOpts{
		Name:        getResourceName(orcObject),
		Description: ptr.Deref(resourceSpec.Description, ""),
		Unrestricted: string(ptr.Deref(filter.Unrestricted, "")),
		ProjectID: string(ptr.Deref(filter.ProjectID, "")),
		Roles: string(ptr.Deref(filter.Roles, "")),
		ExpiresAt: string(ptr.Deref(filter.ExpiresAt, ""))
	}

	return actuator.osClient.ListApplicationCredentials(ctx, listOpts), true
}

func (actuator applicationcredentialActuator) ListOSResourcesForImport(ctx context.Context, obj orcObjectPT, filter filterT) (iter.Seq2[*osResourceT, error], progress.ReconcileStatus) {
	listOpts := applicationcredentials.ListOpts{
		Name:        string(ptr.Deref(filter.Name, "")),
		Description: string(ptr.Deref(filter.Description, "")),
		Unrestricted: string(ptr.Deref(filter.Unrestricted, "")),
		ProjectID: string(ptr.Deref(filter.ProjectID, "")),
		Roles: string(ptr.Deref(filter.Roles, "")),
		ExpiresAt: string(ptr.Deref(filter.ExpiresAt, ""))
	}

	return actuator.osClient.ListApplicationCredentials(ctx, listOpts), nil
}

func (actuator applicationcredentialActuator) CreateResource(ctx context.Context, obj orcObjectPT) (*osResourceT, progress.ReconcileStatus) {
	resource := obj.Spec.Resource

	if resource == nil {
		// Should have been caught by API validation
		return nil, progress.WrapError(
			orcerrors.Terminal(orcv1alpha1.ConditionReasonInvalidConfiguration, "Creation requested, but spec.resource is not set"))
	}
	createOpts := applicationcredentials.CreateOpts{
		Name:        resource.Name,
		Description: ptr.Deref(resource.Description, ""),
		Unrestricted: resource.Unrestricted, 
		Secret: resource.Secret, 
		ProjectID: resource.ProjectID, 
		Roles: resources.Roles, 
		ExpiresAt: resources.ExpiresAt, 
		AccessRules: resources.AccessRules, 
		Links: resources.Links
	}

	osResource, err := actuator.osClient.CreateApplicationCredential(ctx, createOpts)
	if err != nil {
		// We should require the spec to be updated before retrying a create which returned a conflict
		if !orcerrors.IsRetryable(err) {
			err = orcerrors.Terminal(orcv1alpha1.ConditionReasonInvalidConfiguration, "invalid configuration creating resource: "+err.Error(), err)
		}
		return nil, progress.WrapError(err)
	}

	return osResource, nil
}

func (actuator applicationcredentialActuator) DeleteResource(ctx context.Context, _ orcObjectPT, resource *osResourceT) progress.ReconcileStatus {
	return progress.WrapError(actuator.osClient.DeleteApplicationCredential(ctx, resource.ID))
}

func (actuator applicationcredentialActuator) updateResource(ctx context.Context, obj orcObjectPT, osResource *osResourceT) progress.ReconcileStatus {
	log := ctrl.LoggerFrom(ctx)
	resource := obj.Spec.Resource
	if resource == nil {
		// Should have been caught by API validation
		return progress.WrapError(
			orcerrors.Terminal(orcv1alpha1.ConditionReasonInvalidConfiguration, "Update requested, but spec.resource is not set"))
	}

	updateOpts := applicationcredentials.UpdateOpts{}

	handleNameUpdate(&updateOpts, obj, osResource)
	handleDescriptionUpdate(&updateOpts, resource, osResource)
	handleUnrestrictedUpdate(&updateOpts, resource, osResource)
	handleSecretUpdate(&updateOpts, resource, osResource)
	handleProjectIDUpdate(&updateOpts, resource, osResource)
	handleRolesUpdate(&updateOpts, resource, osResource)
	handleExpiresAtUpdate(&updateOpts, resource, osResource)
	handleAccessRulesUpdate(&updateOpts, resource, osResource)
	handleLinksUpdate(&updateOpts, resource, osResource)


	needsUpdate, err := needsUpdate(updateOpts)
	if err != nil {
		return progress.WrapError(
			orcerrors.Terminal(orcv1alpha1.ConditionReasonInvalidConfiguration, "invalid configuration updating resource: "+err.Error(), err))
	}
	if !needsUpdate {
		log.V(logging.Debug).Info("No changes")
		return nil
	}

	_, err = actuator.osClient.UpdateApplicationCredential(ctx, osResource.ID, updateOpts)

	// We should require the spec to be updated before retrying an update which returned a conflict
	if orcerrors.IsConflict(err) {
		err = orcerrors.Terminal(orcv1alpha1.ConditionReasonInvalidConfiguration, "invalid configuration updating resource: "+err.Error(), err)
	}

	if err != nil {
		return progress.WrapError(err)
	}

	return progress.NeedsRefresh()
}

func needsUpdate(updateOpts applicationcredentials.UpdateOpts) (bool, error) {
	updateOptsMap, err := updateOpts.ToApplicationCredentialUpdateMap()
	if err != nil {
		return false, err
	}

	updateMap, ok := updateOptsMap["application_credential"].(map[string]any)
	if !ok {
		updateMap = make(map[string]any)
	}

	return len(updateMap) > 0, nil
}

func handleNameUpdate(updateOpts *applicationcredentials.UpdateOpts, obj orcObjectPT, osResource *osResourceT) {
	name := getResourceName(obj)
	if osResource.Name != name {
		updateOpts.Name = &name
	}
}

func handleDescriptionUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	description := ptr.Deref(resource.Description, "")
	if osResource.Description != description {
		updateOpts.Description = &description
	}
}

func handleUnrestrictedUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	unrestricted := ptr.Deref(resource.Unrestricted, "")
	if osResource.Unrestricted != unrestricted {
		updateOpts.Unrestricted = &unrestricted
	}
}

func handleSecretUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	secret := ptr.Deref(resource.Secret, "")
	if osResource.Secret != secret {
		updateOpts.Secret = &secret
	}
}

func handleProjectIDUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	projectID := ptr.Deref(resource.ProjectID, "")
	if osResource.projectID != projectID {
		updateOpts.projectID = &projectID
	}
}

func handleRolesUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	roles := ptr.Deref(resource.Roles, "")
	if osResource.Roles != roles {
		updateOpts.Roles = &roles
	}
}

func handleExpiresAtUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	expiresAt := ptr.Deref(resource.ExpiresAt, "")
	if osResource.ExpiresAt != expiresAt {
		updateOpts.ExpiresAt = &expiresAt
	}
}

func handleAccessRulesUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	AccessRules := ptr.Deref(resource.AccessRules, "")
	if osResource.AccessRules != accessRules {
		updateOpts.AccessRules = &accessRules
	}
}

func handleLinksUpdate(updateOpts *applicationcredentials.UpdateOpts, resource *resourceSpecT, osResource *osResourceT) {
	Links := ptr.Deref(resource.Links, "")
	if osResource.Links != links {
		updateOpts.Links = &links
	}
}


func (actuator applicationcredentialActuator) GetResourceReconcilers(ctx context.Context, orcObject orcObjectPT, osResource *osResourceT, controller interfaces.ResourceController) ([]resourceReconciler, progress.ReconcileStatus) {
	return []resourceReconciler{
		actuator.updateResource,
	}, nil
}

type applicationcredentialHelperFactory struct{}

var _ helperFactory = applicationcredentialHelperFactory{}

func newActuator(ctx context.Context, orcObject *orcv1alpha1.ApplicationCredential, controller interfaces.ResourceController) (applicationcredentialActuator, progress.ReconcileStatus) {
	log := ctrl.LoggerFrom(ctx)

	// Ensure credential secrets exist and have our finalizer
	_, reconcileStatus := credentialsDependency.GetDependencies(ctx, controller.GetK8sClient(), orcObject, func(*corev1.Secret) bool { return true })
	if needsReschedule, _ := reconcileStatus.NeedsReschedule(); needsReschedule {
		return applicationcredentialActuator{}, reconcileStatus
	}

	clientScope, err := controller.GetScopeFactory().NewClientScopeFromObject(ctx, controller.GetK8sClient(), log, orcObject)
	if err != nil {
		return applicationcredentialActuator{}, progress.WrapError(err)
	}
	osClient, err := clientScope.NewApplicationCredentialClient()
	if err != nil {
		return applicationcredentialActuator{}, progress.WrapError(err)
	}

	return applicationcredentialActuator{
		osClient:  osClient,
		k8sClient: controller.GetK8sClient(),
	}, nil
}

func (applicationcredentialHelperFactory) NewAPIObjectAdapter(obj orcObjectPT) adapterI {
	return applicationcredentialAdapter{obj}
}

func (applicationcredentialHelperFactory) NewCreateActuator(ctx context.Context, orcObject orcObjectPT, controller interfaces.ResourceController) (createResourceActuator, progress.ReconcileStatus) {
	return newActuator(ctx, orcObject, controller)
}

func (applicationcredentialHelperFactory) NewDeleteActuator(ctx context.Context, orcObject orcObjectPT, controller interfaces.ResourceController) (deleteResourceActuator, progress.ReconcileStatus) {
	return newActuator(ctx, orcObject, controller)
}
