package hebrewcalendar

import (
	"testing"
	"time"

	"github.com/vlipovetskii/go-zmanim/hebrewcalendar/parsha"
	"github.com/vlipovetskii/go-zmanim/hebrewcalendar/timeutil/gdt"
)

// 5786 is a GaK (Tuesday RH) year. Upstream v1.0.0 returned parsha.None for every Shabbos
// because parshaYearType() switched on Go time.Weekday instead of Java Calendar constants.
func TestParshah5786GaKYear(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jerusalem")
	if err != nil {
		t.Fatal(err)
	}
	shabbos, err := time.ParseInLocation("2006-01-02", "2026-06-13", loc)
	if err != nil {
		t.Fatal(err)
	}
	jd := NewJewishDate2(gdt.NewGDate1(shabbos))
	cal := NewJewishCalendar(jd)
	cal.SetInIsrael(true)

	if got := cal.Parshah(); got == parsha.None {
		t.Fatal("expected parsha for 5786 Shabbos, got None")
	}
	if got := cal.Parshah(); got != parsha.KORACH {
		t.Fatalf("expected Korach for 5786-06-13 Israel, got %d", got)
	}
}

func TestParshah5783Sample(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jerusalem")
	if err != nil {
		t.Fatal(err)
	}
	shabbos, err := time.ParseInLocation("2006-01-02", "2023-04-15", loc)
	if err != nil {
		t.Fatal(err)
	}
	jd := NewJewishDate2(gdt.NewGDate1(shabbos))
	cal := NewJewishCalendar(jd)
	cal.SetInIsrael(true)

	if got := cal.Parshah(); got == parsha.None {
		t.Fatal("expected parsha for 5783 sample Shabbos, got None")
	}
}
