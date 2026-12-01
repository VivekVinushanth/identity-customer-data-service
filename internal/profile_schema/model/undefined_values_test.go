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

package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// traitSchema defines traits.city, and traits.address with only its city sub-attribute.
func traitSchema() []ProfileSchemaAttribute {
	return []ProfileSchemaAttribute{
		{AttributeName: "traits.city", ValueType: "string"},
		{AttributeName: "traits.address", ValueType: "complex", SubAttributes: []SubAttribute{
			{AttributeName: "traits.address.city"},
		}},
		{AttributeName: "traits.address.city", ValueType: "string"},
		{AttributeName: "traits.contacts", ValueType: "complex", MultiValued: true, SubAttributes: []SubAttribute{
			{AttributeName: "traits.contacts.email"},
		}},
		{AttributeName: "traits.contacts.email", ValueType: "string"},
	}
}

func TestWithoutStaleValuesLeavesOutStoredValuesOfUndefinedAttributes(t *testing.T) {
	stored := map[string]interface{}{
		"city":     "Kandy",
		"tier":     "gold",
		"address":  map[string]interface{}{"city": "Kandy", "zip": "20000"},
		"contacts": []interface{}{map[string]interface{}{"email": "a@b.c", "phone": "111"}},
	}
	values := map[string]interface{}{
		"city":     "Colombo",
		"tier":     "gold",
		"address":  map[string]interface{}{"city": "Colombo", "zip": "20000"},
		"contacts": []interface{}{map[string]interface{}{"email": "x@b.c", "phone": "111"}},
	}

	got := WithoutStaleValues(values, stored, "traits", traitSchema())

	require.Equal(t, map[string]interface{}{
		"city":     "Colombo",
		"address":  map[string]interface{}{"city": "Colombo"},
		"contacts": []interface{}{map[string]interface{}{"email": "x@b.c"}},
	}, got)
}

func TestWithoutStaleValuesKeepsNewOrChangedValuesOfUndefinedAttributes(t *testing.T) {
	stored := map[string]interface{}{
		"tier":    "gold",
		"address": map[string]interface{}{"zip": "20000"},
	}
	values := map[string]interface{}{
		"tier":    "silver",
		"nope":    "x",
		"address": map[string]interface{}{"zip": "10000"},
	}

	got := WithoutStaleValues(values, stored, "traits", traitSchema())

	require.Equal(t, values, got, "the validation of the write refuses them")
}

func TestWithoutStaleValuesDoesNotChangeItsInput(t *testing.T) {
	address := map[string]interface{}{"city": "Kandy", "zip": "20000"}
	values := map[string]interface{}{"address": address}

	WithoutStaleValues(values, values, "traits", traitSchema())

	require.Equal(t, map[string]interface{}{"city": "Kandy", "zip": "20000"}, address)
}

func TestWithoutUndefinedValuesLeavesOutEveryUndefinedValue(t *testing.T) {
	values := map[string]interface{}{
		"city":    "Kandy",
		"tier":    "gold",
		"address": map[string]interface{}{"city": "Kandy", "zip": "20000"},
	}

	got := WithoutUndefinedValues(values, "traits", traitSchema())

	require.Equal(t, map[string]interface{}{
		"city":    "Kandy",
		"address": map[string]interface{}{"city": "Kandy"},
	}, got)
	require.Nil(t, WithoutUndefinedValues(nil, "traits", traitSchema()))
}
