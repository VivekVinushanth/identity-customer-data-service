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
	"context"
	"fmt"

	profileModel "github.com/wso2/identity-customer-data-service/internal/profile/model"
	"github.com/wso2/identity-customer-data-service/internal/profile_schema/model"
	schemaService "github.com/wso2/identity-customer-data-service/internal/profile_schema/service"
	"github.com/wso2/identity-customer-data-service/internal/system/constants"
	errors2 "github.com/wso2/identity-customer-data-service/internal/system/errors"
	"github.com/wso2/identity-customer-data-service/internal/system/log"
)

// WithoutUndefinedAttributes removes from the profiles the values of attributes that the schema of the
// organization does not define, nested sub-attributes included. Deleting an attribute from the schema leaves
// its values on the profiles until each is written again, and a read must not return them. The schema is read
// once for all the profiles.
func WithoutUndefinedAttributes(ctx context.Context, orgID string, profiles ...*profileModel.ProfileResponse) error {
	if len(profiles) == 0 {
		return nil
	}
	attrs, err := schemaService.GetEffectiveProfileSchemaAttributes(ctx, orgID)
	if err != nil {
		errMsg := fmt.Sprintf("Error retrieving the profile schema of organization: %s to read profiles", orgID)
		log.GetLogger().Debug(errMsg, log.Error(err))
		return errors2.NewServerError(errors2.ErrorMessage{
			Code:        errors2.GetProfile.Code,
			Message:     errors2.GetProfile.Message,
			Description: errMsg,
		}, err)
	}
	for _, profile := range profiles {
		if profile == nil {
			continue
		}
		profile.IdentityAttributes = model.WithoutUndefinedValues(profile.IdentityAttributes,
			constants.IdentityAttributes, attrs)
		profile.Traits = model.WithoutUndefinedValues(profile.Traits, constants.Traits, attrs)
		if profile.ApplicationData == nil {
			continue
		}
		appData := make(map[string]map[string]interface{}, len(profile.ApplicationData))
		for appID, values := range profile.ApplicationData {
			if defined := model.WithoutUndefinedAppValues(values, appID, attrs); len(defined) > 0 {
				appData[appID] = defined
			}
		}
		profile.ApplicationData = appData
	}
	return nil
}
