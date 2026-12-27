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

package main

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLogLevelForDebug(t *testing.T) {
	tests := []struct {
		name  string
		debug bool
		want  logrus.Level
	}{
		{name: "info by default", debug: false, want: logrus.InfoLevel},
		{name: "debug when DEBUG is true", debug: true, want: logrus.DebugLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := logLevelForDebug(tt.debug)
			if got == logrus.PanicLevel {
				t.Fatal("the level is PanicLevel, so the adapter does not log errors")
			}
			if got != tt.want {
				t.Errorf("logLevelForDebug(%t) = %s, want %s", tt.debug, got, tt.want)
			}
		})
	}
}
