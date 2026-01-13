/*
Copyright 2021 The ORC Authors.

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

package osclients

import (
	"context"
	"fmt"
	"iter"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack"
	"github.com/gophercloud/utils/v2/openstack/clientconfig"
)

/*
NovaMinimumMicroversion is the minimum Nova microversion supported by CAPO and ORC.
2.71 corresponds to OpenStack Stein

For the canonical description of Nova microversions, see
https://docs.openstack.org/nova/latest/reference/api-microversion-history.html

CAPO uses server tags, which were added in microversion 2.52.
CAPO supports multiattach volume types, which were added in microversion 2.60.
ORC supports server groups by specifying Policy/Rules instead of Policies, which were added in microversion 2.64.
ORC requires the use of microversion 2.71 to support ServerGroups field in Server response.
*/
const NovaMinimumMicroversion = "2.71"

type ApplicationCredentialClient interface {
	CreateApplicationCredential(ctx context.Context, opts applicationcredentials.CreateOptsBuilder) (*applicationcredentials.ApplicationCredential, error)
	GetApplicationCredential(ctx context.Context, id string) (*applicationcredentials.ApplicationCredential, error)
	DeleteApplicationCredential(ctx context.Context, id string) error
	ListApplicationCredentials(ctx context.Context, listOpts applicationcredentials.ListOptsBuilder) iter.Seq2[*applicationcredentials.ApplicationCredential, error]
}

type ApplicationCredentialClient struct{ client *gophercloud.ServiceClient }

// NewApplicationCredentialClient returns a new ApplicationCredential client.
func NewApplicationCredentialClient(providerClient *gophercloud.ProviderClient, providerClientOpts *clientconfig.ClientOpts) (EndpointClient, error) {
	client, err := openstack.NewIdentityV3(providerClient, gophercloud.EndpointOpts{
		Region:       providerClientOpts.RegionName,
		Availability: clientconfig.GetEndpointType(providerClientOpts.EndpointType),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create endpoint service client: %v", err)
	}

	return &endpointClient{client}, nil
}

func (c ApplicationCredentialClient) GetApplicationCredential(ctx context.Context, id string) (*applicationcredentials.ApplicationCredential, error) {
	return applicationcredentials.Get(ctx, c.client, id).Extract()
}

func (c ApplicationCredentialClient) CreateApplicationCredential(ctx context.Context, opts applicationcredentials.CreateOptsBuilder) (*applicationcredentials.ApplicationCredential, error) {
	return applicationcredentials.Create(ctx, c.client, opts).Extract()
}

func (c ApplicationCredentialClient) DeleteApplicationCredential(ctx context.Context, id string) error {
	return applicationcredentials.Delete(ctx, c.client, id).ExtractErr()
}

func (c ApplicationCredentialClient) ListApplicationCredentials(ctx context.Context, opts applicationcredentials.ListOptsBuilder) iter.Seq2[*applicationcredentials.ApplicationCredential, error] {
	pager := applicationcredentials.list(c.client, opts)
	return func(yield func(*applicationcredentials.ApplicationCredential, error) bool) {
		_ = pager.EachPage(ctx, yieldPage(applicationcredentials.ExtractApplicationCredentials, yield))
	}
}

type ApplicationCredentialErrorClient struct{ error }

// NewApplicationCredentialErrorClient returns a ApplicationCredentialClient in which every method returns the given error.
func NewApplicationCredentialErrorClient(e error) ApplicationCredentialClient {
	return ApplicationCredentialErrorClient{e}
}
func (e ApplicationCredentialErrorClient) CreateApplicationCredential(ctx context.Context, opts applicationcredentials.CreateOptsBuilder) (*applicationcredentials.ApplicationCredential, error) {
	return nil, e.error
}
func (e ApplicationCredentialErrorClient) GetApplicationCredential(ctx context.Context, id string) (*applicationcredentials.ApplicationCredential, error) {
	return nil, e.error
}
func (e ApplicationCredentialErrorClient) DeleteApplicationCredential(ctx context.Context, id string) error {
	return e.error
}
func (e ApplicationCredentialErrorClient) ListApplicationCredentials(_ context.Context, _ applicationcredentials.ListOptsBuilder) iter.Seq2[*applicationcredentials.ApplicationCredential, error] {
	return func(yield func(*applicationcredentials.ApplicationCredential, error) bool) {
		yield(nil, e.error)
	}
}
