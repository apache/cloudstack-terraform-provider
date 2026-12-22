//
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
//

package cloudstack

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// regression test for https://github.com/apache/cloudstack-terraform-provider/issues/373 :
// the data source panicked on the missing name attribute, and the filter lookup was
// never exercised end to end.
func TestAccCloudStackUserDataDataSource_filter(t *testing.T) {
	resourceName := "cloudstack_user_data.user-data-resource"
	datasourceName := "data.cloudstack_user_data.user-data-source"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudStackUserDataDataSourceConfig_filter,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(datasourceName, "id", resourceName, "id"),
					resource.TestCheckResourceAttrPair(datasourceName, "userdata_id", resourceName, "id"),
					resource.TestCheckResourceAttr(datasourceName, "name", "ud-data-source-filter"),
					resource.TestCheckResourceAttr(datasourceName, "userdata", "filter-lookup-content"),
					resource.TestCheckResourceAttrSet(datasourceName, "account"),
					resource.TestCheckResourceAttrSet(datasourceName, "domain"),
				),
			},
		},
	})
}

// regression test for https://github.com/apache/cloudstack-terraform-provider/issues/373 :
// a user data entry registered inside a project must be returned when the data source
// is scoped to that project.
func TestAccCloudStackUserDataDataSource_project(t *testing.T) {
	resourceName := "cloudstack_user_data.user-data-project-resource"
	datasourceName := "data.cloudstack_user_data.user-data-project-source"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudStackUserDataDataSourceConfig_project,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(datasourceName, "id", resourceName, "id"),
					resource.TestCheckResourceAttrPair(datasourceName, "userdata_id", resourceName, "id"),
					resource.TestCheckResourceAttrPair(datasourceName, "project_id", resourceName, "project_id"),
					resource.TestCheckResourceAttr(datasourceName, "name", "ud-data-source-project"),
					resource.TestCheckResourceAttr(datasourceName, "userdata", "project-lookup-content"),
					resource.TestCheckResourceAttr(datasourceName, "project", "terraform"),
				),
			},
		},
	})
}

const testAccCloudStackUserDataDataSourceConfig_filter = `
resource "cloudstack_user_data" "user-data-resource" {
  name     = "ud-data-source-filter"
  userdata = base64encode("filter-lookup-content")
}

data "cloudstack_user_data" "user-data-source" {
  filter {
    name  = "name"
    value = "ud-data-source-filter"
  }

  depends_on = [cloudstack_user_data.user-data-resource]
}
`

const testAccCloudStackUserDataDataSourceConfig_project = `
data "cloudstack_project" "project" {
  filter {
    name  = "name"
    value = "terraform"
  }
}

resource "cloudstack_user_data" "user-data-project-resource" {
  name       = "ud-data-source-project"
  userdata   = base64encode("project-lookup-content")
  project_id = data.cloudstack_project.project.id
}

data "cloudstack_user_data" "user-data-project-source" {
  project = "terraform"

  filter {
    name  = "name"
    value = "ud-data-source-project"
  }

  depends_on = [cloudstack_user_data.user-data-project-resource]
}
`
