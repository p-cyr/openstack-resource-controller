package applicationcredential

import (
    "context"
    "fmt"
    "net/http"
    "strings"

    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/types"
    "sigs.k8s.io/controller-runtime/pkg/client"

    openstackv1 "github.com/k-orc/openstack-resource-controller/api/v1alpha1"
    "github.com/k-orc/openstack-resource-controller/internal/osclient"

    "github.com/gophercloud/gophercloud/v2"
    "github.com/gophercloud/gophercloud/v2/openstack"
)

type Actuator struct {
    k8s client.Client
}

func NewActuator(k8s client.Client, _ interface{}) *Actuator {
    return &Actuator{k8s: k8s}
}

func (a *Actuator) Create(ctx context.Context, res client.Object) (string, error) {
    obj := res.(*openstackv1.OpenStackApplicationCredential)

    provider, err := osclient.AuthenticatedProvider(ctx, obj.Namespace)
    if err != nil {
        return "", err
    }
    ident, err := openstack.NewIdentityV3(ctx, provider, gophercloud.EndpointOpts{})
    if err != nil {
        return "", err
    }

    userID, projectID, err := currentUserAndProject(ctx, ident)
    if err != nil {
        return "", err
    }

    body := map[string]any{
        "application_credential": map[string]any{
            "name":         obj.Spec.Name,
            "description":  valueOrNil(obj.Spec.Description),
            "expires_at":   valueOrNil(obj.Spec.ExpiresAt),
            "roles":        toRoleObjects(obj.Spec.Roles),
            "unrestricted": obj.Spec.Unrestricted != nil && *obj.Spec.Unrestricted,
            "access_rules": toAccessRuleObjects(obj.Spec.AccessRules),
        },
    }

    // Provided secret (optional)
    if obj.Spec.ProvidedSecretRef != nil {
        sec, err := a.getSecret(ctx, obj.Namespace, obj.Spec.ProvidedSecretRef)
        if err != nil {
            return "", err
        }
        s := strings.TrimSpace(string(sec.Data[keyOrDefault(obj.Spec.ProvidedSecretRef.Key)]))
        if s != "" {
            body["application_credential"].(map[string]any)["secret"] = s
        }
    }

    url := ident.ServiceURL("users", userID, "application_credentials")
    var result struct {
        AppCred struct {
            ID           string   `json:"id"`
            ProjectID    string   `json:"project_id"`
            Roles        []roleObj `json:"roles"`
            Secret       string   `json:"secret"`
            Unrestricted bool     `json:"unrestricted"`
            ExpiresAt    *string  `json:"expires_at"`
        } `json:"application_credential"`
    }

    _, err = ident.Post(ctx, url, body, &result, &gophercloud.RequestOpts{OkCodes: []int{http.StatusCreated}})
    if err != nil {
        return "", err
    }

    // Default secret target: <metadata.name>/applicationCredentialSecret
    tgt := defaultSecretTarget(obj)
    if obj.Spec.SecretTarget != nil {
        tgt = *obj.Spec.SecretTarget
    }

    // Persist the one-time secret if Keystone returned it
    if result.AppCred.Secret != "" {
        if err := a.writeSecret(ctx, obj.Namespace, &tgt, result.AppCred.Secret); err != nil {
            return "", fmt.Errorf("created application credential but failed to store secret: %w", err)
        }
        obj.Status.SecretStored = true
    }

    obj.Status.ID = result.AppCred.ID
    obj.Status.ProjectID = projectID
    obj.Status.Roles = extractRoleNames(result.AppCred.Roles)
    obj.Status.Unrestricted = result.AppCred.Unrestricted
    obj.Status.ExpiresAt = result.AppCred.ExpiresAt

    return result.AppCred.ID, nil
}

func (a *Actuator) Delete(ctx context.Context, res client.Object) error {
    obj := res.(*openstackv1.OpenStackApplicationCredential)

    if obj.Spec.ManagementPolicy == openstackv1.ManagementPolicyUnmanaged || obj.Spec.OnDelete == openstackv1.OnDeleteDetach {
        return nil
    }

    provider, err := osclient.AuthenticatedProvider(ctx, obj.Namespace)
    if err != nil {
        return err
    }
    ident, err := openstack.NewIdentityV3(ctx, provider, gophercloud.EndpointOpts{})
    if err != nil {
        return err
    }

    userID, _, err := currentUserAndProject(ctx, ident)
    if err != nil {
        return err
    }
    url := ident.ServiceURL("users", userID, "application_credentials", obj.Status.ID)
    _, err = ident.Delete(ctx, url, &gophercloud.RequestOpts{OkCodes: []int{http.StatusNoContent}})
    return err
}

func (a *Actuator) Import(ctx context.Context, res client.Object) (string, error) {
    obj := res.(*openstackv1.OpenStackApplicationCredential)

    provider, err := osclient.AuthenticatedProvider(ctx, obj.Namespace)
    if err != nil {
        return "", err
    }
    ident, err := openstack.NewIdentityV3(ctx, provider, gophercloud.EndpointOpts{})
    if err != nil {
        return "", err
    }
    userID, _, err := currentUserAndProject(ctx, ident)
    if err != nil {
        return "", err
    }

    url := ident.ServiceURL("users", userID, "application_credentials", obj.Status.ID)
    var dummy map[string]any
    _, err = ident.Get(ctx, url, &dummy, nil)
    if err != nil {
        return "", err
    }
    return obj.Status.ID, nil
}

// --- helpers ---

func defaultSecretTarget(obj *openstackv1.OpenStackApplicationCredential) openstackv1.SecretTarget {
    return openstackv1.SecretTarget{ Name: obj.Name, Key: "applicationCredentialSecret" }
}

func (a *Actuator) getSecret(ctx context.Context, ns string, ref *openstackv1.SecretTarget) (*corev1.Secret, error) {
    var s corev1.Secret
    if err := a.k8s.Get(ctx, types.NamespacedName{Namespace: ns, Name: ref.Name}, &s); err != nil {
        return nil, err
    }
    return &s, nil
}

func (a *Actuator) writeSecret(ctx context.Context, ns string, ref *openstackv1.SecretTarget, val string) error {
    key := keyOrDefault(ref.Key)
    sec := &corev1.Secret{}
    nn := types.NamespacedName{Namespace: ns, Name: ref.Name}
    err := a.k8s.Get(ctx, nn, sec)
    if client.IgnoreNotFound(err) != nil {
        return err
    }
    if err != nil {
        // NotFound -> create
        sec.Namespace = ns
        sec.Name = ref.Name
        sec.StringData = map[string]string{key: val}
        return a.k8s.Create(ctx, sec)
    }
    if sec.StringData == nil {
        sec.StringData = map[string]string{}
    }
    sec.StringData[key] = val
    return a.k8s.Update(ctx, sec)
}

func keyOrDefault(k string) string {
    if k == "" {
        return "applicationCredentialSecret"
    }
    return k
}

func valueOrNil(s *string) any {
    if s == nil || *s == "" {
        return nil
    }
    return *s
}

type roleObj struct {
    Name string `json:"name"`
}

func toRoleObjects(roles []string) []roleObj {
    out := make([]roleObj, 0, len(roles))
    for _, r := range roles {
        out = append(out, roleObj{Name: r})
    }
    return out
}

func extractRoleNames(in []roleObj) []string {
    out := make([]string, 0, len(in))
    for _, r := range in {
        out = append(out, r.Name)
    }
    return out
}

// TODO: implement via GET /v3/auth/tokens with X-Subject-Token = ident.TokenID
func currentUserAndProject(ctx context.Context, ident *gophercloud.ServiceClient) (string, string, error) {
    // Implement ident.Get("auth/tokens", ...) and parse token.user.id, token.project.id
    return "user-id", "project-id", nil
}
