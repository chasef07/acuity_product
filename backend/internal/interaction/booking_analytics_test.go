package interaction

import (
	"testing"
	"time"
)

func TestBookingAnalyticsCalendarDaysAndPooledPercentiles(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 3, 7, 0, 0, 0, 0, zone)
	to := from.AddDate(0, 0, 3)
	first := from.Add(23 * time.Hour)
	second := from.AddDate(0, 0, 1).Add(23 * time.Hour)
	end1, end2 := first.Add(100*time.Second), second.Add(300*time.Second)
	report := summarizeBookingFacts([]bookingFact{
		{appointmentID: "first", started: first, ended: &end1, booked: true, searched: true, patientGroup: "new"},
		{appointmentID: "second", started: second, ended: &end2, booked: true, searched: true, patientGroup: "existing"},
		{started: first, booked: false, searched: true, patientGroup: "unknown"},
	}, from, to)
	if len(report.Daily) != 3 || report.Daily[1].Day != "2026-03-08" || report.Daily[2].Existing.Bookings != 1 {
		t.Fatalf("DST daily buckets: %+v", report.Daily)
	}
	if report.Total.P50 == nil || *report.Total.P50 != 200 || report.Total.P90 == nil || *report.Total.P90 != 280 {
		t.Fatalf("pooled percentiles: %+v", report.Total)
	}
	if report.Daily[1].New.P50 != nil {
		t.Fatal("missing samples rendered as zero")
	}
}
