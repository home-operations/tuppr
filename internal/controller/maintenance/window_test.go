package maintenance

import (
	"testing"
	"time"

	"github.com/home-operations/tuppr/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func window(start string, duration time.Duration, tz string) v1alpha1.WindowSpec {
	return v1alpha1.WindowSpec{
		Start:    start,
		Duration: metav1.Duration{Duration: duration},
		Timezone: tz,
	}
}

func spec(windows ...v1alpha1.WindowSpec) *v1alpha1.MaintenanceSpec {
	return &v1alpha1.MaintenanceSpec{Windows: windows}
}

func TestCheckWindow_NilAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		name string
		spec *v1alpha1.MaintenanceSpec
	}{
		{"nil spec", nil},
		{"empty windows", &v1alpha1.MaintenanceSpec{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := CheckWindow(tc.spec, time.Now())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !result.Allowed {
				t.Fatal("expected allowed")
			}
		})
	}
}

func TestCheckWindow_Boundaries(t *testing.T) {
	// Daily window 02:00-06:00 UTC
	s := spec(window("0 2 * * *", 4*time.Hour, "UTC"))

	tests := []struct {
		name    string
		now     time.Time
		allowed bool
	}{
		{"exactly at start", time.Date(2025, 6, 15, 2, 0, 0, 0, time.UTC), true},
		{"inside window", time.Date(2025, 6, 15, 3, 0, 0, 0, time.UTC), true},
		{"exactly at end (exclusive)", time.Date(2025, 6, 15, 6, 0, 0, 0, time.UTC), false},
		{"outside window", time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := CheckWindow(s, tc.now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Allowed != tc.allowed {
				t.Fatalf("expected allowed=%v, got %v", tc.allowed, result.Allowed)
			}
		})
	}
}

func TestCheckWindow_ReportsWindowEnd(t *testing.T) {
	s := spec(window("0 2 * * *", 4*time.Hour, "UTC"))
	now := time.Date(2025, 6, 15, 3, 0, 0, 0, time.UTC)

	result, _ := CheckWindow(s, now)
	if result.CurrentWindowEnd == nil {
		t.Fatal("expected CurrentWindowEnd to be set")
	}
	expected := time.Date(2025, 6, 15, 6, 0, 0, 0, time.UTC)
	if !result.CurrentWindowEnd.Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, *result.CurrentWindowEnd)
	}
}

func TestCheckWindow_ReportsNextWindowStart(t *testing.T) {
	s := spec(window("0 2 * * *", 4*time.Hour, "UTC"))
	now := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)

	result, _ := CheckWindow(s, now)
	if result.NextWindowStart == nil {
		t.Fatal("expected NextWindowStart to be set")
	}
	expected := time.Date(2025, 6, 16, 2, 0, 0, 0, time.UTC)
	if !result.NextWindowStart.Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, *result.NextWindowStart)
	}
}

func TestCheckWindow_MultipleWindowsUnion(t *testing.T) {
	s := spec(
		window("0 2 * * *", 4*time.Hour, "UTC"),
		window("0 20 * * *", 2*time.Hour, "UTC"),
	)

	// Inside second window only — union allows it
	now := time.Date(2025, 6, 15, 21, 0, 0, 0, time.UTC)
	result, err := CheckWindow(s, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatal("expected allowed inside second window")
	}

	// Outside both — reports earliest next
	now = time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)
	result, _ = CheckWindow(s, now)
	if result.Allowed {
		t.Fatal("expected not allowed outside all windows")
	}
	expected := time.Date(2025, 6, 15, 20, 0, 0, 0, time.UTC)
	if !result.NextWindowStart.Equal(expected) {
		t.Fatalf("expected earliest next %v, got %v", expected, *result.NextWindowStart)
	}
}

func TestCheckWindow_Timezone(t *testing.T) {
	// 2:00 AM Paris time, 4h window
	s := spec(window("0 2 * * *", 4*time.Hour, "Europe/Paris"))

	// 2:30 AM Paris = 0:30 UTC (CEST +2) — inside
	now := time.Date(2025, 6, 15, 0, 30, 0, 0, time.UTC)
	result, err := CheckWindow(s, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatal("expected allowed at 2:30 AM Paris")
	}

	// 7:00 AM Paris = 5:00 UTC — outside (window ends 6:00 AM Paris = 4:00 UTC)
	now = time.Date(2025, 6, 15, 5, 0, 0, 0, time.UTC)
	result, _ = CheckWindow(s, now)
	if result.Allowed {
		t.Fatal("expected not allowed at 7:00 AM Paris")
	}
}

func TestCheckWindow_SpansMidnight(t *testing.T) {
	// 22:00 UTC, 6h duration → ends 04:00 next day
	s := spec(window("0 22 * * *", 6*time.Hour, "UTC"))

	now := time.Date(2025, 6, 16, 1, 0, 0, 0, time.UTC)
	result, err := CheckWindow(s, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatal("expected allowed inside window spanning midnight")
	}
}

func TestWindowResult_RequeueAfter(t *testing.T) {
	now := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)
	soon := now.Add(2 * time.Minute)
	far := now.Add(2 * time.Hour)

	tests := []struct {
		name   string
		result WindowResult
		want   time.Duration
	}{
		{"allowed returns zero", WindowResult{Allowed: true}, 0},
		{"nil next returns zero", WindowResult{Allowed: false, NextWindowStart: nil}, 0},
		{"under cap returns delta", WindowResult{Allowed: false, NextWindowStart: &soon}, 2 * time.Minute},
		{"over cap is capped", WindowResult{Allowed: false, NextWindowStart: &far}, RequeueCap},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.result.RequeueAfter(now)
			if got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func TestCheckWindow_RareSchedule(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		start string
		tz    string
		now   time.Time
		next  time.Time
	}{
		{"leap day on a weekday", "0 0 29 2 THU", "UTC",
			time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), time.Date(2052, 2, 29, 0, 0, 0, 0, time.UTC)},
		{"leap day across a common century year", "0 0 29 2 *", "UTC",
			time.Date(2096, 3, 10, 0, 0, 0, 0, time.UTC), time.Date(2104, 2, 29, 0, 0, 0, 0, time.UTC)},
		{"window just closed in its own timezone", "0 0 1 1 FRI", "Europe/Paris",
			time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), time.Date(2038, 1, 1, 0, 0, 0, 0, paris)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := CheckWindow(spec(window(tc.start, 15*time.Minute, tc.tz)), tc.now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Allowed || !result.NextWindowStart.Equal(tc.next) {
				t.Fatalf("expected a closed window that opens at %v, got %+v", tc.next, result)
			}
		})
	}
}

func TestCheckWindow_InvalidInputs(t *testing.T) {
	tests := []struct {
		name string
		spec *v1alpha1.MaintenanceSpec
	}{
		{"invalid cron", spec(window("not a cron", 4*time.Hour, "UTC"))},
		{"invalid timezone", spec(window("0 2 * * *", 4*time.Hour, "Not/Real"))},
		{"schedule that never fires", spec(window("0 0 30 2 *", 4*time.Hour, "UTC"))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := CheckWindow(tc.spec, time.Now())
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
