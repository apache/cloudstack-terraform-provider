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
// https://github.com/apache/cloudstack-terraform-provider/issues/370 :
// the template data source built ListTemplatesParams without a project scope,
// so a template registered inside a project was never in the returned list.
//
// Stub-only by design: the acceptance path needs CLOUDSTACK_TEMPLATE_URL to
// register a template, which the simulator CI does not set.
func TestTemplateDataSourceSendsProjectid(t *testing.T) {
	const projectID = "1f2e3d4c-0000-4000-8000-00000000abcd"
	const projectName = "proj1"

	var seen url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("command") {
		case "listProjects":
			fmt.Fprintf(w, `{"listprojectsresponse":{"count":1,"project":[{"id":"%s","name":"%s","displaytext":"%s"}]}}`, projectID, projectName, projectName)
		case "listTemplates":
			seen = r.Form
			fmt.Fprintf(w, `{"listtemplatesresponse":{"count":1,"template":[{"id":"tpl-id","name":"tpl1","created":"2026-12-17T10:00:00+0000","project":"%s","projectid":"%s"}]}}`, projectName, projectID)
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

	d := schema.TestResourceDataRaw(t, dataSourceCloudstackTemplate().Schema, map[string]interface{}{
		"template_filter": "self",
		"project":         projectName,
		"filter": []interface{}{
			map[string]interface{}{"name": "name", "value": "tpl1"},
		},
	})

	if err := dataSourceCloudstackTemplateRead(d, cs); err != nil {
		t.Fatalf("data source read failed: %s", err)
	}

	if seen == nil {
		t.Fatal("data source never issued listTemplates")
	}
	if got := seen.Get("projectid"); got != projectID {
		t.Errorf("listTemplates sent projectid=%q, want %q", got, projectID)
	}
	if got := d.Id(); got != "tpl-id" {
		t.Errorf("data source id = %q, want %q", got, "tpl-id")
	}
}
