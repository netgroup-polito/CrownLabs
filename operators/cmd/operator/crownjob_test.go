// Copyright 2020-2026 Politecnico di Torino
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
	"flag"
	"strings"
	"testing"
	"time"

	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
)

// TestSetupCrownJobRefusesNonPositiveDurations checks that the operator refuses, at start, a value of
// --crownjob-default-max-run-time or --crownjob-finished-job-ttl that is not positive, before it uses the manager.
func TestSetupCrownJobRefusesNonPositiveDurations(t *testing.T) {
	defer func(maxRunTime, ttl time.Duration) {
		crownJobDefaultMaxRunTime, crownJobFinishedJobTTL = maxRunTime, ttl
	}(crownJobDefaultMaxRunTime, crownJobFinishedJobTTL)

	for _, c := range []struct {
		maxRunTime, ttl time.Duration
		flag            string
	}{
		{0, 10 * time.Minute, "--crownjob-default-max-run-time"},
		{-time.Hour, 10 * time.Minute, "--crownjob-default-max-run-time"},
		{2 * time.Hour, 0, "--crownjob-finished-job-ttl"},
		{2 * time.Hour, -time.Minute, "--crownjob-finished-job-ttl"},
	} {
		crownJobDefaultMaxRunTime, crownJobFinishedJobTTL = c.maxRunTime, c.ttl
		err := setupCrownJob(nil, ctrlcommon.KVLabel{})
		if err == nil || !strings.Contains(err.Error(), "invalid value of "+c.flag) || !strings.Contains(err.Error(), "positive duration") {
			t.Errorf("max run time %s, TTL %s: expected the refusal of %s, got %v", c.maxRunTime, c.ttl, c.flag, err)
		}
	}
}

// TestSetupCrownJobRefusesBadResources checks that the operator refuses, at start, a value of --crownjob-capacity or of
// --crownjob-default-max-resources that cannot be parsed, before it uses the manager.
func TestSetupCrownJobRefusesBadResources(t *testing.T) {
	for name, value := range map[string]*string{
		"--crownjob-capacity":              &crownJobCapacity,
		"--crownjob-default-max-resources": &crownJobDefaultMaxResources,
	} {
		for raw, reason := range map[string]string{
			"cpu=four":     `invalid quantity "four" of cpu`,
			"cpu=-1":       "negative quantity -1 of cpu",
			"cpu=4,memory": "invalid annotation format",
		} {
			*value = raw
			err := setupCrownJob(nil, ctrlcommon.KVLabel{})
			if err == nil || !strings.Contains(err.Error(), "invalid value of "+name) || !strings.Contains(err.Error(), reason) {
				t.Errorf("%s=%q: expected its refusal (%s), got %v", name, raw, reason, err)
			}
		}
		*value = ""
	}
}

// TestCrownJobFlags checks the names and defaults of the flags of the CrownJob controllers that follow the other
// operators: the content-tools image and its tag, as in the instance operator, and the concurrency, as
// --max-concurrent-reconciles-<controller>.
func TestCrownJobFlags(t *testing.T) {
	for name, def := range map[string]string{
		"container-env-sidecars-tag":         "latest",
		"container-env-content-tools-img":    "crownlabs/content-tools",
		"max-concurrent-reconciles-crownjob": "1",
		"crownjob-default-max-run-time":      "2h0m0s",
		"crownjob-finished-job-ttl":          "10m0s",
		"crownjob-capacity":                  "",
		"crownjob-default-max-resources":     "",
	} {
		f := flag.Lookup(name)
		if f == nil {
			t.Errorf("flag --%s is not defined", name)
			continue
		}
		if f.DefValue != def {
			t.Errorf("flag --%s: default %q, expected %q", name, f.DefValue, def)
		}
	}
}
