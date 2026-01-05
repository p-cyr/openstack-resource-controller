package applicationcredential

import (
    "context"
    "time"

    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "sigs.k8s.io/controller-runtime/pkg/client"

    openstackv1 "github.com/k-orc/openstack-resource-controller/api/v1alpha1"
)

type StatusWriter struct{ k8s client.Client }

func NewStatusWriter(k client.Client) *StatusWriter { return &StatusWriter{k8s: k} }

func (w *StatusWriter) SetAvailable(ctx context.Context, obj *openstackv1.OpenStackApplicationCredential) error {
    cond := metav1.Condition{
        Type:               "Available",
        Status:             metav1.ConditionTrue,
        LastTransitionTime: metav1.NewTime(time.Now()),
        Reason:             "Reconciled",
        Message:            "Application credential is ready",
    }
    obj.Status.Conditions = []metav1.Condition{cond}
    return w.k8s.Status().Update(ctx, obj)
}
