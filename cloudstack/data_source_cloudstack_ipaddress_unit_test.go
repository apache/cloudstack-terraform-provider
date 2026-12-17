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
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Regression test for
// https://github.com/apache/cloudstack-terraform-provider/issues/368 :
// data.cloudstack_ipaddress never asked listPublicIpAddresses for a project
// scope, so a project-owned address was never in the returned list and the
// data source failed with "No ip address is matching with the specified
// regex".
func TestIPAddressDataSourceSendsProjectid(t *testing.T) {
	const projectID = "1f2e3d4c-0000-4000-8000-00000000abcd"

	var seen url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse request: %s", err)
		}
		seen = r.Form
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("command") {
		case "listProjects":
			fmt.Fprintf(w, `{"listprojectsresponse":{"count":1,"project":[{"id":%q,"name":"proj1","displaytext":"proj1"}]}}`, projectID)
		case "listPublicIpAddresses":
			fmt.Fprintf(w, `{"listpublicipaddressesresponse":{"count":1,"publicipaddress":[{"id":"aaaa-bbbb","ipaddress":"10.0.0.1","issourcenat":true,"allocated":"2026-12-17T10:00:00+0000","project":"proj1","projectid":%q}]}}`, projectID)
		default:
			t.Fatalf("unexpected command %q", r.Form.Get("command"))
		}
	}))
	defer server.Close()

	cfg := Config{APIURL: server.URL, APIKey: "key", SecretKey: "secret", HTTPGETOnly: true}
	cs, err := cfg.NewClient()
	if err != nil {
		t.Fatalf("failed to build client: %s", err)
	}

	d := schema.TestResourceDataRaw(t, dataSourceCloudstackIPAddress().Schema, map[string]interface{}{
		"project": "proj1",
		"filter": []interface{}{
			map[string]interface{}{"name": "issourcenat", "value": "true"},
		},
	})

	if err := datasourceCloudStackIPAddressRead(d, cs); err != nil {
		t.Fatalf("data source read failed: %s", err)
	}

	if got := seen.Get("projectid"); got != projectID {
		t.Errorf("listPublicIpAddresses sent projectid=%q, want %q", got, projectID)
	}
}
