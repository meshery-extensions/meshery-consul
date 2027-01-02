// Copyright Meshery Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"testing"

	"github.com/layer5io/meshery-adapter-library/meshes"
)

// The install operation name must be the SMP service mesh name for
// Consul (lower-cased), and it must be the only install operation:
// the legacy per-version demo operations are not SMP compliant.
func TestInstallOperationIsSMPCompliant(t *testing.T) {
	if ConsulOperation != "consul" {
		t.Fatalf("ConsulOperation = %q, want %q (SMP ServiceMesh_CONSUL)", ConsulOperation, "consul")
	}

	op, ok := Operations[ConsulOperation]
	if !ok {
		t.Fatalf("Operations has no %q install operation", ConsulOperation)
	}
	if op.Type != int32(meshes.OpCategory_INSTALL) {
		t.Errorf("Operations[%q].Type = %d, want INSTALL (%d)", ConsulOperation, op.Type, meshes.OpCategory_INSTALL)
	}

	for _, legacy := range []string{"consul_182_demo", "consul_191_demo"} {
		if _, ok := Operations[legacy]; ok {
			t.Errorf("Operations still exposes legacy non-SMP operation %q", legacy)
		}
	}
}
