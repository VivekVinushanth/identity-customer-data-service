/*
 * Copyright (c) (2025-2026), Choreo Labs LLC. (https://choreolabs.com).
 *
 * Choreo Labs licenses this file to you under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	profileModel "github.com/wso2/identity-customer-data-service/internal/profile/model"
	schemaModel "github.com/wso2/identity-customer-data-service/internal/profile_schema/model"
	schemaStore "github.com/wso2/identity-customer-data-service/internal/profile_schema/store"
	"github.com/wso2/identity-customer-data-service/internal/system/constants"
)

// Deleting an attribute from the schema leaves its values on the profiles. Every write of a profile carries
// what the profile has stored, so these tests cover that the writes still succeed, and remove the values.

// profileWithDeletedAttributes creates a profile with an identity attribute, two traits and application data,
// then deletes the identity attribute, one trait and the application data attribute from the schema.
func profileWithDeletedAttributes(t *testing.T, env *profileEnv) *profileModel.ProfileResponse {
	t.Helper()
	env.seedSchemaForApp(t, "app-1")
	created := env.create(t, profileModel.ProfileRequest{
		IdentityAttributes: map[string]interface{}{"email": "a@b.c"},
		Traits:             map[string]interface{}{"city": "Colombo", "tier": "gold"},
		ApplicationData:    map[string]interface{}{"app-1": map[string]interface{}{"theme": "dark"}},
	})
	for _, id := range []string{"attr-identity_attributes.email", "attr-traits.tier", "attr-app-1-theme"} {
		require.NoError(t, schemaStore.DeleteProfileSchemaAttributeByID(env.ctx, env.orgID, id))
	}
	return created
}

// requireDeletedValuesRemoved checks that the stored profile no longer has the values of the deleted identity
// attribute and trait. A write merges application data into what is stored, so it cannot remove the value of
// the deleted application data attribute; the write only has to succeed.
func requireDeletedValuesRemoved(t *testing.T, env *profileEnv, profileID string) {
	t.Helper()
	stored, err := env.svc.GetProfile(env.ctx, profileID, env.orgID)
	require.NoError(t, err)
	assert.NotContains(t, stored.IdentityAttributes, "email")
	assert.NotContains(t, stored.Traits, "tier")
}

func TestPatchOfAProfileSucceedsAfterOneOfItsAttributesIsDeleted(t *testing.T) {
	env := newProfileEnv(t)
	created := profileWithDeletedAttributes(t, env)

	patched, err := env.svc.PatchProfile(env.ctx, created.ProfileID, env.orgID, profileModel.ProfilePatchRequest{
		Traits: map[string]interface{}{"city": "Kandy"},
	})

	require.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"city": "Kandy"}, patched.Traits)
	requireDeletedValuesRemoved(t, env, created.ProfileID)
}

// TestUpdateThatCarriesTheStoredValuesSucceedsAfterAnAttributeIsDeleted covers the writes that send the
// whole stored profile back: a client that reads and writes a profile, the profile sync of a user update,
// and the link of a profile on login.
func TestUpdateThatCarriesTheStoredValuesSucceedsAfterAnAttributeIsDeleted(t *testing.T) {
	for name, write := range map[string]func(*profileEnv, string, profileModel.ProfileRequest) error{
		"update": func(env *profileEnv, id string, request profileModel.ProfileRequest) error {
			_, err := env.svc.UpdateProfile(env.ctx, id, env.orgID, request)
			return err
		},
		"link": func(env *profileEnv, id string, request profileModel.ProfileRequest) error {
			request.UserID = "u-1"
			_, err := env.svc.LinkProfile(env.ctx, id, env.orgID, request)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newProfileEnv(t)
			created := profileWithDeletedAttributes(t, env)

			err := write(env, created.ProfileID, profileModel.ProfileRequest{
				IdentityAttributes: created.IdentityAttributes,
				Traits:             map[string]interface{}{"city": "Kandy", "tier": "gold"},
				ApplicationData:    WideAppDataMap(created.ApplicationData),
			})

			require.NoError(t, err)
			requireDeletedValuesRemoved(t, env, created.ProfileID)
		})
	}
}

func TestNewValueOfADeletedAttributeIsStillRefused(t *testing.T) {
	env := newProfileEnv(t)
	created := profileWithDeletedAttributes(t, env)

	_, err := env.svc.UpdateProfile(env.ctx, created.ProfileID, env.orgID, profileModel.ProfileRequest{
		Traits: map[string]interface{}{"city": "Colombo", "tier": "silver"},
	})
	_ = requireStatus(t, err, http.StatusBadRequest)

	_, err = env.svc.PatchProfile(env.ctx, created.ProfileID, env.orgID, profileModel.ProfilePatchRequest{
		Traits: map[string]interface{}{"tier": "silver"},
	})
	_ = requireStatus(t, err, http.StatusBadRequest)
}

func TestPatchOfAProfileSucceedsAfterASubAttributeIsRemovedFromItsParent(t *testing.T) {
	env := newProfileEnv(t)
	err := schemaStore.AddProfileSchemaAttributesForScope(env.ctx, []schemaModel.ProfileSchemaAttribute{
		{AttributeID: "attr-address-city", AttributeName: "traits.address.city", Scope: constants.Traits,
			ValueType: constants.StringDataType, MergeStrategy: "overwrite", Mutability: constants.MutabilityReadWrite},
		{AttributeID: "attr-address-zip", AttributeName: "traits.address.zip", Scope: constants.Traits,
			ValueType: constants.StringDataType, MergeStrategy: "overwrite", Mutability: constants.MutabilityReadWrite},
		{AttributeID: "attr-address", AttributeName: "traits.address", Scope: constants.Traits,
			ValueType: constants.ComplexDataType, MergeStrategy: "overwrite", Mutability: constants.MutabilityReadWrite,
			SubAttributes: []schemaModel.SubAttribute{
				{AttributeID: "attr-address-city", AttributeName: "traits.address.city"},
				{AttributeID: "attr-address-zip", AttributeName: "traits.address.zip"},
			}},
	}, constants.Traits, env.orgID)
	require.NoError(t, err)
	created := env.create(t, profileModel.ProfileRequest{Traits: map[string]interface{}{
		"address": map[string]interface{}{"city": "Kandy", "zip": "20000"},
	}})
	_, err = env.db.Exec(`UPDATE profile_schema SET sub_attributes =
		'[{"attribute_id":"attr-address-city","attribute_name":"traits.address.city"}]'
		WHERE attribute_id = 'attr-address'`)
	require.NoError(t, err)

	patched, err := env.svc.PatchProfile(env.ctx, created.ProfileID, env.orgID, profileModel.ProfilePatchRequest{
		Traits: map[string]interface{}{"city": "Kandy"},
	})

	require.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"city": "Kandy"}, patched.Traits["address"])
}

func TestReadLeavesOutTheValuesOfDeletedAttributes(t *testing.T) {
	env := newProfileEnv(t)
	created := profileWithDeletedAttributes(t, env)
	stored, err := env.svc.GetProfile(env.ctx, created.ProfileID, env.orgID)
	require.NoError(t, err)
	require.Contains(t, stored.Traits, "tier", "the delete leaves the value stored")

	require.NoError(t, WithoutUndefinedAttributes(env.ctx, env.orgID, stored, nil))

	assert.Empty(t, stored.IdentityAttributes)
	assert.Equal(t, map[string]interface{}{"city": "Colombo"}, stored.Traits)
	assert.Empty(t, stored.ApplicationData, "an application left with no data is left out")
	require.NoError(t, WithoutUndefinedAttributes(env.ctx, env.orgID))
}
