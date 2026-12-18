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
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Regression test for
// https://github.com/apache/cloudstack-terraform-provider/issues/374 :
// the template data source declares size as a string but set it from
// Template.Size, which is an int64. The SDK refused the value, so size was
// always empty in state. Until now no test ever read this data source, which
// is why the defect went unnoticed.
//
// Stub-only: the template acceptance path needs CLOUDSTACK_TEMPLATE_URL to
// register a template, which the simulator CI does not set.
func TestTemplateDataSourceSizeIsPopulated(t *testing.T) {
	const templateSize int64 = 1234

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("command") {
		case "listTemplates":
			fmt.Fprintf(w, `{"listtemplatesresponse":{"count":1,"template":[{"id":"tpl-id","name":"tpl1","size":%d,"created":"2026-12-17T10:00:00+0000"}]}}`, templateSize)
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
		"filter": []interface{}{
			map[string]interface{}{"name": "name", "value": "tpl1"},
		},
	})

	if err := dataSourceCloudstackTemplateRead(d, cs); err != nil {
		t.Fatalf("data source read failed: %s", err)
	}

	if got, want := d.Get("size").(string), "1234"; got != want {
		t.Errorf("size = %q, want %q", got, want)
	}
}
