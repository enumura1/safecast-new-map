package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestGetLatestRealtimeByBoundsKeepsRecentValidReadings(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`CREATE TABLE realtime_measurements (
id INTEGER, device_id TEXT, transport TEXT, device_name TEXT, tube TEXT,
country TEXT, value REAL, unit TEXT, lat REAL, lon REAL, measured_at BIGINT,
fetched_at BIGINT, extra TEXT)`); err != nil {
		t.Fatal(err)
	}

	previous := realtimeConverter
	t.Cleanup(func() { SetRealtimeConverter(previous) })
	SetRealtimeConverter(func(v float64, _ string) (float64, bool) { return v, true })
	now := time.Now().Unix()
	for _, row := range []struct {
		id            int
		device        string
		value, lat    float64
		measured, age int64
	}{
		{1, "current", 0.1, 35.6, now - 10, 2},
		{2, "current", 0.2, 35.6, now - 90000, 1}, // Fetched later, measured yesterday.
		{3, "current", 0, 35.6, now - 5, 0},       // Invalid newest value.
		{4, "stale", 0.3, 35.6, now - 90000, 0},
		{5, "outside", 0.4, 36.6, now - 3, 0},
	} {
		if _, err := conn.Exec(`INSERT INTO realtime_measurements
VALUES (?, ?, '', '', '', '', ?, 'uSv/h', ?, 139.7, ?, ?, '')`,
			row.id, row.device, row.value, row.lat, row.measured, now-row.age); err != nil {
			t.Fatal(err)
		}
	}
	db := &Database{DB: conn}
	got, err := db.GetLatestRealtimeByBounds(context.Background(), 35.5, 139.6, 35.9, 139.8, "sqlite")
	if err != nil || len(got) != 1 || got[0].ID != 1 || got[0].DoseRate != 0.1 {
		t.Fatalf("got %+v, %v; want the recent valid reading from device current", got, err)
	}
}
