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

package forge_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The override windows of the job queues", func() {
	q := resource.MustParse
	// Monday 14 December 2026, 10:00 UTC.
	monday := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	at := func(day int, hhmm string) time.Time {
		t, err := time.Parse("15:04", hhmm)
		Expect(err).ToNot(HaveOccurred())
		return time.Date(2026, 12, 14+day, t.Hour(), t.Minute(), 0, 0, time.UTC)
	}
	window := func(start, end string, overrides clv1alpha1.QueueLimits, days ...clv1alpha1.WeekDay) clv1alpha1.JobWindow {
		return clv1alpha1.JobWindow{Days: days, Start: start, End: end, Overrides: overrides}
	}
	cpu := func(value string) map[string]resource.Quantity { return map[string]resource.Quantity{"cpu": q(value)} }

	DescribeTable("forge.JobWindowMinute", func(value string, minute int, valid bool) {
		got, err := forge.JobWindowMinute(value)
		if !valid {
			Expect(err).To(HaveOccurred())
			return
		}
		Expect(err).ToNot(HaveOccurred())
		Expect(got).To(Equal(minute))
	},
		Entry("midnight", "00:00", 0, true),
		Entry("20:30", "20:30", 1230, true),
		Entry("the end of the day", "24:00", 1440, true),
		Entry("past the end of the day", "24:01", 0, false),
		Entry("minutes above 59", "10:60", 0, false),
		Entry("no colon", "1000", 0, false),
	)

	Describe("forge.JobWindowCovers", func() {
		w := window("20:00", "24:00", clv1alpha1.QueueLimits{}, clv1alpha1.WeekDaySaturday)
		DescribeTable("covers [start, end) on its days, in UTC", func(t time.Time, covers bool) {
			Expect(forge.JobWindowCovers(&w, t)).To(Equal(covers))
		},
			Entry("the start, included", at(5, "20:00"), true),
			Entry("the last minute", at(5, "23:59"), true),
			Entry("a minute before the start", at(5, "19:59"), false),
			Entry("midnight, the end, excluded", at(6, "00:00"), false),
			Entry("the same time on another day", at(4, "21:00"), false),
			Entry("an instant given in another time zone, read in UTC (21:00 UTC)",
				time.Date(2026, 12, 19, 22, 0, 0, 0, time.FixedZone("CET", 3600)), true),
		)
	})

	It("Should exclude the end of a window that ends within the day (forge.JobWindowCovers)", func() {
		morning := window("08:00", "12:00", clv1alpha1.QueueLimits{}, clv1alpha1.WeekDaySaturday)
		Expect(forge.JobWindowCovers(&morning, at(5, "11:59"))).To(BeTrue())
		Expect(forge.JobWindowCovers(&morning, at(5, "12:00"))).To(BeFalse())
	})

	Describe("forge.JobWindowLimits", func() {
		defaults := clv1alpha1.QueueLimits{
			Limits:    map[string]resource.Quantity{"cpu": q("1"), "memory": q("4Gi")},
			Requests:  cpu("1"),
			JobLimits: &apicommon.JobLimits{MaxRunTime: "1h", Resources: cpu("1")},
			PerUser:   &clv1alpha1.PerUserLimits{Resources: cpu("1")},
		}
		It("Should replace each field set in the overrides as a whole, without merging its content", func() {
			w := window("20:00", "24:00", clv1alpha1.QueueLimits{Limits: cpu("2"), JobLimits: &apicommon.JobLimits{MaxRunTime: "6h"}},
				clv1alpha1.WeekDaySaturday)
			limits := forge.JobWindowLimits(&defaults, &w)
			// memory is not kept from the defaults: limits is replaced as a whole.
			Expect(limits.Limits).To(Equal(cpu("2")))
			// jobLimits too: its resources are not kept.
			Expect(limits.JobLimits).To(Equal(&apicommon.JobLimits{MaxRunTime: "6h"}))
			// The fields not set keep the defaults.
			Expect(limits.Requests).To(Equal(defaults.Requests))
			Expect(limits.PerUser).To(Equal(defaults.PerUser))
		})
		It("Should count an empty map as set: requests {} reserve nothing during the window", func() {
			w := window("20:00", "24:00", clv1alpha1.QueueLimits{Requests: map[string]resource.Quantity{}}, clv1alpha1.WeekDaySaturday)
			Expect(forge.JobWindowLimits(&defaults, &w).Requests).To(BeEmpty())
		})
		It("Should never change the defaults", func() {
			w := window("20:00", "24:00", clv1alpha1.QueueLimits{Limits: cpu("2")}, clv1alpha1.WeekDaySaturday)
			forge.JobWindowLimits(&defaults, &w)
			Expect(defaults.Limits).To(HaveLen(2))
		})
	})

	Describe("forge.JobLimitsAt and forge.JobWindowAt", func() {
		options := &clv1alpha1.JobOptions{
			QueueLimits: clv1alpha1.QueueLimits{Limits: cpu("1")},
			OverrideWindows: []clv1alpha1.JobWindow{
				window("20:00", "24:00", clv1alpha1.QueueLimits{Limits: cpu("2")}, clv1alpha1.WeekDaySaturday),
				window("18:00", "24:00", clv1alpha1.QueueLimits{Limits: cpu("3")}, clv1alpha1.WeekDaySaturday, clv1alpha1.WeekDaySunday),
			},
		}
		It("Should give the defaults outside every window", func() {
			Expect(forge.JobWindowAt(options, monday)).To(Equal(-1))
			Expect(forge.JobLimitsAt(options, monday).Limits).To(Equal(cpu("1")))
		})
		It("Should give the limits of the first window in list order that covers the instant, when two do", func() {
			Expect(forge.JobWindowAt(options, at(5, "21:00"))).To(Equal(0))
			Expect(forge.JobLimitsAt(options, at(5, "21:00")).Limits).To(Equal(cpu("2")))
		})
		It("Should give the limits of the only window that covers the instant", func() {
			Expect(forge.JobLimitsAt(options, at(5, "19:00")).Limits).To(Equal(cpu("3")))
			Expect(forge.JobLimitsAt(options, at(6, "19:00")).Limits).To(Equal(cpu("3")))
		})
		It("Should list every set of limits: the defaults, then each window (forge.JobLimitsAll)", func() {
			all := forge.JobLimitsAll(options)
			Expect(all).To(HaveLen(3))
			Expect(all[0].Limits).To(Equal(cpu("1")))
			Expect(all[1].Limits).To(Equal(cpu("2")))
			Expect(all[2].Limits).To(Equal(cpu("3")))
		})
	})

	Describe("forge.JobLimitBoundaries, forge.JobNextBoundary and forge.JobNextTimeAllowing", func() {
		options := &clv1alpha1.JobOptions{
			QueueLimits: clv1alpha1.QueueLimits{Limits: cpu("1")},
			OverrideWindows: []clv1alpha1.JobWindow{
				window("20:00", "24:00", clv1alpha1.QueueLimits{Limits: cpu("2")}, clv1alpha1.WeekDaySaturday),
				window("00:00", "06:00", clv1alpha1.QueueLimits{Limits: cpu("4")}, clv1alpha1.WeekDaySunday),
			},
		}
		It("Should list the starts and ends after now, within 8 days, in order, once each", func() {
			// Saturday 24:00 and Sunday 00:00 are the same instant.
			Expect(forge.JobLimitBoundaries(options.OverrideWindows, monday)).To(Equal([]time.Time{
				at(5, "20:00"), at(6, "00:00"), at(6, "06:00"),
			}))
		})
		It("Should exclude now itself, and give the next one", func() {
			next, found := forge.JobNextBoundary(options, at(5, "20:00"))
			Expect(found).To(BeTrue())
			Expect(next).To(Equal(at(6, "00:00")))
		})
		It("Should find no boundary without windows", func() {
			_, found := forge.JobNextBoundary(&clv1alpha1.JobOptions{QueueLimits: options.QueueLimits}, monday)
			Expect(found).To(BeFalse())
		})
		It("Should find the first boundary whose limits allow, and none when no set does", func() {
			allows := func(cores string) func(*clv1alpha1.QueueLimits) bool {
				return func(limits *clv1alpha1.QueueLimits) bool {
					limit := limits.Limits["cpu"]
					return limit.Cmp(q(cores)) >= 0
				}
			}
			next, found := forge.JobNextTimeAllowing(options, monday, allows("2"))
			Expect(found).To(BeTrue())
			Expect(next).To(Equal(at(5, "20:00")))
			next, found = forge.JobNextTimeAllowing(options, monday, allows("3"))
			Expect(found).To(BeTrue())
			Expect(next).To(Equal(at(6, "00:00")))
			_, found = forge.JobNextTimeAllowing(options, monday, allows("5"))
			Expect(found).To(BeFalse())
		})
	})

	It("Should format an instant and a window for the users, in UTC", func() {
		Expect(forge.FormatJobWindowTime(time.Date(2026, 12, 19, 21, 0, 0, 0, time.FixedZone("CET", 3600)))).To(Equal("Sat 20:00 UTC"))
		w := window("20:00", "24:00", clv1alpha1.QueueLimits{}, clv1alpha1.WeekDaySaturday, clv1alpha1.WeekDaySunday)
		Expect(forge.FormatJobWindow(1, &w)).To(Equal("overrideWindows[1] (Sat Sun 20:00-24:00 UTC)"))
	})
})
