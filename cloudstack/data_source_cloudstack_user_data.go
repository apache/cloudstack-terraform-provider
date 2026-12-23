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
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/apache/cloudstack-go/v2/cloudstack"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceCloudstackUserData() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceCloudstackUserDataRead,
		Schema: map[string]*schema.Schema{
			"filter": dataSourceFiltersSchema(),
			"name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"account": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"account_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"project": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"project_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"userdata_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"userdata": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"params": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func dataSourceCloudstackUserDataRead(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)
	p := cs.User.NewListUserDataParams()

	if err := setProjectid(p, cs, d); err != nil {
		return fmt.Errorf("failed to set project for user data lookup: %s", err)
	}

	log.Printf("[DEBUG] Listing user data")

	const pageSize = 500

	var allUserData []*cloudstack.UserData

	for page := 1; ; page++ {
		p.SetPage(page)
		p.SetPagesize(pageSize)

		userdataList, err := cs.User.ListUserData(p)
		if err != nil {
			return fmt.Errorf("failed to list user data on page %d: %s", page, err)
		}

		allUserData = append(allUserData, userdataList.UserData...)

		if len(allUserData) >= userdataList.Count || len(userdataList.UserData) == 0 {
			break
		}
	}

	filters := d.Get("filter").(*schema.Set)
	var matches []*cloudstack.UserData

	for _, userdata := range allUserData {
		match, err := applyUserDataFilters(userdata, filters)
		if err != nil {
			return err
		}
		if match {
			matches = append(matches, userdata)
		}
	}

	if len(matches) == 0 {
		return fmt.Errorf("no user data matches the specified filters")
	}
	if len(matches) > 1 {
		return fmt.Errorf("multiple user data entries match the specified filters")
	}

	userdata := matches[0]
	d.SetId(userdata.Id)

	if err := d.Set("name", userdata.Name); err != nil {
		return fmt.Errorf("failed to set user data name: %s", err)
	}
	if err := d.Set("account", userdata.Account); err != nil {
		return fmt.Errorf("failed to set user data account: %s", err)
	}
	if err := d.Set("account_id", userdata.Accountid); err != nil {
		return fmt.Errorf("failed to set user data account ID: %s", err)
	}
	if err := d.Set("domain", userdata.Domain); err != nil {
		return fmt.Errorf("failed to set user data domain: %s", err)
	}
	if err := d.Set("domain_id", userdata.Domainid); err != nil {
		return fmt.Errorf("failed to set user data domain ID: %s", err)
	}
	if err := d.Set("userdata_id", userdata.Id); err != nil {
		return fmt.Errorf("failed to set user data ID: %s", err)
	}
	if err := d.Set("params", userdata.Params); err != nil {
		return fmt.Errorf("failed to set user data params: %s", err)
	}
	if err := d.Set("project", userdata.Project); err != nil {
		return fmt.Errorf("failed to set user data project: %s", err)
	}
	if err := d.Set("project_id", userdata.Projectid); err != nil {
		return fmt.Errorf("failed to set user data project ID: %s", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(userdata.Userdata)
	if err != nil {
		// Preserve raw content if it is not valid base64.
		decoded = []byte(userdata.Userdata)
	}

	if err := d.Set("userdata", string(decoded)); err != nil {
		return fmt.Errorf("failed to set user data content: %s", err)
	}

	log.Printf("[DEBUG] Selected user data: %s", userdata.Name)
	return nil
}

func applyUserDataFilters(userdata *cloudstack.UserData, filters *schema.Set) (bool, error) {
	userdataJSON, err := json.Marshal(userdata)
	if err != nil {
		return false, fmt.Errorf("failed to encode user data: %s", err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(userdataJSON, &fields); err != nil {
		return false, fmt.Errorf("failed to decode user data: %s", err)
	}

	for _, filter := range filters.List() {
		values := filter.(map[string]interface{})
		filterName := values["name"].(string)
		filterValue := values["value"].(string)

		pattern, err := regexp.Compile(filterValue)
		if err != nil {
			return false, fmt.Errorf("invalid regex for filter %q: %s", filterName, err)
		}

		fieldName := strings.ReplaceAll(filterName, "_", "")
		value, ok := fields[fieldName]
		if !ok {
			return false, fmt.Errorf("field %q does not exist in user data", filterName)
		}

		if !pattern.MatchString(fmt.Sprint(value)) {
			return false, nil
		}
	}

	return true, nil
}
