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

package forge

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
)

const (
	// JobWindowHorizon -> how far ahead the override windows are looked at, to find when the limits in force change
	// next. The windows repeat every week, so a day more than a week covers a window that ends at "24:00".
	JobWindowHorizon = 8 * 24 * time.Hour

	minutesPerDay = 24 * 60
)

// jobWeekDays maps the days of the week of Go to those of the override windows.
var jobWeekDays = map[time.Weekday]clv1alpha1.WeekDay{
	time.Monday: clv1alpha1.WeekDayMonday, time.Tuesday: clv1alpha1.WeekDayTuesday,
	time.Wednesday: clv1alpha1.WeekDayWednesday, time.Thursday: clv1alpha1.WeekDayThursday,
	time.Friday: clv1alpha1.WeekDayFriday, time.Saturday: clv1alpha1.WeekDaySaturday, time.Sunday: clv1alpha1.WeekDaySunday,
}

// JobWindowMinute returns the minute of the day of a time of an override window, written "HH:MM" ("24:00" is the end
// of the day).
func JobWindowMinute(value string) (int, error) {
	hours, minutes, found := strings.Cut(value, ":")
	h, errH := strconv.Atoi(hours)
	m, errM := strconv.Atoi(minutes)
	if !found || errH != nil || errM != nil || h < 0 || m < 0 || m > 59 || h*60+m > minutesPerDay {
		return 0, fmt.Errorf("invalid time of the day %q", value)
	}
	return h*60 + m, nil
}

// JobWindowCovers returns whether the given override window covers the instant t, in UTC: the day of the week of t is
// one of the days of the window, and its minute of the day is in [start, end). A window whose start or end cannot be
// read covers nothing.
func JobWindowCovers(window *clv1alpha1.JobWindow, t time.Time) bool {
	start, errStart := JobWindowMinute(window.Start)
	end, errEnd := JobWindowMinute(window.End)
	if errStart != nil || errEnd != nil {
		return false
	}
	utc := t.UTC()
	minute := utc.Hour()*60 + utc.Minute()
	return jobWindowHasDay(window, utc.Weekday()) && minute >= start && minute < end
}

// JobWindowLimits returns the limits in force during the given override window: the defaults, with each field set in
// the overrides of the window (limits, requests, jobLimits, perUser) replacing the default one as a whole, without
// merging the content.
func JobWindowLimits(defaults *clv1alpha1.QueueLimits, window *clv1alpha1.JobWindow) clv1alpha1.QueueLimits {
	limits := *defaults.DeepCopy()
	overrides := window.Overrides.DeepCopy()
	if overrides.Limits != nil {
		limits.Limits = overrides.Limits
	}
	if overrides.Requests != nil {
		limits.Requests = overrides.Requests
	}
	if overrides.JobLimits != nil {
		limits.JobLimits = overrides.JobLimits
	}
	if overrides.PerUser != nil {
		limits.PerUser = overrides.PerUser
	}
	return limits
}

// JobWindowAt returns the index of the override window in force at the instant t: the first one, in list order, that
// covers t (windows are never merged with each other), or -1 if none does.
func JobWindowAt(options *clv1alpha1.JobOptions, t time.Time) int {
	for i := range options.OverrideWindows {
		if JobWindowCovers(&options.OverrideWindows[i], t) {
			return i
		}
	}
	return -1
}

// JobLimitsAt returns the limits of the job queue of a Workspace in force at the instant t: the defaults
// (queueLimits), changed by the first override window, in list order, that covers t.
func JobLimitsAt(options *clv1alpha1.JobOptions, t time.Time) clv1alpha1.QueueLimits {
	if i := JobWindowAt(options, t); i >= 0 {
		return JobWindowLimits(&options.QueueLimits, &options.OverrideWindows[i])
	}
	return *options.QueueLimits.DeepCopy()
}

// JobLimitsAll returns every set of limits a Workspace can have in force: the defaults, then those of each window.
func JobLimitsAll(options *clv1alpha1.JobOptions) []clv1alpha1.QueueLimits {
	all := []clv1alpha1.QueueLimits{*options.QueueLimits.DeepCopy()}
	for i := range options.OverrideWindows {
		all = append(all, JobWindowLimits(&options.QueueLimits, &options.OverrideWindows[i]))
	}
	return all
}

// JobLimitBoundaries returns, in order, the instants strictly after now and within JobWindowHorizon at which an
// override window starts or ends, in UTC.
func JobLimitBoundaries(windows []clv1alpha1.JobWindow, now time.Time) []time.Time {
	if len(windows) == 0 {
		return nil
	}
	now = now.UTC()
	horizon := now.Add(JobWindowHorizon)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	found := map[int64]time.Time{}
	for day := 0; day <= int(JobWindowHorizon/(24*time.Hour)); day++ {
		date := midnight.AddDate(0, 0, day)
		for i := range windows {
			if !jobWindowHasDay(&windows[i], date.Weekday()) {
				continue
			}
			for _, value := range []string{windows[i].Start, windows[i].End} {
				minute, err := JobWindowMinute(value)
				if err != nil {
					continue
				}
				instant := date.Add(time.Duration(minute) * time.Minute)
				if instant.After(now) && !instant.After(horizon) {
					found[instant.UnixNano()] = instant
				}
			}
		}
	}

	boundaries := make([]time.Time, 0, len(found))
	for _, instant := range found {
		boundaries = append(boundaries, instant)
	}
	sort.Slice(boundaries, func(i, j int) bool { return boundaries[i].Before(boundaries[j]) })
	return boundaries
}

// JobNextBoundary returns the first instant strictly after now at which an override window of the Workspace starts or
// ends, and false if there is none within JobWindowHorizon (no windows).
func JobNextBoundary(options *clv1alpha1.JobOptions, now time.Time) (time.Time, bool) {
	boundaries := JobLimitBoundaries(options.OverrideWindows, now)
	if len(boundaries) == 0 {
		return time.Time{}, false
	}
	return boundaries[0], true
}

// JobNextTimeAllowing returns the first instant strictly after now at which the limits in force satisfy allows, and
// false if there is none within JobWindowHorizon. The limits change only at the boundaries of the windows.
func JobNextTimeAllowing(options *clv1alpha1.JobOptions, now time.Time, allows func(*clv1alpha1.QueueLimits) bool) (time.Time, bool) {
	for _, boundary := range JobLimitBoundaries(options.OverrideWindows, now) {
		limits := JobLimitsAt(options, boundary)
		if allows(&limits) {
			return boundary, true
		}
	}
	return time.Time{}, false
}

// FormatJobWindowTime returns an instant as shown to the user: the day of the week and the time, in UTC
// (e.g., "Mon 20:00 UTC").
func FormatJobWindowTime(t time.Time) string {
	return t.UTC().Format("Mon 15:04 MST")
}

// FormatJobWindow returns an override window as shown to the managers of a Workspace, with its index in the list
// (e.g., "overrideWindows[0] (Sat Sun 08:00-20:00 UTC)").
func FormatJobWindow(index int, window *clv1alpha1.JobWindow) string {
	days := make([]string, 0, len(window.Days))
	for _, day := range window.Days {
		days = append(days, string(day))
	}
	return fmt.Sprintf("overrideWindows[%d] (%s %s-%s UTC)", index, strings.Join(days, " "), window.Start, window.End)
}

// jobWindowHasDay returns whether the given day of the week is one of the days of the window.
func jobWindowHasDay(window *clv1alpha1.JobWindow, day time.Weekday) bool {
	for _, d := range window.Days {
		if d == jobWeekDays[day] {
			return true
		}
	}
	return false
}
