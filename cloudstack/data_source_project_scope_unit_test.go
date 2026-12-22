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

// Regression tests for
// https://github.com/apache/cloudstack-terraform-provider/issues/370 :
// four data sources built their list request without a project scope, so a
// project-owned resource was never in the returned list. The table drives the
// real Read function of each data source against a stub API server and asserts
// that `projectid` reaches the wire. No cloud, credentials or quota needed.
func TestProjectScopedDataSourcesSendProjectid(t *testing.T) {
	const projectID = "1f2e3d4c-0000-4000-8000-00000000abcd"
	const projectName = "proj1"

	cases := []struct {
		name      string
		ds        func() *schema.Resource
		read      func(*schema.ResourceData, interface{}) error
		config    map[string]interface{}
		response  string
		expectCmd string
		expectID  string
	}{
		{
			name:      "cloudstack_ssh_keypair",
			ds:        dataSourceCloudstackSSHKeyPair,
			read:      dataSourceCloudstackSSHKeyPairRead,
			config:    map[string]interface{}{"filter": []interface{}{map[string]interface{}{"name": "name", "value": "key1"}}},
			response:  `{"listsshkeypairsresponse":{"count":1,"sshkeypair":[{"name":"key1","fingerprint":"aa:bb","project":"proj1","projectid":"1f2e3d4c-0000-4000-8000-00000000abcd"}]}}`,
			expectCmd: "listSSHKeyPairs",
			expectID:  "key1",
		},
		{
			name:      "cloudstack_volume",
			ds:        dataSourceCloudstackVolume,
			read:      datasourceCloudStackVolumeRead,
			config:    map[string]interface{}{"filter": []interface{}{map[string]interface{}{"name": "name", "value": "vol1"}}},
			response:  `{"listvolumesresponse":{"count":1,"volume":[{"id":"vol-id","name":"vol1","created":"2026-12-17T10:00:00+0000","project":"proj1","projectid":"1f2e3d4c-0000-4000-8000-00000000abcd"}]}}`,
			expectCmd: "listVolumes",
			expectID:  "vol-id",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seen url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Fatalf("failed to parse request: %s", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("command") {
				case "listProjects":
					fmt.Fprintf(w, `{"listprojectsresponse":{"count":1,"project":[{"id":"%s","name":"%s","displaytext":"%s"}]}}`, projectID, projectName, projectName)
				case tc.expectCmd:
					seen = r.Form
					fmt.Fprint(w, tc.response)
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

			config := tc.config
			config["project"] = projectName
			d := schema.TestResourceDataRaw(t, tc.ds().Schema, config)

			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("%s panicked during read instead of requesting the list: %v", tc.name, r)
					}
				}()
				if err := tc.read(d, cs); err != nil {
					t.Fatalf("data source read failed: %s", err)
				}
			}()

			if seen == nil {
				t.Fatalf("%s never issued %s", tc.name, tc.expectCmd)
			}
			if got := seen.Get("projectid"); got != projectID {
				t.Errorf("%s sent projectid=%q, want %q", tc.expectCmd, got, projectID)
			}
			if got := d.Id(); got != tc.expectID {
				t.Errorf("data source id = %q, want %q", got, tc.expectID)
			}
			gotProject, ok := d.Get("project").(string)
			if !ok {
				t.Errorf("data source has no readable `project` attribute (schema does not declare it)")
			} else if gotProject != projectName {
				t.Errorf("data source project = %q, want %q", gotProject, projectName)
			}
		})
	}
}
