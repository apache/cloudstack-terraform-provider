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
)

func TestIsAllPortsTCPUDP(t *testing.T) {
	tests := []struct {
		protocol string
		start    int
		end      int
		expected bool
		name     string
	}{
		{"tcp", 0, 0, true, "TCP with 0/0"},
		{"TCP", 0, 0, true, "TCP uppercase with 0/0"},
		{"udp", -1, -1, true, "UDP with -1/-1"},
		{"UDP", -1, -1, true, "UDP uppercase with -1/-1"},
		{"tcp", 1, 65535, true, "TCP with 1/65535"},
		{"udp", 1, 65535, true, "UDP with 1/65535"},
		{"tcp", 80, 80, false, "TCP with specific port"},
		{"udp", 53, 53, false, "UDP with specific port"},
		{"icmp", 0, 0, false, "ICMP protocol"},
		{"all", 0, 0, false, "ALL protocol"},
		{"tcp", 1, 1000, false, "TCP with port range"},
		{"tcp", 0, 1, false, "TCP with 0/1"},
		{"tcp", -1, 0, false, "TCP with -1/0"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := isAllPortsTCPUDP(test.protocol, test.start, test.end)
			if result != test.expected {
				t.Errorf("isAllPortsTCPUDP(%q, %d, %d) = %v, expected %v",
					test.protocol, test.start, test.end, result, test.expected)
			}
		})
	}
}

func TestCidrSetFromList(t *testing.T) {
	tests := []struct {
		list     string
		expected []string
	}{
		{"", nil},
		{"10.0.0.0/8", []string{"10.0.0.0/8"}},
		{"10.0.0.0/8, 192.168.0.0/16", []string{"10.0.0.0/8", "192.168.0.0/16"}},
		{"10.0.0.0/8,,", []string{"10.0.0.0/8"}},
	}

	for _, test := range tests {
		set := cidrSetFromList(test.list)
		if set.Len() != len(test.expected) {
			t.Errorf("cidrSetFromList(%q) has %d entries, expected %d", test.list, set.Len(), len(test.expected))
			continue
		}
		for _, cidr := range test.expected {
			if !set.Contains(cidr) {
				t.Errorf("cidrSetFromList(%q) is missing %q", test.list, cidr)
			}
		}
	}
}
