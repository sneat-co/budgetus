package dto4budgetus

import "testing"

func TestOutlookRequestBoundsCalendarAndPresentationPage(t *testing.T) {
	valid := OutlookRequest{SpaceID: "space1", FromMonthISO: "2026-09", Months: 12, PageSize: 1}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []OutlookRequest{
		{FromMonthISO: "2026-09", Months: 1, PageSize: 1},
		{SpaceID: "space1", FromMonthISO: "2026-13", Months: 1, PageSize: 1},
		{SpaceID: "space1", FromMonthISO: "2026-09", Months: 13, PageSize: 1},
		{SpaceID: "space1", FromMonthISO: "9999-12", Months: 2, PageSize: 1},
		{SpaceID: "space1", FromMonthISO: "2026-09", Months: 1, PageSize: 0},
		{SpaceID: "space1", FromMonthISO: "2026-09", Months: 1, PageSize: 1, Cursor: string(make([]byte, 2049))},
	} {
		if err := bad.Validate(); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}
