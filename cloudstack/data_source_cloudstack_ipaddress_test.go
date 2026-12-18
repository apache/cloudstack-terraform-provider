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

func TestAccIPAddressDataSource_basic(t *testing.T) {
	resourceName := "cloudstack_ipaddress.ipaddress-resource"
	datasourceName := "data.cloudstack_ipaddress.ipaddress-data-source"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testIPAddressDataSourceConfig_basic,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(datasourceName, "zone_name", resourceName, "zone"),
				),
			},
		},
	})
}

const testIPAddressDataSourceConfig_basic = `
resource "cloudstack_ipaddress" "ipaddress-resource" {
	zone         = "Sandbox-simulator"
  }
  
  data "cloudstack_ipaddress" "ipaddress-data-source"{
	  filter{
	  name = "zone_name"
	  value= "Sandbox-simulator"
	  }
	  depends_on = [
		cloudstack_ipaddress.ipaddress-resource
	  ]
	}
  
  output "ipaddress-output" {
	value = data.cloudstack_ipaddress.ipaddress-data-source
  }
  `

// regression test for https://github.com/apache/cloudstack-terraform-provider/issues/368 :
// an address owned by a project was never returned by the data source because
// listPublicIpAddresses was called without a projectid, so the filter had
// nothing to match and the read failed with "No ip address is matching".
func TestAccIPAddressDataSource_project(t *testing.T) {
	resourceName := "cloudstack_ipaddress.ipaddress-project"
	datasourceName := "data.cloudstack_ipaddress.ipaddress-project-data-source"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testIPAddressDataSourceConfig_project,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(datasourceName, "ip_address", resourceName, "ip_address"),
					resource.TestCheckResourceAttr(datasourceName, "project", "terraform"),
				),
			},
		},
	})
}

const testIPAddressDataSourceConfig_project = `
resource "cloudstack_network" "ipaddress-project-network" {
  name             = "terraform-ipaddress-project-network"
  display_text     = "terraform-ipaddress-project-network"
  cidr             = "10.1.3.0/24"
  network_offering = "DefaultIsolatedNetworkOfferingWithSourceNatService"
  project          = "terraform"
  zone             = "Sandbox-simulator"
}

resource "cloudstack_ipaddress" "ipaddress-project" {
  network_id = cloudstack_network.ipaddress-project-network.id
  project    = "terraform"
}

data "cloudstack_ipaddress" "ipaddress-project-data-source" {
  project = "terraform"
  filter {
    name  = "ip_address"
    value = cloudstack_ipaddress.ipaddress-project.ip_address
  }
}
`
