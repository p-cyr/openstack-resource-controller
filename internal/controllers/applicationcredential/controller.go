package applicationcredential

import (
    ctrl "sigs.k8s.io/controller-runtime"

    openstackv1 "github.com/k-orc/openstack-resource-controller/api/v1alpha1"
    "github.com/k-orc/openstack-resource-controller/internal/reconciler"
)

func SetupWithManager(mgr ctrl.Manager) error {
    return reconciler.NewGenericController(
        mgr,
        &openstackv1.OpenStackApplicationCredential{},
        NewActuator(mgr.GetClient(), mgr.GetScheme()),
        NewStatusWriter(mgr.GetClient()),
    ).Setup()
}
