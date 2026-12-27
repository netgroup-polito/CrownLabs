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

package utils

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	ctrl "sigs.k8s.io/controller-runtime"
)

var durationWithDaysRegex = regexp.MustCompile(`^(\d+)([mhd])$`)

// ParseDurationWithDays parses a duration string that respects the format
// specified in 'durationWithDaysRegex'.
func ParseDurationWithDays(ctx context.Context, input string) (time.Duration, error) {
	log := ctrl.LoggerFrom(ctx).WithName("parse-duration-with-days")

	var parsedDuration time.Duration
	var err error
	matches := durationWithDaysRegex.FindStringSubmatch(input)
	if len(matches) != 3 {
		log.Error(nil, "invalid input format", "value", input)
		return 0, fmt.Errorf("invalid input format: %s", input)
	}
	value := matches[1]
	unit := matches[2]

	// Handle day units separately since time.ParseDuration doesn't support days
	if unit == "d" {
		numDays, err := strconv.Atoi(value)
		if err != nil {
			log.Error(err, "failed parsing days value")
			return 0, err
		}
		parsedDuration = time.Duration(numDays) * 24 * time.Hour
	} else {
		// For hours and minutes, use standard ParseDuration
		parsedDuration, err = time.ParseDuration(input)
		if err != nil {
			log.Error(err, "failed parsing expiration duration")
			return 0, err
		}
	}
	return parsedDuration, nil
}

// FormatDurationWithDays formats a duration in the format read by ParseDurationWithDays,
// with the largest unit that divides it exactly (e.g., 2d, 6h, 90m).
// A duration that is not a whole number of minutes is rounded up to the minute.
func FormatDurationWithDays(d time.Duration) string {
	minutes := int64((d + time.Minute - 1) / time.Minute)
	switch {
	case minutes > 0 && minutes%(24*60) == 0:
		return strconv.FormatInt(minutes/(24*60), 10) + "d"
	case minutes > 0 && minutes%60 == 0:
		return strconv.FormatInt(minutes/60, 10) + "h"
	default:
		return strconv.FormatInt(minutes, 10) + "m"
	}
}
