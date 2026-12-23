// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package cloudstack

import (
	"encoding/base64"

	"go.uber.org/mock/gomock"

	"testing"

	"github.com/apache/cloudstack-go/v2/cloudstack"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestApplyUserDataFilters(t *testing.T) {
	userdata := &cloudstack.UserData{
		Id:       "userdata-123",
		Name:     "web-server-init",
		Account:  "admin",
		Domainid: "domain-123",
	}

	tests := []struct {
		name       string
		filterName string
		filter     string
		wantMatch  bool
		wantError  bool
	}{
		{
			name:       "match by name",
			filterName: "name",
			filter:     "^web-server-init$",
			wantMatch:  true,
		},
		{
			name:       "match by ID",
			filterName: "id",
			filter:     "^userdata-123$",
			wantMatch:  true,
		},
		{
			name:       "match by account",
			filterName: "account",
			filter:     "^admin$",
			wantMatch:  true,
		},
		{
			name:       "match by domain ID",
			filterName: "domainid",
			filter:     "^domain-123$",
			wantMatch:  true,
		},
		{
			name:       "non-matching filter",
			filterName: "name",
			filter:     "^another-name$",
			wantMatch:  false,
		},
		{
			name:       "invalid regular expression",
			filterName: "name",
			filter:     "[invalid",
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, dataSourceCloudstackUserData().Schema, map[string]interface{}{
				"filter": []interface{}{
					map[string]interface{}{
						"name":  tt.filterName,
						"value": tt.filter,
					},
				},
			})

			match, err := applyUserDataFilters(userdata, d.Get("filter").(*schema.Set))

			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if match != tt.wantMatch {
				t.Errorf("expected match=%t, got %t", tt.wantMatch, match)
			}
		})
	}
}

func TestUserDataDataSourceSchema(t *testing.T) {
	resource := dataSourceCloudstackUserData()

	name, ok := resource.Schema["name"]
	if !ok {
		t.Fatal("user data data source schema is missing the name attribute")
	}
	if !name.Computed {
		t.Error("name should be Computed")
	}

	project, ok := resource.Schema["project"]
	if !ok {
		t.Fatal("user data data source schema is missing the project attribute")
	}
	if !project.Optional || !project.Computed {
		t.Error("project should be both Optional and Computed")
	}
}

func TestDataSourceCloudstackUserDataRead(t *testing.T) {
	tests := []struct {
		name         string
		userdata     []*cloudstack.UserData
		wantError    bool
		wantID       string
		wantName     string
		wantUserdata string
	}{
		{
			name: "successfully reads matching user data",
			userdata: []*cloudstack.UserData{
				{
					Id:       "userdata-123",
					Name:     "web-server-init",
					Account:  "admin",
					Domainid: "domain-123",
					Userdata: base64.StdEncoding.EncodeToString([]byte("#!/bin/bash")),
				},
			},
			wantID:       "userdata-123",
			wantName:     "web-server-init",
			wantUserdata: "#!/bin/bash",
		},
		{
			name:      "returns error when no user data matches",
			userdata:  []*cloudstack.UserData{},
			wantError: true,
		},
		{
			name: "returns error when multiple records match",
			userdata: []*cloudstack.UserData{
				{Id: "userdata-123", Name: "web-server-init"},
				{Id: "userdata-456", Name: "web-server-init"},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			userMock := cloudstack.NewMockUserServiceIface(ctrl)
			params := &cloudstack.ListUserDataParams{}

			userMock.EXPECT().
				NewListUserDataParams().
				Return(params)

			userMock.EXPECT().
				ListUserData(gomock.Any()).
				Return(&cloudstack.ListUserDataResponse{
					Count:    len(tt.userdata),
					UserData: tt.userdata,
				}, nil)

			cs := &cloudstack.CloudStackClient{
				User: userMock,
			}

			d := schema.TestResourceDataRaw(
				t,
				dataSourceCloudstackUserData().Schema,
				map[string]interface{}{
					"filter": []interface{}{
						map[string]interface{}{
							"name":  "name",
							"value": "^web-server-init$",
						},
					},
				},
			)

			err := dataSourceCloudstackUserDataRead(d, cs)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if d.Id() != tt.wantID {
				t.Errorf("expected ID %q, got %q", tt.wantID, d.Id())
			}

			if got := d.Get("name"); got != tt.wantName {
				t.Errorf("expected name %q, got %v", tt.wantName, got)
			}

			if got := d.Get("userdata"); got != tt.wantUserdata {
				t.Errorf("expected userdata %q, got %v", tt.wantUserdata, got)
			}
		})
	}
}

func TestDataSourceCloudstackUserDataReadPagination(t *testing.T) {
	ctrl := gomock.NewController(t)

	userMock := cloudstack.NewMockUserServiceIface(ctrl)
	params := &cloudstack.ListUserDataParams{}

	userMock.EXPECT().
		NewListUserDataParams().
		Return(params)

	gomock.InOrder(
		userMock.EXPECT().
			ListUserData(gomock.Any()).
			DoAndReturn(func(p *cloudstack.ListUserDataParams) (*cloudstack.ListUserDataResponse, error) {
				page, _ := p.GetPage()
				if page != 1 {
					t.Errorf("expected page 1, got %d", page)
				}

				return &cloudstack.ListUserDataResponse{
					Count: 2,
					UserData: []*cloudstack.UserData{
						{
							Id:   "userdata-111",
							Name: "another-init",
						},
					},
				}, nil
			}),

		userMock.EXPECT().
			ListUserData(gomock.Any()).
			DoAndReturn(func(p *cloudstack.ListUserDataParams) (*cloudstack.ListUserDataResponse, error) {
				page, _ := p.GetPage()
				if page != 2 {
					t.Errorf("expected page 2, got %d", page)
				}

				return &cloudstack.ListUserDataResponse{
					Count: 2,
					UserData: []*cloudstack.UserData{
						{
							Id:   "userdata-222",
							Name: "web-server-init",
						},
					},
				}, nil
			}),
	)

	cs := &cloudstack.CloudStackClient{
		User: userMock,
	}

	d := schema.TestResourceDataRaw(
		t,
		dataSourceCloudstackUserData().Schema,
		map[string]interface{}{
			"filter": []interface{}{
				map[string]interface{}{
					"name":  "name",
					"value": "^web-server-init$",
				},
			},
		},
	)

	err := dataSourceCloudstackUserDataRead(d, cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if d.Id() != "userdata-222" {
		t.Errorf("expected userdata-222, got %s", d.Id())
	}
}

func TestDataSourceCloudstackUserDataReadWithProject(t *testing.T) {
	ctrl := gomock.NewController(t)

	userMock := cloudstack.NewMockUserServiceIface(ctrl)
	params := &cloudstack.ListUserDataParams{}

	projectID := "12345678-1234-1234-1234-123456789012"

	userMock.EXPECT().
		NewListUserDataParams().
		Return(params)

	userMock.EXPECT().
		ListUserData(gomock.Any()).
		DoAndReturn(func(p *cloudstack.ListUserDataParams) (*cloudstack.ListUserDataResponse, error) {
			gotProjectID, ok := p.GetProjectid()
			if !ok || gotProjectID != projectID {
				t.Errorf("expected project ID %q, got %q", projectID, gotProjectID)
			}

			return &cloudstack.ListUserDataResponse{
				Count: 1,
				UserData: []*cloudstack.UserData{
					{
						Id:        "userdata-123",
						Name:      "project-init",
						Projectid: projectID,
						Project:   "my-project",
					},
				},
			}, nil
		})

	cs := &cloudstack.CloudStackClient{
		User: userMock,
	}

	d := schema.TestResourceDataRaw(
		t,
		dataSourceCloudstackUserData().Schema,
		map[string]interface{}{
			"project": projectID,
			"filter": []interface{}{
				map[string]interface{}{
					"name":  "name",
					"value": "^project-init$",
				},
			},
		},
	)

	if err := dataSourceCloudstackUserDataRead(d, cs); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if d.Id() != "userdata-123" {
		t.Errorf("expected userdata-123, got %s", d.Id())
	}
}
